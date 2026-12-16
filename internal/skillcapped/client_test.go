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
	if len(res.RuneNotes) < 4 {
		t.Fatalf("expected >=4 rune notes for Ryze, got %d", len(res.RuneNotes))
	}
	if res.SkillGuide == nil || len(res.SkillGuide.Priority) != 3 || len(res.SkillGuide.Insights) < 3 {
		t.Fatalf("expected skill guide with priority and insights for Ryze, got %+v", res.SkillGuide)
	}
	if len(res.ItemNotes) < 4 {
		t.Fatalf("expected >=4 item notes for Ryze, got %d", len(res.ItemNotes))
	}
	if len(res.AdvancedNotes) < 3 {
		t.Fatalf("expected >=3 advanced notes for Ryze, got %d", len(res.AdvancedNotes))
	}
	for _, n := range res.RuneNotes {
		if n.Text == "" || n.Text[0] == '$' {
			t.Fatalf("unresolved rune note %q: %q", n.Title, n.Text)
		}
	}
	for _, n := range res.AdvancedNotes {
		if n.Text == "" || n.Text[0] == '$' {
			t.Fatalf("unresolved advanced note %q: %q", n.Title, n.Text)
		}
	}
}

func TestStarterItemsFallbackToAggData(t *testing.T) {
	html := `<html><head><title>Ahri Mid Build Guide - Patch 26.23</title></head><body>
<script>self.__next_f.push([1,"{\"championSlugToId\":{\"ahri\":\"Ahri\"},\"aggData\":{\"startingItemsTop\":[{\"itemIds\":[\"1056\",\"2003\",\"2003\"]}]},\"buildData\":{\"runesv3\":{\"primary\":{\"tree\":\"Domination\",\"activeRuneIds\":[8112,8126,8138,8106]},\"secondary\":{\"tree\":\"Sorcery\",\"activeRuneIds\":[8226,8210]},\"stats\":[\"5008\",\"5008\",\"5011\"],\"summonerSpells\":[\"SummonerFlash\",\"SummonerDot\"]},\"itemsSimpleV1\":{\"startingItems\":{\"items\":[]},\"itemGroups\":[{\"title\":\"Core Build\",\"items\":[{\"itemId\":\"2503\"}]}]}}}"])</script>
</body></html>`

	res, err := ParseGuideHTML(html, "https://www.skill-capped.com/lol/guides/builds/ahri/mid", sampleTrees())
	if err != nil {
		t.Fatalf("ParseGuideHTML failed: %v", err)
	}
	if len(res.ItemBlocks) < 2 {
		t.Fatalf("expected Starting Items + Core Build, got %+v", res.ItemBlocks)
	}
	start := res.ItemBlocks[0]
	if start.Title != "Starting Items" {
		t.Fatalf("expected first block to be Starting Items, got %q", start.Title)
	}
	if len(start.Items) != 2 || start.Items[0].ID != 1056 || start.Items[0].Count != 1 || start.Items[1].ID != 2003 || start.Items[1].Count != 2 {
		t.Fatalf("expected Doran's Ring (1056 x1) + Health Potion (2003 x2), got %+v", start.Items)
	}
}

func TestParseRealAhriScratchFixtureIfPresent(t *testing.T) {
	path := `C:\Users\esteb\.gemini\antigravity\brain\533316fd-af74-4629-bfb5-80573a1e8fa4\scratch\sc_ahri.html`
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skip("ahri scratch fixture not present")
	}

	res, err := ParseGuideHTML(string(raw), "https://www.skill-capped.com/lol/guides/builds/ahri/mid", sampleTrees())
	if err != nil {
		t.Fatalf("ParseGuideHTML on Ahri HTML failed: %v", err)
	}
	if len(res.ItemBlocks) == 0 || res.ItemBlocks[0].Title != "Starting Items" {
		t.Fatalf("expected Starting Items block first for Ahri, got %+v", res.ItemBlocks)
	}
	if len(res.ItemBlocks[0].Items) < 2 || res.ItemBlocks[0].Items[0].ID != 1056 {
		t.Fatalf("expected Doran's Ring starter for Ahri from aggData fallback, got %+v", res.ItemBlocks[0].Items)
	}
}

func TestParseStringRuneIDAndAggSummonerSpells(t *testing.T) {
	html := `<html><head><title>Qiyana Mid Build Guide - Patch 26.23</title></head><body>
<script>self.__next_f.push([1,"{\"championSlugToId\":{\"qiyana\":\"Qiyana\"},\"aggData\":{\"summonerSpells\":[\"Flash\",\"Ignite\"],\"startingItemsTop\":[{\"itemIds\":[\"1036\",\"2031\"]}]},\"buildData\":{\"runesv3\":{\"primary\":{\"tree\":\"Domination\",\"activeRuneIds\":[\"8112\",8143,8106,8140]},\"secondary\":{\"tree\":\"Inspiration\",\"activeRuneIds\":[8313,8321]},\"runeInsights\":{\"insightsOrder\":[{\"id\":\"triple-tonic\"}],\"insights\":{\"triple-tonic\":{\"runeId\":\"8313\",\"runeId2\":\"triple-tonic\",\"tree\":\"Inspiration\",\"insightTitle\":\"Extra Spike\",\"insight\":\"Great burst at level 6.\"}}},\"stats\":[\"5008\",\"5008\",\"5011\"]},\"itemsSimpleV1\":{\"itemGroups\":[{\"title\":\"Core Build\",\"items\":[{\"itemId\":\"6699\",\"quantity\":\"1\"}]}]}}}"])</script>
</body></html>`

	res, err := ParseGuideHTML(html, "https://www.skill-capped.com/lol/guides/builds/qiyana/mid", sampleTrees())
	if err != nil {
		t.Fatalf("ParseGuideHTML failed on string runeId: %v", err)
	}
	if res.Spell1Key != "SummonerFlash" || res.Spell2Key != "SummonerDot" {
		t.Fatalf("expected aggData fallback spells Flash/Ignite, got %s / %s", res.Spell1Key, res.Spell2Key)
	}
	if len(res.RuneNotes) != 1 || res.RuneNotes[0].RuneID != 8313 || res.RuneNotes[0].RuneID2 != 0 {
		t.Fatalf("unexpected rune notes: %+v", res.RuneNotes)
	}
}
