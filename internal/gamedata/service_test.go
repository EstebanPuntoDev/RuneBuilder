package gamedata

import (
	"testing"
)

func TestGetBundleLiveESAndEN(t *testing.T) {
	svc := NewService(t.TempDir())

	es, err := svc.GetBundle("es_ES", false)
	if err != nil {
		t.Fatalf("failed to fetch es_ES bundle: %v", err)
	}
	if es.Version == "" {
		t.Fatal("expected non-empty patch version")
	}
	if len(es.Champions) < 160 {
		t.Fatalf("expected >=160 champions, got %d", len(es.Champions))
	}
	if len(es.RuneTrees) != 5 {
		t.Fatalf("expected 5 rune trees, got %d", len(es.RuneTrees))
	}
	if len(es.StatShardRows) != 3 {
		t.Fatalf("expected 3 stat shard rows, got %d", len(es.StatShardRows))
	}
	for i, row := range es.StatShardRows {
		if len(row.Shards) != 3 {
			t.Fatalf("row %d expected 3 shards, got %d", i, len(row.Shards))
		}
	}
	if len(es.SummonerSpells) < 9 {
		t.Fatalf("expected >=9 summoner spells, got %d", len(es.SummonerSpells))
	}
	if len(es.Items) < 100 {
		t.Fatalf("expected >=100 purchasable items, got %d", len(es.Items))
	}

	// Verify cache hit works cleanly
	esCached, err := svc.GetBundle("es_ES", false)
	if err != nil {
		t.Fatalf("cached fetch failed: %v", err)
	}
	if esCached.Version != es.Version {
		t.Fatalf("expected same version from cache")
	}

	t.Logf("Patch %s | Champions: %d | Trees: %d | Shards: 3x3 | Spells: %d | Items: %d",
		es.Version, len(es.Champions), len(es.RuneTrees), len(es.SummonerSpells), len(es.Items))
}
