package lcu

import (
	"encoding/json"
	"testing"
)

func TestParseChampSelectSession(t *testing.T) {
	// 1. Draft Hovering (not locked in yet)
	hoverJSON := json.RawMessage(`{
		"localPlayerCellId": 2,
		"myTeam": [
			{"cellId": 2, "championId": 0, "championPickIntent": 103, "spell1Id": 4, "spell2Id": 14, "assignedPosition": "middle"}
		],
		"actions": [[
			{"actorCellId": 2, "championId": 103, "completed": false, "isInProgress": true, "type": "pick"}
		]]
	}`)
	st := ParseChampSelectSession(hoverJSON, 11)
	if !st.Active || st.ChampionID != 103 || st.IsLockedIn || !st.IsHovering {
		t.Fatalf("unexpected hover state: %+v", st)
	}

	// 2. Draft Locked In
	lockJSON := json.RawMessage(`{
		"localPlayerCellId": 2,
		"myTeam": [
			{"cellId": 2, "championId": 103, "championPickIntent": 103, "spell1Id": 4, "spell2Id": 14, "assignedPosition": "middle"}
		],
		"actions": [[
			{"actorCellId": 2, "championId": 103, "completed": true, "isInProgress": false, "type": "pick"}
		]]
	}`)
	st2 := ParseChampSelectSession(lockJSON, 11)
	if !st2.Active || st2.ChampionID != 103 || !st2.IsLockedIn || st2.IsHovering {
		t.Fatalf("unexpected lock state: %+v", st2)
	}

	// 3. ARAM (no pick actions -> immediately locked in)
	aramJSON := json.RawMessage(`{
		"localPlayerCellId": 0,
		"myTeam": [
			{"cellId": 0, "championId": 222, "spell1Id": 4, "spell2Id": 32}
		],
		"actions": []
	}`)
	st3 := ParseChampSelectSession(aramJSON, 12)
	if !st3.Active || st3.ChampionID != 222 || !st3.IsLockedIn || st3.MapID != 12 {
		t.Fatalf("unexpected ARAM state: %+v", st3)
	}
}

func TestFormatLCURunePageName(t *testing.T) {
	cases := []struct {
		name     string
		champ    string
		pageName string
		lang     string
		want     string
	}{
		{
			name:     "Skill-Capped recommended in Spanish",
			champ:    "Ryze",
			pageName: "SC Mid · Recommended Build",
			lang:     "es_ES",
			want:     "Ryze - Recomendada",
		},
		{
			name:     "Skill-Capped scaling in Spanish",
			champ:    "Ryze",
			pageName: "SC Mid · Scaling Build",
			lang:     "es_ES",
			want:     "Ryze - Escalado",
		},
		{
			name:     "Skill-Capped recommended in English",
			champ:    "Qiyana",
			pageName: "SC Mid · Recommended Build",
			lang:     "en_US",
			want:     "Qiyana - Recommended",
		},
		{
			name:     "Skill-Capped variant containing champion name",
			champ:    "Syndra",
			pageName: "SC Mid · Oneshot Syndra Build",
			lang:     "es_ES",
			want:     "Syndra - Oneshot",
		},
		{
			name:     "Custom user label without champion",
			champ:    "Ahri",
			pageName: "Escalado",
			lang:     "es_ES",
			want:     "Ahri - Escalado",
		},
		{
			name:     "Custom label already prefixed with champion",
			champ:    "Ahri",
			pageName: "Ahri - vs AP",
			lang:     "es_ES",
			want:     "Ahri - vs AP",
		},
		{
			name:     "Default new page name",
			champ:    "Ahri",
			pageName: "Ahri #1",
			lang:     "es_ES",
			want:     "Ahri - #1",
		},
		{
			name:     "Long champion name truncated cleanly to 25 runes",
			champ:    "Aurelion Sol",
			pageName: "SC Mid · Recommended Build",
			lang:     "es_ES",
			want:     "Aurelion Sol - Recomendad",
		},
		{
			name:     "General page without champion",
			champ:    "",
			pageName: "Mago Escalado",
			lang:     "es_ES",
			want:     "Mago Escalado",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatLCURunePageName(tc.champ, tc.pageName, tc.lang)
			if got != tc.want {
				t.Fatalf("FormatLCURunePageName(%q, %q, %q) = %q, want %q", tc.champ, tc.pageName, tc.lang, got, tc.want)
			}
			if len([]rune(got)) > 25 {
				t.Fatalf("expected <= 25 runes, got %d (%q)", len([]rune(got)), got)
			}
		})
	}
}
