package lcu

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type WatcherCallbacks struct {
	OnStatusChanged func(StatusSnapshot)
	OnChampLockedIn func(ChampSelectState)
	OnInGameChanged func(inGame bool)
}

type Watcher struct {
	mu        sync.RWMutex
	client    *Client
	status    StatusSnapshot
	callbacks WatcherCallbacks
	lastLock  string // prevents duplicate auto-import for same champion lock-in
}

func NewWatcher(cb WatcherCallbacks) *Watcher {
	return &Watcher{
		status: StatusSnapshot{
			Connected: false,
			Phase:     "None",
		},
		callbacks: cb,
	}
}

func (w *Watcher) Client() *Client {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.client
}

func (w *Watcher) Status() StatusSnapshot {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.status
}

func (w *Watcher) Start(ctx context.Context) {
	go w.loop(ctx)
}

func (w *Watcher) loop(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	// Immediate first check on startup
	w.tryConnectAndStream(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.tryConnectAndStream(ctx)
		}
	}
}

func (w *Watcher) tryConnectAndStream(ctx context.Context) {
	info, err := DiscoverLockfile()
	if err != nil {
		w.setDisconnected()
		return
	}

	client := NewClient(*info)
	summoner, err := client.GetCurrentSummoner()
	if err != nil {
		// League client might still be booting up
		w.setDisconnected()
		return
	}

	phase, _ := client.GetGameflowPhase()
	if phase == "" {
		phase = "None"
	}

	var cs ChampSelectState
	if phase == "ChampSelect" {
		if fetched, csErr := client.GetChampSelectSession(); csErr == nil {
			cs = fetched
		}
	}

	inGame := isInGamePhase(phase)

	w.mu.Lock()
	w.client = client
	prevInGame := w.status.InGame
	w.status = StatusSnapshot{
		Connected:   true,
		Phase:       phase,
		Summoner:    summoner,
		ChampSelect: cs,
		InGame:      inGame,
	}
	snap := w.status
	w.mu.Unlock()

	if w.callbacks.OnStatusChanged != nil {
		w.callbacks.OnStatusChanged(snap)
	}
	if inGame != prevInGame && w.callbacks.OnInGameChanged != nil {
		w.callbacks.OnInGameChanged(inGame)
	}

	// Block on event-driven WAMP WebSocket until client closes or context cancelled (0% polling CPU)
	w.streamEvents(ctx, client)
	w.setDisconnected()
}

func (w *Watcher) setDisconnected() {
	w.mu.Lock()
	wasConnected := w.status.Connected
	wasInGame := w.status.InGame
	w.client = nil
	w.lastLock = ""
	w.status = StatusSnapshot{
		Connected: false,
		Phase:     "None",
		InGame:    false,
	}
	snap := w.status
	w.mu.Unlock()

	if wasConnected && w.callbacks.OnStatusChanged != nil {
		w.callbacks.OnStatusChanged(snap)
	}
	if wasInGame && w.callbacks.OnInGameChanged != nil {
		w.callbacks.OnInGameChanged(false)
	}
}

func (w *Watcher) streamEvents(ctx context.Context, client *Client) {
	wsURL := fmt.Sprintf("wss://127.0.0.1:%d/", client.Info().Port)
	dialer := websocket.Dialer{
		TLSClientConfig:  &tls.Config{InsecureSkipVerify: true},
		HandshakeTimeout: 5 * time.Second,
		Subprotocols:     []string{"wamp"},
	}
	headers := http.Header{}
	headers.Set("Authorization", client.AuthHeader())

	conn, _, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		return
	}
	defer conn.Close()

	// Close WebSocket cleanly when app context cancels
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	// Subscribe to Gameflow phase & Champ Select events only (minimal traffic, zero noise)
	subs := []string{
		"OnJsonApiEvent_lol-gameflow_v1_gameflow-phase",
		"OnJsonApiEvent_lol-champ-select_v1_session",
	}
	for _, topic := range subs {
		if err := conn.WriteJSON([]any{5, topic}); err != nil {
			return
		}
	}

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		w.handleWAMPMessage(client, msg)
	}
}

func (w *Watcher) handleWAMPMessage(client *Client, raw []byte) {
	var frame []json.RawMessage
	if err := json.Unmarshal(raw, &frame); err != nil || len(frame) < 3 {
		return
	}

	var opcode int
	if err := json.Unmarshal(frame[0], &opcode); err != nil || opcode != 8 {
		return
	}

	var topic string
	if err := json.Unmarshal(frame[1], &topic); err != nil {
		return
	}

	var payload struct {
		Data      json.RawMessage `json:"data"`
		EventType string          `json:"eventType"`
		URI       string          `json:"uri"`
	}
	if err := json.Unmarshal(frame[2], &payload); err != nil {
		return
	}

	switch topic {
	case "OnJsonApiEvent_lol-gameflow_v1_gameflow-phase":
		var phase string
		if err := json.Unmarshal(payload.Data, &phase); err != nil {
			return
		}
		inGame := isInGamePhase(phase)

		w.mu.Lock()
		prevInGame := w.status.InGame
		w.status.Phase = phase
		w.status.InGame = inGame
		if phase != "ChampSelect" {
			w.status.ChampSelect = ChampSelectState{}
			w.lastLock = ""
		}
		snap := w.status
		w.mu.Unlock()

		if w.callbacks.OnStatusChanged != nil {
			w.callbacks.OnStatusChanged(snap)
		}
		if inGame != prevInGame && w.callbacks.OnInGameChanged != nil {
			w.callbacks.OnInGameChanged(inGame)
		}

	case "OnJsonApiEvent_lol-champ-select_v1_session":
		if payload.EventType == "Delete" {
			w.mu.Lock()
			w.status.ChampSelect = ChampSelectState{}
			w.lastLock = ""
			snap := w.status
			w.mu.Unlock()
			if w.callbacks.OnStatusChanged != nil {
				w.callbacks.OnStatusChanged(snap)
			}
			return
		}

		mapID := client.GetGameflowMapID()
		cs := ParseChampSelectSession(payload.Data, mapID)

		var triggerLockIn bool
		w.mu.Lock()
		prevCS := w.status.ChampSelect
		w.status.ChampSelect = cs
		w.status.Phase = "ChampSelect"
		if cs.IsLockedIn && cs.ChampionID > 0 {
			lockKey := fmt.Sprintf("%d:%d", cs.MapID, cs.ChampionID)
			if w.lastLock != lockKey {
				w.lastLock = lockKey
				triggerLockIn = true
			}
		}
		snap := w.status
		changed := prevCS != cs
		w.mu.Unlock()

		if changed && w.callbacks.OnStatusChanged != nil {
			w.callbacks.OnStatusChanged(snap)
		}
		if triggerLockIn && w.callbacks.OnChampLockedIn != nil {
			w.callbacks.OnChampLockedIn(cs)
		}
	}
}

func isInGamePhase(phase string) bool {
	return phase == "InProgress" || phase == "GameStart" || phase == "Reconnect"
}
