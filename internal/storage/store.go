package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

type RunePage struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	ChampionID      int      `json:"championId"` // 0 = General / Universal
	PrimaryStyleID  int      `json:"primaryStyleId"`
	SubStyleID      int      `json:"subStyleId"`
	SelectedPerkIDs []int    `json:"selectedPerkIds"` // 9 slots: 4 primary + 2 secondary + 3 shards
	Spell1ID        int      `json:"spell1Id"`        // Optional D spell
	Spell2ID        int      `json:"spell2Id"`        // Optional F spell
	LinkedItemSetID string   `json:"linkedItemSetId"` // Optional linked ItemSet ID
	Tags            []string `json:"tags"`
	Notes           string   `json:"notes"`
	Mode            string   `json:"mode"` // "SR", "ARAM", "ALL"
	IsPrimary       bool     `json:"isPrimary"`
	CreatedAt       int64    `json:"createdAt"`
	UpdatedAt       int64    `json:"updatedAt"`
}

type ItemEntry struct {
	ID    int `json:"id"`
	Count int `json:"count"`
}

type ItemBlock struct {
	ID    string      `json:"id"`
	Title string      `json:"title"`
	Items []ItemEntry `json:"items"`
}

type ItemSet struct {
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	ChampionID int         `json:"championId"` // 0 = All champions
	Map        string      `json:"map"`        // "SR", "ARAM", "any"
	Blocks     []ItemBlock `json:"blocks"`
	Tags       []string    `json:"tags"`
	Notes      string      `json:"notes"`
	CreatedAt  int64       `json:"createdAt"`
	UpdatedAt  int64       `json:"updatedAt"`
}

const (
	MinZoomPercent     = 70
	MaxZoomPercent     = 150
	DefaultZoomPercent = 100
)

func clampZoomPercent(v int) int {
	if v <= 0 {
		return DefaultZoomPercent
	}
	if v < MinZoomPercent {
		return MinZoomPercent
	}
	if v > MaxZoomPercent {
		return MaxZoomPercent
	}
	return v
}

type Settings struct {
	Language              string `json:"language"`              // "es_ES" | "en_US"
	ZoomPercent           int    `json:"zoomPercent"`           // 70..150, default 100
	FlashKey              string `json:"flashKey"`              // "D" | "F"
	AutoImportOnLockIn    bool   `json:"autoImportOnLockIn"`
	AutoImportSpells      bool   `json:"autoImportSpells"`
	AutoSyncLinkedItems   bool   `json:"autoSyncLinkedItems"`
	ManagedRunePageID     int    `json:"managedRunePageId"`     // 0 = auto-managed RuneBuilder slot
	ManagedRunePagePrefix string `json:"managedRunePagePrefix"` // Default "RuneBuilder"
	MinimizeToTrayOnClose bool   `json:"minimizeToTrayOnClose"`
	HideToTrayInGame      bool   `json:"hideToTrayInGame"`
	ShowOnChampSelect     bool   `json:"showOnChampSelect"`
	DormantModeInGame     bool   `json:"dormantModeInGame"`
	AutoUpdate            bool   `json:"autoUpdate"`
	OverlayEnabled        bool   `json:"overlayEnabled"`
	OverlayHotkey         string `json:"overlayHotkey"` // "Ctrl+X" | "Alt+X" | "Ctrl+Shift+X" | "F9"
	FavoriteChampionIDs   []int  `json:"favoriteChampionIds"`
}

type Library struct {
	SchemaVersion         int        `json:"schemaVersion"`
	RunePages             []RunePage `json:"runePages"`
	ItemSets              []ItemSet  `json:"itemSets"`
	Settings              Settings   `json:"settings"`
	LastManagedRunePageID int        `json:"lastManagedRunePageId,omitempty"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	lib      Library
}

func DefaultSettings() Settings {
	return Settings{
		Language:              "es_ES",
		ZoomPercent:           DefaultZoomPercent,
		FlashKey:              "D",
		AutoImportOnLockIn:    false,
		AutoImportSpells:      true,
		AutoSyncLinkedItems:   true,
		ManagedRunePageID:     0,
		ManagedRunePagePrefix: "RuneBuilder",
		MinimizeToTrayOnClose: true,
		HideToTrayInGame:      true,
		ShowOnChampSelect:     true,
		DormantModeInGame:     true,
		AutoUpdate:            true,
		OverlayEnabled:        true,
		OverlayHotkey:         "Ctrl+X",
		FavoriteChampionIDs:   []int{},
	}
}

func normalizeOverlayHotkey(v string) string {
	switch v {
	case "Ctrl+X", "Alt+X", "Ctrl+Shift+X", "F9":
		return v
	default:
		return "Ctrl+X"
	}
}

func NewStore(appDataDir string) (*Store, error) {
	if err := os.MkdirAll(appDataDir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{
		filePath: filepath.Join(appDataDir, "library.json"),
		lib: Library{
			SchemaVersion: 1,
			RunePages:     []RunePage{},
			ItemSets:      []ItemSet{},
			Settings:      DefaultSettings(),
		},
	}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	var lib Library
	if err := json.Unmarshal(data, &lib); err != nil {
		return err
	}
	if lib.RunePages == nil {
		lib.RunePages = []RunePage{}
	}
	if lib.ItemSets == nil {
		lib.ItemSets = []ItemSet{}
	}
	if lib.Settings.Language == "" {
		lib.Settings = DefaultSettings()
	}
	lib.Settings.ZoomPercent = clampZoomPercent(lib.Settings.ZoomPercent)
	if lib.Settings.FlashKey != "D" && lib.Settings.FlashKey != "F" {
		lib.Settings.FlashKey = "D"
	}
	if lib.Settings.ManagedRunePagePrefix == "" {
		lib.Settings.ManagedRunePagePrefix = "RuneBuilder"
	}
	if lib.Settings.OverlayHotkey == "" {
		lib.Settings.OverlayEnabled = true
		lib.Settings.OverlayHotkey = "Ctrl+X"
	} else {
		lib.Settings.OverlayHotkey = normalizeOverlayHotkey(lib.Settings.OverlayHotkey)
	}
	if !bytes.Contains(data, []byte(`"showOnChampSelect"`)) {
		lib.Settings.ShowOnChampSelect = true
	}
	if !bytes.Contains(data, []byte(`"autoUpdate"`)) {
		lib.Settings.AutoUpdate = true
	}
	if lib.Settings.FavoriteChampionIDs == nil {
		lib.Settings.FavoriteChampionIDs = []int{}
	}
	s.lib = lib
	return nil
}

func (s *Store) saveLocked() error {
	s.lib.SchemaVersion = 1
	data, err := json.MarshalIndent(s.lib, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

func (s *Store) GetLibrary() Library {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lib
}

func (s *Store) GetSettings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lib.Settings
}

func (s *Store) GetLastManagedRunePageID() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lib.LastManagedRunePageID
}

func (s *Store) SetLastManagedRunePageID(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lib.LastManagedRunePageID == id {
		return nil
	}
	s.lib.LastManagedRunePageID = id
	return s.saveLocked()
}

func (s *Store) SaveSettings(settings Settings) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if settings.Language != "en_US" {
		settings.Language = "es_ES"
	}
	settings.ZoomPercent = clampZoomPercent(settings.ZoomPercent)
	if settings.FlashKey != "F" {
		settings.FlashKey = "D"
	}
	if settings.ManagedRunePagePrefix == "" {
		settings.ManagedRunePagePrefix = "RuneBuilder"
	}
	settings.OverlayHotkey = normalizeOverlayHotkey(settings.OverlayHotkey)
	if settings.FavoriteChampionIDs == nil {
		settings.FavoriteChampionIDs = []int{}
	}
	s.lib.Settings = settings
	if err := s.saveLocked(); err != nil {
		return Settings{}, err
	}
	return s.lib.Settings, nil
}

func (s *Store) ToggleFavoriteChampion(championID int) ([]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	favs := s.lib.Settings.FavoriteChampionIDs
	found := false
	next := make([]int, 0, len(favs)+1)
	for _, id := range favs {
		if id == championID {
			found = true
			continue
		}
		next = append(next, id)
	}
	if !found {
		next = append(next, championID)
	}
	s.lib.Settings.FavoriteChampionIDs = next
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return next, nil
}

func (s *Store) SaveRunePage(page RunePage) (RunePage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()
	if page.ID == "" {
		page.ID = uuid.NewString()
		page.CreatedAt = now
	}
	page.UpdatedAt = now
	if page.Tags == nil {
		page.Tags = []string{}
	}
	if page.SelectedPerkIDs == nil {
		page.SelectedPerkIDs = make([]int, 9)
	}
	if page.Mode == "" {
		page.Mode = "SR"
	}

	// If marked primary for a champion, unmark other pages of the same champion
	if page.IsPrimary && page.ChampionID > 0 {
		for i := range s.lib.RunePages {
			if s.lib.RunePages[i].ChampionID == page.ChampionID && s.lib.RunePages[i].ID != page.ID {
				s.lib.RunePages[i].IsPrimary = false
			}
		}
	}

	updated := false
	for i := range s.lib.RunePages {
		if s.lib.RunePages[i].ID == page.ID {
			if page.CreatedAt == 0 {
				page.CreatedAt = s.lib.RunePages[i].CreatedAt
			}
			s.lib.RunePages[i] = page
			updated = true
			break
		}
	}
	if !updated {
		s.lib.RunePages = append(s.lib.RunePages, page)
	}

	if err := s.saveLocked(); err != nil {
		return RunePage{}, err
	}
	return page, nil
}

func (s *Store) ReorderRunePages(championID int, orderedIDs []string) ([]RunePage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	champPagesByID := make(map[string]RunePage)
	champSlots := make([]int, 0)
	for i, p := range s.lib.RunePages {
		if p.ChampionID == championID {
			champPagesByID[p.ID] = p
			champSlots = append(champSlots, i)
		}
	}
	if len(champSlots) <= 1 {
		return s.lib.RunePages, nil
	}

	reordered := make([]RunePage, 0, len(champSlots))
	placed := make(map[string]bool, len(champSlots))
	for _, id := range orderedIDs {
		if p, ok := champPagesByID[id]; ok && !placed[id] {
			reordered = append(reordered, p)
			placed[id] = true
		}
	}
	// Keep any remaining pages of this champion in their existing relative order.
	for _, slot := range champSlots {
		p := s.lib.RunePages[slot]
		if !placed[p.ID] {
			reordered = append(reordered, p)
			placed[p.ID] = true
		}
	}

	for idx, slot := range champSlots {
		s.lib.RunePages[slot] = reordered[idx]
	}

	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return s.lib.RunePages, nil
}

func (s *Store) DeleteRunePage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]RunePage, 0, len(s.lib.RunePages))
	for _, p := range s.lib.RunePages {
		if p.ID != id {
			next = append(next, p)
		}
	}
	s.lib.RunePages = next
	return s.saveLocked()
}

func (s *Store) GetRunePageByID(id string) (RunePage, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.lib.RunePages {
		if p.ID == id {
			return p, true
		}
	}
	return RunePage{}, false
}

func (s *Store) FindPrimaryRunePageForChampion(championID int) (RunePage, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.lib.RunePages {
		if p.ChampionID == championID && p.IsPrimary {
			return p, true
		}
	}
	return RunePage{}, false
}

func (s *Store) SaveItemSet(set ItemSet) (ItemSet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()
	if set.ID == "" {
		set.ID = uuid.NewString()
		set.CreatedAt = now
	}
	set.UpdatedAt = now
	if set.Tags == nil {
		set.Tags = []string{}
	}
	if set.Blocks == nil {
		set.Blocks = []ItemBlock{}
	}
	for i := range set.Blocks {
		if set.Blocks[i].ID == "" {
			set.Blocks[i].ID = uuid.NewString()
		}
		if set.Blocks[i].Items == nil {
			set.Blocks[i].Items = []ItemEntry{}
		}
	}
	if set.Map == "" {
		set.Map = "SR"
	}

	updated := false
	for i := range s.lib.ItemSets {
		if s.lib.ItemSets[i].ID == set.ID {
			if set.CreatedAt == 0 {
				set.CreatedAt = s.lib.ItemSets[i].CreatedAt
			}
			s.lib.ItemSets[i] = set
			updated = true
			break
		}
	}
	if !updated {
		s.lib.ItemSets = append(s.lib.ItemSets, set)
	}

	if err := s.saveLocked(); err != nil {
		return ItemSet{}, err
	}
	return set, nil
}

func (s *Store) ReorderItemSets(championID int, orderedIDs []string) ([]ItemSet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	champSetsByID := make(map[string]ItemSet)
	champSlots := make([]int, 0)
	for i, is := range s.lib.ItemSets {
		if is.ChampionID == championID {
			champSetsByID[is.ID] = is
			champSlots = append(champSlots, i)
		}
	}
	if len(champSlots) <= 1 {
		return s.lib.ItemSets, nil
	}

	reordered := make([]ItemSet, 0, len(champSlots))
	placed := make(map[string]bool, len(champSlots))
	for _, id := range orderedIDs {
		if is, ok := champSetsByID[id]; ok && !placed[id] {
			reordered = append(reordered, is)
			placed[id] = true
		}
	}
	// Keep any remaining item sets of this champion in their existing relative order.
	for _, slot := range champSlots {
		is := s.lib.ItemSets[slot]
		if !placed[is.ID] {
			reordered = append(reordered, is)
			placed[is.ID] = true
		}
	}

	for idx, slot := range champSlots {
		s.lib.ItemSets[slot] = reordered[idx]
	}

	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return s.lib.ItemSets, nil
}

func (s *Store) DeleteItemSet(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]ItemSet, 0, len(s.lib.ItemSets))
	for _, is := range s.lib.ItemSets {
		if is.ID != id {
			next = append(next, is)
		}
	}
	s.lib.ItemSets = next
	// Also clear dangling references on rune pages
	for i := range s.lib.RunePages {
		if s.lib.RunePages[i].LinkedItemSetID == id {
			s.lib.RunePages[i].LinkedItemSetID = ""
		}
	}
	return s.saveLocked()
}

func (s *Store) GetItemSetByID(id string) (ItemSet, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, is := range s.lib.ItemSets {
		if is.ID == id {
			return is, true
		}
	}
	return ItemSet{}, false
}

func (s *Store) ExportJSON() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := json.MarshalIndent(s.lib, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *Store) ImportJSON(rawJSON string, replace bool) (Library, error) {
	var incoming Library
	if err := json.Unmarshal([]byte(rawJSON), &incoming); err != nil {
		return Library{}, fmt.Errorf("JSON inválido: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if replace {
		if incoming.RunePages == nil {
			incoming.RunePages = []RunePage{}
		}
		if incoming.ItemSets == nil {
			incoming.ItemSets = []ItemSet{}
		}
		s.lib.RunePages = incoming.RunePages
		s.lib.ItemSets = incoming.ItemSets
	} else {
		existingPages := make(map[string]int, len(s.lib.RunePages))
		for i, p := range s.lib.RunePages {
			existingPages[p.ID] = i
		}
		for _, p := range incoming.RunePages {
			if p.ID == "" {
				p.ID = uuid.NewString()
			}
			if idx, ok := existingPages[p.ID]; ok {
				s.lib.RunePages[idx] = p
			} else {
				s.lib.RunePages = append(s.lib.RunePages, p)
			}
		}

		existingSets := make(map[string]int, len(s.lib.ItemSets))
		for i, is := range s.lib.ItemSets {
			existingSets[is.ID] = i
		}
		for _, is := range incoming.ItemSets {
			if is.ID == "" {
				is.ID = uuid.NewString()
			}
			if idx, ok := existingSets[is.ID]; ok {
				s.lib.ItemSets[idx] = is
			} else {
				s.lib.ItemSets = append(s.lib.ItemSets, is)
			}
		}
	}

	if err := s.saveLocked(); err != nil {
		return Library{}, err
	}
	return s.lib, nil
}
