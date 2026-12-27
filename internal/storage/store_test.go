package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsZoomPercent(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	if got := store.GetSettings().ZoomPercent; got != DefaultZoomPercent {
		t.Fatalf("expected default zoom %d, got %d", DefaultZoomPercent, got)
	}

	// Valid value persists across reloads
	s := store.GetSettings()
	s.ZoomPercent = 120
	saved, err := store.SaveSettings(s)
	if err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}
	if saved.ZoomPercent != 120 {
		t.Fatalf("expected saved zoom 120, got %d", saved.ZoomPercent)
	}

	reloaded, err := NewStore(dir)
	if err != nil {
		t.Fatalf("reload NewStore failed: %v", err)
	}
	if got := reloaded.GetSettings().ZoomPercent; got != 120 {
		t.Fatalf("expected reloaded zoom 120, got %d", got)
	}

	// Out-of-bounds clamping
	s.ZoomPercent = 40
	saved, err = store.SaveSettings(s)
	if err != nil {
		t.Fatalf("SaveSettings low clamp failed: %v", err)
	}
	if saved.ZoomPercent != MinZoomPercent {
		t.Fatalf("expected clamped min zoom %d, got %d", MinZoomPercent, saved.ZoomPercent)
	}

	s.ZoomPercent = 300
	saved, err = store.SaveSettings(s)
	if err != nil {
		t.Fatalf("SaveSettings high clamp failed: %v", err)
	}
	if saved.ZoomPercent != MaxZoomPercent {
		t.Fatalf("expected clamped max zoom %d, got %d", MaxZoomPercent, saved.ZoomPercent)
	}

	// Legacy library.json without zoomPercent defaults to 100
	legacyDir := t.TempDir()
	legacyJSON := `{"schemaVersion":1,"runePages":[],"itemSets":[],"settings":{"language":"es_ES","flashKey":"F"}}`
	if err := os.WriteFile(filepath.Join(legacyDir, "library.json"), []byte(legacyJSON), 0o644); err != nil {
		t.Fatalf("write legacy library failed: %v", err)
	}
	legacyStore, err := NewStore(legacyDir)
	if err != nil {
		t.Fatalf("load legacy store failed: %v", err)
	}
	if got := legacyStore.GetSettings().ZoomPercent; got != DefaultZoomPercent {
		t.Fatalf("expected legacy zoom default %d, got %d", DefaultZoomPercent, got)
	}
}

func TestSaveRunePageAppendsAtEndAndReorderPersists(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	p1, err := store.SaveRunePage(RunePage{Name: "Page 1", ChampionID: 103, IsPrimary: true})
	if err != nil {
		t.Fatalf("save p1 failed: %v", err)
	}
	p2, err := store.SaveRunePage(RunePage{Name: "Page 2", ChampionID: 103})
	if err != nil {
		t.Fatalf("save p2 failed: %v", err)
	}
	otherChamp, err := store.SaveRunePage(RunePage{Name: "Other", ChampionID: 238, IsPrimary: true})
	if err != nil {
		t.Fatalf("save otherChamp failed: %v", err)
	}
	p3, err := store.SaveRunePage(RunePage{Name: "Page 3", ChampionID: 103})
	if err != nil {
		t.Fatalf("save p3 failed: %v", err)
	}

	champOrder := func(lib Library, champID int) []string {
		var ids []string
		for _, p := range lib.RunePages {
			if p.ChampionID == champID {
				ids = append(ids, p.ID)
			}
		}
		return ids
	}

	got := champOrder(store.GetLibrary(), 103)
	want := []string{p1.ID, p2.ID, p3.ID}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected append order %v, got %v", want, got)
		}
	}

	// Updating an existing page keeps its position instead of jumping to 2nd place
	p2.Name = "Page 2 Edited"
	if _, err := store.SaveRunePage(p2); err != nil {
		t.Fatalf("update p2 failed: %v", err)
	}
	got = champOrder(store.GetLibrary(), 103)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected preserved order after edit %v, got %v", want, got)
		}
	}

	// Reordering persists across reloads and leaves other champions untouched
	desired := []string{p3.ID, p1.ID, p2.ID}
	if _, err := store.ReorderRunePages(103, desired); err != nil {
		t.Fatalf("ReorderRunePages failed: %v", err)
	}

	reloaded, err := NewStore(dir)
	if err != nil {
		t.Fatalf("reload NewStore failed: %v", err)
	}
	got = champOrder(reloaded.GetLibrary(), 103)
	for i := range desired {
		if got[i] != desired[i] {
			t.Fatalf("expected reordered %v, got %v", desired, got)
		}
	}
	otherGot := champOrder(reloaded.GetLibrary(), 238)
	if len(otherGot) != 1 || otherGot[0] != otherChamp.ID {
		t.Fatalf("expected other champion untouched, got %v", otherGot)
	}
}

func TestReorderItemSetsAndShowOnChampSelectDefault(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	if !store.GetSettings().ShowOnChampSelect {
		t.Fatalf("expected ShowOnChampSelect default true")
	}

	s1, err := store.SaveItemSet(ItemSet{Title: "Set 1", ChampionID: 13})
	if err != nil {
		t.Fatalf("save s1 failed: %v", err)
	}
	s2, err := store.SaveItemSet(ItemSet{Title: "Set 2", ChampionID: 13})
	if err != nil {
		t.Fatalf("save s2 failed: %v", err)
	}
	other, err := store.SaveItemSet(ItemSet{Title: "Other", ChampionID: 103})
	if err != nil {
		t.Fatalf("save other failed: %v", err)
	}
	s3, err := store.SaveItemSet(ItemSet{Title: "Set 3", ChampionID: 13})
	if err != nil {
		t.Fatalf("save s3 failed: %v", err)
	}

	champOrder := func(lib Library, champID int) []string {
		var ids []string
		for _, is := range lib.ItemSets {
			if is.ChampionID == champID {
				ids = append(ids, is.ID)
			}
		}
		return ids
	}

	desired := []string{s3.ID, s1.ID, s2.ID}
	if _, err := store.ReorderItemSets(13, desired); err != nil {
		t.Fatalf("ReorderItemSets failed: %v", err)
	}

	reloaded, err := NewStore(dir)
	if err != nil {
		t.Fatalf("reload NewStore failed: %v", err)
	}
	got := champOrder(reloaded.GetLibrary(), 13)
	for i := range desired {
		if got[i] != desired[i] {
			t.Fatalf("expected reordered item sets %v, got %v", desired, got)
		}
	}
	otherGot := champOrder(reloaded.GetLibrary(), 103)
	if len(otherGot) != 1 || otherGot[0] != other.ID {
		t.Fatalf("expected other champion item set untouched, got %v", otherGot)
	}

	// Legacy library.json without showOnChampSelect defaults to true, while explicit false is preserved
	legacyDir := t.TempDir()
	legacyJSON := `{"schemaVersion":1,"runePages":[],"itemSets":[],"settings":{"language":"es_ES","flashKey":"D"}}`
	if err := os.WriteFile(filepath.Join(legacyDir, "library.json"), []byte(legacyJSON), 0o644); err != nil {
		t.Fatalf("write legacy library failed: %v", err)
	}
	legacyStore, err := NewStore(legacyDir)
	if err != nil {
		t.Fatalf("load legacy store failed: %v", err)
	}
	if !legacyStore.GetSettings().ShowOnChampSelect {
		t.Fatalf("expected legacy ShowOnChampSelect default true")
	}
	settings := legacyStore.GetSettings()
	settings.ShowOnChampSelect = false
	if _, err := legacyStore.SaveSettings(settings); err != nil {
		t.Fatalf("save ShowOnChampSelect=false failed: %v", err)
	}
	reloadedLegacy, err := NewStore(legacyDir)
	if err != nil {
		t.Fatalf("reload legacy store failed: %v", err)
	}
	if reloadedLegacy.GetSettings().ShowOnChampSelect {
		t.Fatalf("expected persisted ShowOnChampSelect=false")
	}
}
