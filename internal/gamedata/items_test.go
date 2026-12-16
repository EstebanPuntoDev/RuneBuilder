package gamedata

import (
	"strings"
	"testing"
)

func TestParseItemsBilingualSearchAliases(t *testing.T) {
	esJSON := `{
		"data": {
			"3003": {
				"name": "Bastón del Arcángel",
				"plaintext": "Aumenta el poder de habilidad según el maná",
				"maps": {"11": true, "12": true},
				"gold": {"total": 2900, "base": 500, "sell": 2030, "purchasable": true},
				"image": {"full": "3003.png"}
			},
			"3040": {
				"name": "Abrazo del Serafín",
				"specialRecipe": 3003,
				"inStore": false,
				"maps": {"11": true, "12": true},
				"gold": {"total": 2900, "purchasable": false},
				"image": {"full": "3040.png"}
			},
			"8010": {
				"name": "Maldición de la Carta de Sangre",
				"plaintext": "",
				"maps": {"11": true, "12": true},
				"gold": {"total": 2900, "base": 800, "sell": 2030, "purchasable": true},
				"image": {"full": "8010.png"}
			}
		}
	}`

	enJSON := `{
		"data": {
			"3003": {
				"name": "Archangel's Staff",
				"plaintext": "Increases AP based on mana",
				"maps": {"11": true, "12": true},
				"gold": {"total": 2900, "base": 500, "sell": 2030, "purchasable": true},
				"image": {"full": "3003.png"}
			},
			"3040": {
				"name": "Seraph's Embrace",
				"specialRecipe": 3003,
				"inStore": false,
				"maps": {"11": true, "12": true},
				"gold": {"total": 2900, "purchasable": false},
				"image": {"full": "3040.png"}
			},
			"8010": {
				"name": "Bloodletter's Curse",
				"plaintext": "",
				"maps": {"11": true, "12": true},
				"gold": {"total": 2900, "base": 800, "sell": 2030, "purchasable": true},
				"image": {"full": "8010.png"}
			}
		}
	}`

	items, err := parseItemsFromPayloads("16.24.1", []byte(esJSON), []byte(enJSON))
	if err != nil {
		t.Fatalf("parseItemsFromPayloads failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 purchasable items, got %d", len(items))
	}

	byID := map[int]Item{}
	for _, it := range items {
		byID[it.ID] = it
	}

	archangel := byID[3003]
	if archangel.Name != "Bastón del Arcángel" {
		t.Fatalf("unexpected primary name: %q", archangel.Name)
	}
	joinedAlt := strings.Join(archangel.AltNames, " | ")
	for _, want := range []string{"Archangel's Staff", "Abrazo del Serafín", "Seraph's Embrace"} {
		if !strings.Contains(joinedAlt, want) {
			t.Fatalf("expected %q in AltNames (%q)", want, joinedAlt)
		}
		if !strings.Contains(archangel.Plaintext, want) {
			t.Fatalf("expected %q in Plaintext (%q)", want, archangel.Plaintext)
		}
	}

	bloodletter := byID[8010]
	if len(bloodletter.AltNames) != 1 || bloodletter.AltNames[0] != "Bloodletter's Curse" {
		t.Fatalf("expected Bloodletter's Curse in AltNames, got %v", bloodletter.AltNames)
	}
}
