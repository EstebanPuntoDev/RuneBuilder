package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"RuneBuilder/internal/gamedata"
	"RuneBuilder/internal/hotkey"
	"RuneBuilder/internal/lcu"
	"RuneBuilder/internal/singleinstance"
	"RuneBuilder/internal/skillcapped"
	"RuneBuilder/internal/storage"
	"RuneBuilder/internal/tray"
	"RuneBuilder/internal/updater"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type ImportResult struct {
	RunesImported   bool   `json:"runesImported"`
	SpellsImported  bool   `json:"spellsImported"`
	ItemsSynced     bool   `json:"itemsSynced"`
	AppliedPageName string `json:"appliedPageName"`
	Warning         string `json:"warning"`
}

type App struct {
	ctx        context.Context
	cancel     context.CancelFunc
	appDataDir string
	gameData      *gamedata.Service
	store         *storage.Store
	watcher       *lcu.Watcher
	trayMgr       *tray.Manager
	hotkeyMgr     *hotkey.Manager
	instanceGuard *singleinstance.Guard
	skillCapped   *skillcapped.Service
	updaterSvc    *updater.Service
	appVersion    string
	justUpdated   bool

	mu                    sync.Mutex
	quitting              bool
	simState              *lcu.ChampSelectState
	inGame                bool
	wasInChampSelect      bool
	gameWindowRunning     bool
	windowHidden          bool
	overlayOpen           bool
	overlayParked         bool
	overlayPrevW          int
	overlayPrevH          int
	overlayPrevX          int
	overlayPrevY          int
	overlayPrevHidden     bool
	overlayPrevMaximised  bool
	overlayPrevForeground uintptr

	updateStatus      updater.Status
	stagedUpdatePath  string
	stagedIsInstaller bool
	updateBusy        bool
}

func NewApp(version string, justUpdated bool) *App {
	baseDir, err := os.UserConfigDir()
	if err != nil || baseDir == "" {
		baseDir = "."
	}
	appDir := filepath.Join(baseDir, "RuneBuilder")
	_ = os.MkdirAll(appDir, 0o755)

	store, err := storage.NewStore(appDir)
	if err != nil {
		// Fallback to in-memory default directory if config dir fails
		store, _ = storage.NewStore(".")
	}

	ver := updater.NormalizeVersion(version)
	if ver == "" {
		ver = "1.0.0"
	}

	return &App{
		appDataDir:  appDir,
		gameData:    gamedata.NewService(appDir),
		store:       store,
		skillCapped: skillcapped.NewService(),
		updaterSvc:  updater.NewService(),
		appVersion:  ver,
		justUpdated: justUpdated,
		updateStatus: updater.Status{
			State:          updater.StateIdle,
			CurrentVersion: ver,
		},
	}
}

func (a *App) preferredLanguage() string {
	if a.store == nil {
		return "es_ES"
	}
	return a.store.GetSettings().Language
}

func (a *App) setInstanceGuard(guard *singleinstance.Guard) {
	a.instanceGuard = guard
}

func (a *App) showAndFocusWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	inOverlayState := a.overlayOpen || a.overlayParked
	a.windowHidden = false
	a.mu.Unlock()
	if inOverlayState {
		a.exitOverlayToNormal(true)
		return
	}
	wailsRuntime.WindowShow(a.ctx)
	wailsRuntime.WindowUnminimise(a.ctx)
	singleinstance.BringWindowToFront("RuneBuilder")
}

func (a *App) syncOverlayHotkey() {
	if a.hotkeyMgr == nil {
		return
	}
	settings := a.store.GetSettings()
	a.mu.Lock()
	inMatch := a.inGame || a.gameWindowRunning || a.overlayOpen || a.overlayParked
	a.mu.Unlock()
	// Keep Ctrl+X scoped to active games/overlay so normal Cut (Ctrl+X) keeps working outside LoL.
	// Non-conflicting hotkeys (Alt+X, Ctrl+Shift+X, F9) stay active globally while enabled.
	active := settings.OverlayEnabled && (inMatch || settings.OverlayHotkey != "Ctrl+X")
	a.hotkeyMgr.Update(active, settings.OverlayHotkey)
}

// ToggleNotesOverlay toggles the compact always-on-top centered notes overlay.
func (a *App) ToggleNotesOverlay() bool {
	if a.ctx == nil {
		return false
	}
	a.mu.Lock()
	open := a.overlayOpen
	a.mu.Unlock()

	if open {
		a.CloseNotesOverlay()
		return false
	}
	a.openNotesOverlay()
	return true
}

func (a *App) openNotesOverlay() {
	if a.ctx == nil {
		return
	}

	a.mu.Lock()
	if a.overlayOpen {
		a.mu.Unlock()
		return
	}
	wasParked := a.overlayParked
	if wasParked {
		// Fast path: overlay window is already sized, centered, and mounted with user's exact
		// filter & scroll state — just bring it back instantaneously with zero flicker.
		a.overlayOpen = true
		a.overlayParked = false
		a.windowHidden = false
		a.mu.Unlock()

		wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
		wailsRuntime.WindowShow(a.ctx)
		wailsRuntime.WindowUnminimise(a.ctx)
		hotkey.ForceTopMost("RuneBuilder")
		a.syncOverlayHotkey()
		return
	}
	a.mu.Unlock()

	// Cold open: snapshot current normal window geometry before switching to compact overlay.
	prevFg := hotkey.GetForegroundWindow()
	w, h := wailsRuntime.WindowGetSize(a.ctx)
	x, y := wailsRuntime.WindowGetPosition(a.ctx)
	isMax := wailsRuntime.WindowIsMaximised(a.ctx)
	isMin := wailsRuntime.WindowIsMinimised(a.ctx)

	a.mu.Lock()
	if a.overlayOpen {
		a.mu.Unlock()
		return
	}
	a.overlayOpen = true
	a.overlayParked = false
	a.overlayPrevW = w
	a.overlayPrevH = h
	a.overlayPrevX = x
	a.overlayPrevY = y
	a.overlayPrevMaximised = isMax
	a.overlayPrevHidden = a.windowHidden || isMin
	a.overlayPrevForeground = prevFg
	a.windowHidden = false
	a.mu.Unlock()

	// Switch React to overlay layout and resize BEFORE showing so the full UI never flashes.
	wailsRuntime.EventsEmit(a.ctx, "app:overlay", true)
	if isMax {
		wailsRuntime.WindowUnmaximise(a.ctx)
	}
	wailsRuntime.WindowSetMinSize(a.ctx, 640, 420)
	wailsRuntime.WindowSetSize(a.ctx, 820, 560)
	wailsRuntime.WindowCenter(a.ctx)
	time.Sleep(30 * time.Millisecond)

	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
	wailsRuntime.WindowShow(a.ctx)
	wailsRuntime.WindowUnminimise(a.ctx)
	hotkey.ForceTopMost("RuneBuilder")
	a.syncOverlayHotkey()
	go func() {
		time.Sleep(50 * time.Millisecond)
		a.mu.Lock()
		stillOpen := a.overlayOpen
		a.mu.Unlock()
		if stillOpen {
			hotkey.ForceTopMost("RuneBuilder")
		}
	}()
}

// CloseNotesOverlay hides the overlay (parking its exact layout & state during a match)
// or restores the normal window when outside a match.
func (a *App) CloseNotesOverlay() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	if !a.overlayOpen {
		a.mu.Unlock()
		return
	}
	inMatch := a.inGame || a.gameWindowRunning
	if inMatch {
		// Park hidden in overlay mode: zero layout switch, zero resize flash, preserves scroll/filter.
		a.overlayOpen = false
		a.overlayParked = true
		a.windowHidden = true
		a.mu.Unlock()

		wailsRuntime.WindowSetAlwaysOnTop(a.ctx, false)
		wailsRuntime.WindowHide(a.ctx)
		a.syncOverlayHotkey()
		hotkey.FocusLeagueGame()
		return
	}
	a.mu.Unlock()

	a.exitOverlayToNormal(false)
}

func (a *App) exitOverlayToNormal(forceShow bool) {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	if !a.overlayOpen && !a.overlayParked {
		a.mu.Unlock()
		return
	}
	a.overlayOpen = false
	a.overlayParked = false
	prevW := a.overlayPrevW
	prevH := a.overlayPrevH
	prevX := a.overlayPrevX
	prevY := a.overlayPrevY
	prevMax := a.overlayPrevMaximised
	prevHidden := a.overlayPrevHidden
	prevFg := a.overlayPrevForeground
	a.mu.Unlock()

	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, false)
	wailsRuntime.WindowSetMinSize(a.ctx, 1080, 700)
	wailsRuntime.EventsEmit(a.ctx, "app:overlay", false)

	restoreW, restoreH := prevW, prevH
	if restoreW < 1080 || restoreH < 700 {
		restoreW, restoreH = 1340, 840
	}

	if !forceShow && prevHidden {
		a.mu.Lock()
		a.windowHidden = true
		a.mu.Unlock()
		wailsRuntime.WindowHide(a.ctx)
		wailsRuntime.WindowSetSize(a.ctx, restoreW, restoreH)
		if prevX != 0 || prevY != 0 {
			wailsRuntime.WindowSetPosition(a.ctx, prevX, prevY)
		}
	} else {
		a.mu.Lock()
		a.windowHidden = false
		a.mu.Unlock()
		wailsRuntime.WindowSetSize(a.ctx, restoreW, restoreH)
		if prevX != 0 || prevY != 0 {
			wailsRuntime.WindowSetPosition(a.ctx, prevX, prevY)
		}
		if prevMax {
			wailsRuntime.WindowMaximise(a.ctx)
		}
		if forceShow {
			wailsRuntime.WindowShow(a.ctx)
			wailsRuntime.WindowUnminimise(a.ctx)
			singleinstance.BringWindowToFront("RuneBuilder")
		}
	}

	a.syncOverlayHotkey()
	if !forceShow && prevFg != 0 {
		hotkey.RestoreForegroundWindow(prevFg)
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	watchCtx, cancel := context.WithCancel(ctx)
	a.cancel = cancel

	// Start pure-Go non-blocking Windows System Tray
	a.trayMgr = tray.Start(
		func() {
			a.showAndFocusWindow()
		},
		func() {
			a.QuitApp()
		},
	)
	a.trayMgr.SetLanguage(a.store.GetSettings().Language)

	if a.instanceGuard != nil {
		a.instanceGuard.SetCallbacks(
			func() {
				a.showAndFocusWindow()
			},
			func() {
				a.QuitApp()
			},
		)
	}

	a.hotkeyMgr = hotkey.Start(func() {
		a.ToggleNotesOverlay()
	})
	a.mu.Lock()
	a.gameWindowRunning = hotkey.IsLeagueGameRunning()
	a.mu.Unlock()
	a.syncOverlayHotkey()

	// Fallback detector for the League game window itself (covers Practice Tool & "Close client during game")
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-watchCtx.Done():
				return
			case <-ticker.C:
				running := hotkey.IsLeagueGameRunning()
				a.mu.Lock()
				changed := running != a.gameWindowRunning
				if changed {
					a.gameWindowRunning = running
				}
				shouldExitOverlay := changed && !running && !a.inGame && (a.overlayOpen || a.overlayParked)
				a.mu.Unlock()
				if shouldExitOverlay {
					a.exitOverlayToNormal(false)
				} else if changed {
					a.syncOverlayHotkey()
				}
			}
		}
	}()

	// Start event-driven LCU watcher
	a.watcher = lcu.NewWatcher(lcu.WatcherCallbacks{
		OnStatusChanged: func(snap lcu.StatusSnapshot) {
			if a.ctx == nil {
				return
			}
			realInChampSelect := snap.Phase == "ChampSelect" || snap.ChampSelect.Active
			a.mu.Lock()
			enteredChampSelect := realInChampSelect && !a.wasInChampSelect
			a.wasInChampSelect = realInChampSelect
			if a.simState != nil && !snap.ChampSelect.Active {
				snap.ChampSelect = *a.simState
				snap.Phase = "ChampSelect"
			}
			a.mu.Unlock()
			wailsRuntime.EventsEmit(a.ctx, "lcu:status", snap)
			if enteredChampSelect && a.store.GetSettings().ShowOnChampSelect {
				go a.showAndFocusWindow()
			}
		},
		OnChampLockedIn: func(cs lcu.ChampSelectState) {
			a.handleAutoImportOnLockIn(cs)
		},
		OnInGameChanged: func(inGame bool) {
			if a.ctx == nil {
				return
			}
			a.mu.Lock()
			a.inGame = inGame
			shouldExitOverlay := !inGame && !a.gameWindowRunning && (a.overlayOpen || a.overlayParked)
			a.mu.Unlock()

			if shouldExitOverlay {
				a.exitOverlayToNormal(false)
			}
			a.syncOverlayHotkey()

			settings := a.store.GetSettings()
			wailsRuntime.EventsEmit(a.ctx, "app:dormant", inGame && settings.DormantModeInGame)
			if inGame && settings.HideToTrayInGame {
				a.mu.Lock()
				a.windowHidden = true
				a.mu.Unlock()
				wailsRuntime.WindowHide(a.ctx)
			}
		},
	})
	a.watcher.Start(watchCtx)

	// Background auto-update check (4s after launch, then every 4 hours when idle)
	go func() {
		timer := time.NewTimer(4 * time.Second)
		defer timer.Stop()
		select {
		case <-watchCtx.Done():
			return
		case <-timer.C:
			a.runUpdateCheck(watchCtx, false)
		}

		ticker := time.NewTicker(4 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-watchCtx.Done():
				return
			case <-ticker.C:
				a.runUpdateCheck(watchCtx, false)
			}
		}
	}()
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	quitting := a.quitting
	a.mu.Unlock()
	if quitting {
		return false
	}
	if a.store.GetSettings().MinimizeToTrayOnClose {
		a.mu.Lock()
		a.windowHidden = true
		a.mu.Unlock()
		wailsRuntime.WindowHide(ctx)
		return true
	}
	return false
}

func (a *App) shutdown(ctx context.Context) {
	if a.cancel != nil {
		a.cancel()
	}
	if a.hotkeyMgr != nil {
		a.hotkeyMgr.Stop()
	}
	if a.trayMgr != nil {
		a.trayMgr.Stop()
	}
	if a.instanceGuard != nil {
		a.instanceGuard.Close()
	}
}

func (a *App) handleAutoImportOnLockIn(cs lcu.ChampSelectState) {
	settings := a.store.GetSettings()
	if !settings.AutoImportOnLockIn || cs.ChampionID <= 0 {
		return
	}
	primary, ok := a.store.FindPrimaryRunePageForChampion(cs.ChampionID)
	if !ok {
		return
	}
	res, err := a.ImportRunePageToLCU(primary.ID)
	if a.ctx != nil {
		if err != nil {
			wailsRuntime.EventsEmit(a.ctx, "lcu:autoimport", map[string]any{
				"success": false,
				"error":   err.Error(),
				"page":    primary.Name,
			})
		} else {
			wailsRuntime.EventsEmit(a.ctx, "lcu:autoimport", map[string]any{
				"success": true,
				"result":  res,
				"page":    primary.Name,
			})
		}
	}
}

// --- Window & Lifecycle Bindings ---

func (a *App) WindowMinimize() {
	if a.ctx != nil {
		wailsRuntime.WindowMinimise(a.ctx)
	}
}

func (a *App) WindowToggleMaximize() {
	if a.ctx != nil {
		wailsRuntime.WindowToggleMaximise(a.ctx)
	}
}

func (a *App) WindowClose() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	isOverlay := a.overlayOpen
	a.mu.Unlock()
	if isOverlay {
		a.CloseNotesOverlay()
		return
	}
	if a.store.GetSettings().MinimizeToTrayOnClose {
		a.mu.Lock()
		a.windowHidden = true
		a.mu.Unlock()
		wailsRuntime.WindowHide(a.ctx)
		return
	}
	a.QuitApp()
}

func (a *App) HideToTray() {
	if a.ctx != nil {
		a.mu.Lock()
		a.windowHidden = true
		a.mu.Unlock()
		wailsRuntime.WindowHide(a.ctx)
	}
}

func (a *App) QuitApp() {
	a.mu.Lock()
	a.quitting = true
	a.mu.Unlock()
	if a.hotkeyMgr != nil {
		a.hotkeyMgr.Stop()
	}
	if a.trayMgr != nil {
		a.trayMgr.Stop()
	}
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

// --- Game Data Bindings ---

func (a *App) GetGameData(lang string, forceRefresh bool) (*gamedata.GameDataBundle, error) {
	if lang == "" {
		lang = a.store.GetSettings().Language
	}
	return a.gameData.GetBundle(lang, forceRefresh)
}

// --- Skill-Capped Guide Import Bindings ---

func (a *App) cachedRuneTrees() []gamedata.RuneTree {
	bundle, err := a.gameData.GetBundle(a.store.GetSettings().Language, false)
	if err != nil || bundle == nil {
		return nil
	}
	return bundle.RuneTrees
}

func (a *App) FetchSkillCappedGuide(championKey string, role string, buildID string) (*skillcapped.GuideResult, error) {
	return a.skillCapped.FetchGuide(championKey, role, buildID, a.cachedRuneTrees())
}

func (a *App) FetchSkillCappedByURL(rawURL string) (*skillcapped.GuideResult, error) {
	return a.skillCapped.FetchGuideByURL(rawURL, a.cachedRuneTrees())
}

// --- Storage / Library Bindings ---

func (a *App) GetLibrary() storage.Library {
	return a.store.GetLibrary()
}

func (a *App) SaveSettings(settings storage.Settings) (storage.Settings, error) {
	saved, err := a.store.SaveSettings(settings)
	if err != nil {
		return storage.Settings{}, err
	}
	if a.trayMgr != nil {
		a.trayMgr.SetLanguage(saved.Language)
	}
	a.syncOverlayHotkey()
	return saved, nil
}

func (a *App) ToggleFavoriteChampion(championID int) ([]int, error) {
	return a.store.ToggleFavoriteChampion(championID)
}

func (a *App) SaveRunePage(page storage.RunePage) (storage.RunePage, error) {
	return a.store.SaveRunePage(page)
}

func (a *App) DeleteRunePage(id string) error {
	return a.store.DeleteRunePage(id)
}

func (a *App) ReorderRunePages(championID int, orderedIDs []string) ([]storage.RunePage, error) {
	return a.store.ReorderRunePages(championID, orderedIDs)
}

func (a *App) SaveItemSet(set storage.ItemSet) (storage.ItemSet, error) {
	return a.store.SaveItemSet(set)
}

func (a *App) DeleteItemSet(id string) error {
	return a.store.DeleteItemSet(id)
}

func (a *App) ReorderItemSets(championID int, orderedIDs []string) ([]storage.ItemSet, error) {
	return a.store.ReorderItemSets(championID, orderedIDs)
}

func (a *App) ExportLibraryJSON() (string, error) {
	return a.store.ExportJSON()
}

func (a *App) ImportLibraryJSON(rawJSON string, replace bool) (storage.Library, error) {
	return a.store.ImportJSON(rawJSON, replace)
}

// --- LCU Bindings ---

func (a *App) GetLCUStatus() lcu.StatusSnapshot {
	snap := lcu.StatusSnapshot{Phase: "None"}
	if a.watcher != nil {
		snap = a.watcher.Status()
	}
	a.mu.Lock()
	if a.simState != nil && !snap.ChampSelect.Active {
		snap.ChampSelect = *a.simState
		snap.Phase = "ChampSelect"
	}
	a.mu.Unlock()
	return snap
}

func (a *App) GetLCURunePages() ([]lcu.LCURunePage, error) {
	if a.watcher == nil || a.watcher.Client() == nil {
		return nil, fmt.Errorf("League of Legends no está conectado")
	}
	return a.watcher.Client().GetRunePages()
}

func (a *App) PullCurrentRunePageFromLCU(championID int) (storage.RunePage, error) {
	if a.watcher == nil || a.watcher.Client() == nil {
		return storage.RunePage{}, fmt.Errorf("League of Legends no está conectado")
	}
	current, err := a.watcher.Client().GetCurrentRunePage()
	if err != nil {
		return storage.RunePage{}, err
	}
	perks := make([]int, 9)
	copy(perks, current.SelectedPerkIDs)

	page := storage.RunePage{
		Name:            current.Name,
		ChampionID:      championID,
		PrimaryStyleID:  current.PrimaryStyleID,
		SubStyleID:      current.SubStyleID,
		SelectedPerkIDs: perks,
		Mode:            "SR",
		Tags:            []string{"LoL"},
	}
	return a.store.SaveRunePage(page)
}

func (a *App) championNameByID(champID int, lang string) string {
	if champID <= 0 || a.gameData == nil {
		return ""
	}
	bundle, err := a.gameData.GetBundle(lang, false)
	if err != nil || bundle == nil {
		return ""
	}
	for _, c := range bundle.Champions {
		if c.ID == champID {
			return c.Name
		}
	}
	return ""
}

func (a *App) ImportRunePageToLCU(pageID string) (ImportResult, error) {
	if a.watcher == nil || a.watcher.Client() == nil {
		return ImportResult{}, fmt.Errorf("el cliente de League of Legends no está abierto")
	}
	client := a.watcher.Client()
	page, ok := a.store.GetRunePageByID(pageID)
	if !ok {
		return ImportResult{}, fmt.Errorf("página de runas no encontrada")
	}
	settings := a.store.GetSettings()
	status := a.watcher.Status()

	targetChampID := page.ChampionID
	if targetChampID <= 0 && status.ChampSelect.Active && status.ChampSelect.ChampionID > 0 {
		targetChampID = status.ChampSelect.ChampionID
	}
	champName := a.championNameByID(targetChampID, settings.Language)

	created, replacedPreferredSlot, err := client.ImportRunePage(
		page,
		champName,
		settings.ManagedRunePageID,
		a.store.GetLastManagedRunePageID(),
		settings.ManagedRunePagePrefix,
		settings.Language,
	)
	if err != nil {
		return ImportResult{}, err
	}

	if created.ID > 0 {
		_ = a.store.SetLastManagedRunePageID(created.ID)
		if replacedPreferredSlot && settings.ManagedRunePageID > 0 && settings.ManagedRunePageID != created.ID {
			settings.ManagedRunePageID = created.ID
			_, _ = a.store.SaveSettings(settings)
		}
	}

	res := ImportResult{
		RunesImported:   true,
		AppliedPageName: created.Name,
	}

	// Import summoner spells if configured and currently in Champ Select
	if settings.AutoImportSpells && (page.Spell1ID > 0 || page.Spell2ID > 0) && status.Phase == "ChampSelect" {
		if err := client.SetSummonerSpells(page.Spell1ID, page.Spell2ID, settings.FlashKey); err != nil {
			res.Warning = "Runas importadas, pero no se pudieron cambiar los hechizos: " + err.Error()
		} else {
			res.SpellsImported = true
		}
	}

	// Sync linked item set if configured
	if settings.AutoSyncLinkedItems && page.LinkedItemSetID != "" {
		if _, err := a.SyncItemSetsToLCU(); err == nil {
			res.ItemsSynced = true
		}
	}

	return res, nil
}

func (a *App) SyncItemSetsToLCU() (int, error) {
	if a.watcher == nil || a.watcher.Client() == nil {
		return 0, fmt.Errorf("el cliente de League of Legends no está abierto")
	}
	lib := a.store.GetLibrary()
	if err := a.watcher.Client().SyncItemSets(lib.ItemSets); err != nil {
		return 0, err
	}
	return len(lib.ItemSets), nil
}

// --- Champ Select Simulator (for testing UI flow when LoL is closed) ---

func (a *App) SimulateChampSelect(championID int, mapID int, lockedIn bool) lcu.StatusSnapshot {
	if mapID == 0 {
		mapID = 11
	}
	a.mu.Lock()
	a.simState = &lcu.ChampSelectState{
		Active:     true,
		ChampionID: championID,
		IsLockedIn: lockedIn,
		IsHovering: !lockedIn,
		MapID:      mapID,
		Simulated:  true,
	}
	a.mu.Unlock()

	snap := a.GetLCUStatus()
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "lcu:status", snap)
	}
	return snap
}

func (a *App) StopSimulation() lcu.StatusSnapshot {
	a.mu.Lock()
	a.simState = nil
	a.mu.Unlock()

	snap := a.GetLCUStatus()
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "lcu:status", snap)
	}
	return snap
}

// --- Auto-Updater Bindings & Lifecycle ---

func (a *App) GetAppVersion() string {
	return a.appVersion
}

func (a *App) WasJustUpdated() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := a.justUpdated
	a.justUpdated = false
	return v
}

func (a *App) GetUpdateStatus() updater.Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.updateStatus
}

func (a *App) setUpdateStatus(st updater.Status) {
	a.mu.Lock()
	a.updateStatus = st
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		wailsRuntime.EventsEmit(ctx, "updater:status", st)
	}
}

func (a *App) isBusyInLeague() bool {
	a.mu.Lock()
	busy := a.inGame || a.gameWindowRunning || a.wasInChampSelect
	a.mu.Unlock()
	return busy
}

func (a *App) CheckForUpdates(manual bool) updater.Status {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.runUpdateCheck(ctx, manual)
}

func (a *App) runUpdateCheck(ctx context.Context, manual bool) updater.Status {
	if a.updaterSvc == nil {
		return a.GetUpdateStatus()
	}

	// Never trigger background network checks during an active match or Champ Select
	if !manual && a.isBusyInLeague() {
		return a.GetUpdateStatus()
	}

	a.mu.Lock()
	if a.updateBusy {
		cur := a.updateStatus
		a.mu.Unlock()
		return cur
	}
	if a.stagedUpdatePath != "" && a.updateStatus.State == updater.StateReady {
		cur := a.updateStatus
		a.mu.Unlock()
		return cur
	}
	a.updateBusy = true
	a.mu.Unlock()

	defer func() {
		a.mu.Lock()
		a.updateBusy = false
		a.mu.Unlock()
	}()

	a.setUpdateStatus(updater.Status{
		State:          updater.StateChecking,
		CurrentVersion: a.appVersion,
	})

	st, err := a.updaterSvc.CheckLatest(ctx, a.appVersion)
	if err != nil {
		// On automatic background checks, fail silently back to idle so offline users aren't bothered
		if !manual {
			st = updater.Status{
				State:          updater.StateIdle,
				CurrentVersion: a.appVersion,
			}
		}
		a.setUpdateStatus(st)
		return st
	}

	a.setUpdateStatus(st)

	// If an update is available and auto-update is enabled, download & apply automatically when idle
	if st.State == updater.StateAvailable && a.store.GetSettings().AutoUpdate && !manual {
		go a.downloadAndApply(ctx, st, true)
	}

	return st
}

func (a *App) InstallPendingUpdate() error {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	a.mu.Lock()
	st := a.updateStatus
	staged := a.stagedUpdatePath
	isInstaller := a.stagedIsInstaller
	busy := a.updateBusy
	a.mu.Unlock()

	if staged != "" {
		return a.applyAndRestart(st, staged, isInstaller)
	}
	if busy {
		return nil
	}

	if st.State != updater.StateAvailable && st.State != updater.StateReady {
		checked := a.runUpdateCheck(ctx, true)
		if checked.State != updater.StateAvailable {
			if checked.State == updater.StateError && checked.Error != "" {
				return fmt.Errorf("%s", checked.Error)
			}
			return nil
		}
		st = checked
	}

	go a.downloadAndApply(ctx, st, false)
	return nil
}

func (a *App) downloadAndApply(ctx context.Context, st updater.Status, automatic bool) {
	a.mu.Lock()
	if a.updateBusy {
		a.mu.Unlock()
		return
	}
	a.updateBusy = true
	a.mu.Unlock()

	dlStatus := st
	dlStatus.State = updater.StateDownloading
	dlStatus.Progress = 0
	a.setUpdateStatus(dlStatus)

	stagedPath, isInstaller, err := a.updaterSvc.DownloadAndStage(ctx, st, func(pct int) {
		progressStatus := dlStatus
		progressStatus.Progress = pct
		a.setUpdateStatus(progressStatus)
	})
	if err != nil {
		a.mu.Lock()
		a.updateBusy = false
		a.mu.Unlock()
		if automatic {
			// Keep update available so user can retry manually
			retrySt := st
			retrySt.State = updater.StateAvailable
			retrySt.Error = err.Error()
			a.setUpdateStatus(retrySt)
		} else {
			errSt := st
			errSt.State = updater.StateError
			errSt.Error = err.Error()
			a.setUpdateStatus(errSt)
		}
		return
	}

	readySt := st
	readySt.State = updater.StateReady
	readySt.Progress = 100
	a.mu.Lock()
	a.stagedUpdatePath = stagedPath
	a.stagedIsInstaller = isInstaller
	a.updateBusy = false
	a.mu.Unlock()
	a.setUpdateStatus(readySt)

	// If triggered automatically while user entered Champ Select or a match, or if installer requires UAC,
	// keep it staged and let the user apply with 1 click whenever convenient.
	if automatic && (a.isBusyInLeague() || isInstaller) {
		return
	}

	// Brief pause so the user sees the notification before restarting cleanly
	restartingSt := readySt
	restartingSt.State = updater.StateRestarting
	a.setUpdateStatus(restartingSt)
	time.Sleep(1500 * time.Millisecond)

	if err := a.applyAndRestart(readySt, stagedPath, isInstaller); err != nil {
		errSt := readySt
		errSt.State = updater.StateError
		errSt.Error = err.Error()
		a.setUpdateStatus(errSt)
	}
}

func (a *App) applyAndRestart(st updater.Status, stagedPath string, isInstaller bool) error {
	launchPath, err := updater.ApplyStagedUpdate(stagedPath, isInstaller)
	if err != nil {
		return err
	}

	restartingSt := st
	restartingSt.State = updater.StateRestarting
	a.setUpdateStatus(restartingSt)

	a.mu.Lock()
	a.quitting = true
	a.stagedUpdatePath = ""
	a.stagedIsInstaller = false
	guard := a.instanceGuard
	a.instanceGuard = nil
	a.mu.Unlock()

	// Release OS resources BEFORE launching the new instance so single-instance never prompts
	if a.hotkeyMgr != nil {
		a.hotkeyMgr.Stop()
	}
	if a.trayMgr != nil {
		a.trayMgr.Stop()
	}
	if guard != nil {
		guard.Close()
	}

	if err := updater.LaunchUpdatedProcess(launchPath, isInstaller); err != nil {
		return err
	}

	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
	return nil
}
