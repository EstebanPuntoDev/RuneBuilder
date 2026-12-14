package skillcapped

import (
	"os"
	"testing"

	"RuneBuilder/internal/gamedata"
)

func sampleTrees() []gamedata.RuneTree {
	return []gamedata.RuneTree{
		{
			ID: 8200, Key: "Sorcery", Name: "Sorcery",
			Slots: []gamedata.RuneSlot{
				{Runes: []gamedata.Rune{{ID: 8214}, {ID: 8229}, {ID: 8230}, {ID: 8992}}},
				{Runes: []gamedata.Rune{{ID: 8224}, {ID: 8226}, {ID: 8275}}},
				{Runes: []gamedata.Rune{{ID: 8210}, {ID: 8234}, {ID: 8233}}},
				{Runes: []gamedata.Rune{{ID: 8237}, {ID: 8232}, {ID: 8236}}},
			},
		},
		{
			ID: 8300, Key: "Inspiration", Name: "Inspiration",
			Slots: []gamedata.RuneSlot{
				{Runes: []gamedata.Rune{{ID: 8351}, {ID: 8360}, {ID: 8369}}},
				{Runes: []gamedata.Rune{{ID: 8306}, {ID: 8304}, {ID: 8321}}},
				{Runes: []gamedata.Rune{{ID: 8313}, {ID: 8352}, {ID: 8345}}},
				{Runes: []gamedata.Rune{{ID: 8347}, {ID: 8410}, {ID: 8316}}},
			},
		},
	}
}

func TestParseGuideHTMLSynthetic(t *testing.T) {
	html := `<html><head><title>Ryze Mid Build Guide - Patch 26.23</title></head><body>
<script>self.__next_f.push([1,"{\"championSlugToId\":{\"ryze\":\"Ryze\"},\"guideRolesByChampionId\":{\"Ryze\":[\"MIDDLE\",\"TOP\"]},\"displayTier\":\"B\",\"patchWarning\":{\"patch\":\"Patch 26.23\"},\"builds\":[{\"id\":\"ztaeqd3\",\"label\":\"Recommended Build\"},{\"id\":\"build-1\",\"label\":\"Scaling Mobility Setup\"}],\"activeBuildId\":\"ztaeqd3\",\"buildHrefs\":{\"ztaeqd3\":\"/builds/ryze/mid/ztaeqd3\",\"build-1\":\"/builds/ryze/mid/build-1\"},\"buildData\":{\"runesv3\":{\"primary\":{\"tree\":\"Sorcery\",\"activeRuneIds\":[8226,8237,8992,8210]},\"secondary\":{\"tree\":\"Inspiration\",\"activeRuneIds\":[8313,8321]},\"stats\":[\"5008\",\"5010\",\"5011\"],\"summonerSpells\":[\"SummonerFlash\",\"SummonerHaste\"]},\"itemsSimpleV1\":{\"startingItems\":{\"items\":[{\"itemId\":\"1027\",\"quantity\":1},{\"itemId\":\"2031\",\"quantity\":1}]},\"itemGroups\":[{\"title\":\"Core Build\",\"items\":[{\"itemId\":\"6657\"},{\"itemId\":\"3020\"},{\"itemId\":\"3040\"}]}]}}}"])</script>
</body></html>`

	res, err := ParseGuideHTML(html, "https://www.skill-capped.com/lol/guides/builds/ryze/mid", sampleTrees())
	if err != nil {
		t.Fatalf("ParseGuideHTML failed: %v", err)
	}

	if res.ChampionKey != "Ryze" || res.Role != "mid" {
		t.Fatalf("unexpected champ/role: %s / %s", res.ChampionKey, res.Role)
	}
	if res.Patch != "26.23" || res.Tier != "B" {
		t.Fatalf("unexpected patch/tier: %s / %s", res.Patch, res.Tier)
	}
	if len(res.AvailableRoles) != 2 || res.AvailableRoles[0] != "mid" || res.AvailableRoles[1] != "top" {
		t.Fatalf("unexpected availableRoles: %v", res.AvailableRoles)
	}
	if len(res.Builds) != 2 || res.ActiveBuildID != "ztaeqd3" || res.ActiveBuildName != "Recommended Build" {
		t.Fatalf("unexpected builds: %+v active=%s/%s", res.Builds, res.ActiveBuildID, res.ActiveBuildName)
	}
	if res.PrimaryStyleID != 8200 || res.SubStyleID != 8300 {
		t.Fatalf("unexpected styles: %d / %d", res.PrimaryStyleID, res.SubStyleID)
	}

	// Primary runes must be reordered to [keystone, tier1, tier2, tier3]
	wantPerks := []int{8992, 8226, 8210, 8237, 8321, 8313, 5008, 5010, 5011}
	for i, want := range wantPerks {
		if res.SelectedPerkIDs[i] != want {
			t.Fatalf("perk[%d] = %d, want %d (all=%v)", i, res.SelectedPerkIDs[i], want, res.SelectedPerkIDs)
		}
	}
	if res.Spell1Key != "SummonerFlash" || res.Spell2Key != "SummonerHaste" {
		t.Fatalf("unexpected spells: %s / %s", res.Spell1Key, res.Spell2Key)
	}
	if len(res.ItemBlocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(res.ItemBlocks))
	}
	if res.ItemBlocks[0].Title != "Starting Items" || len(res.ItemBlocks[0].Items) != 2 || res.ItemBlocks[0].Items[0].ID != 1027 {
		t.Fatalf("unexpected starting block: %+v", res.ItemBlocks[0])
	}
	if res.ItemBlocks[1].Title != "Core Build" || len(res.ItemBlocks[1].Items) != 3 || res.ItemBlocks[1].Items[0].ID != 6657 || res.ItemBlocks[1].Items[2].ID != 3003 {
		t.Fatalf("unexpected core block (expected 3040 normalized to 3003): %+v", res.ItemBlocks[1])
	}
}

func TestParseRealScratchFixtureIfPresent(t *testing.T) {
	path := `C:\Users\esteb\.gemini\antigravity\brain\533316fd-af74-4629-bfb5-80573a1e8fa4\scratch\sc_ryze.html`
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skip("scratch fixture not present")
	}

	res, err := ParseGuideHTML(string(raw), "https://www.skill-capped.com/lol/guides/builds/ryze/mid", sampleTrees())
	if err != nil {
		t.Fatalf("ParseGuideHTML on real HTML failed: %v", err)
	}
	if res.ChampionKey != "Ryze" || res.PrimaryStyleID != 8200 || res.SubStyleID != 8300 {
		t.Fatalf("unexpected parsed real guide header: %+v", res)
	}
	if len(res.Builds) < 2 {
		t.Fatalf("expected >=2 builds in real Ryze fixture, got %+v", res.Builds)
	}
	if len(res.ItemBlocks) < 4 {
		t.Fatalf("expected >=4 item blocks in real Ryze fixture, got %d", len(res.ItemBlocks))
	}
	for i, id := range res.SelectedPerkIDs {
		if id <= 0 {
			t.Fatalf("expected all 9 perks populated in real fixture, got %v at idx %d", res.SelectedPerkIDs, i)
		}
	}
}
