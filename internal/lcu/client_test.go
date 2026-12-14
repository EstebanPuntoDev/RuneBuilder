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
