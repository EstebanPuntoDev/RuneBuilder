package skillcapped

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"RuneBuilder/internal/gamedata"
)

const baseGuidesURL = "https://www.skill-capped.com/lol/guides/builds"

var (
	nextFPushRe    = regexp.MustCompile(`self\.__next_f\.push\(\[1,"((?:[^"\\]|\\.)*)"\]\)`)
	titlePatchRe   = regexp.MustCompile(`Patch\s+([0-9]+\.[0-9]+)`)
	flightTextRe   = regexp.MustCompile(`([0-9a-f]+):T([0-9a-f]+),`)
	scComboRe      = regexp.MustCompile(`<ScComboInline[^>]*steps=\{(\[[^\]]*\])\}[^>]*/?>`)
	scAbilityRe    = regexp.MustCompile(`<ScAbilityInline[^/>]*spellKey="([^"]+)"[^>]*/?>`)
	scItemInlineRe = regexp.MustCompile(`<ScItemInline[^>]*itemName="([^"]+)"[^>]*/?>`)
	scRuneInlineRe = regexp.MustCompile(`<ScRuneInline[^>]*runeIdentifier="([^"]+)"[^>]*/?>`)
	scChampRe      = regexp.MustCompile(`<ScChampionInline[^>]*championId="([^"]+)"[^>]*/?>`)
	scSpanHighRe   = regexp.MustCompile(`(?is)<span[^>]*class(?:Name)?="[^"]*tip-highlight[^"]*"[^>]*>(.*?)</span>`)
	scSpanColorRe  = regexp.MustCompile(`(?is)<span[^>]*style=\{\{[^}]*color:[^}]*\}\}[^>]*>(.*?)</span>`)
	brTagRe        = regexp.MustCompile(`(?i)<br\s*/?>`)
	closeBlockRe   = regexp.MustCompile(`(?i)</(?:p|div)>`)
	liOpenRe       = regexp.MustCompile(`(?i)<li[^>]*>`)
	anyTagRe       = regexp.MustCompile(`<[^>]+>`)
	multiNewlineRe = regexp.MustCompile(`\n{3,}`)
)

var treeNameToID = map[string]int{
	"precision":   8000,
	"domination":  8100,
	"sorcery":     8200,
	"inspiration": 8300,
	"resolve":     8400,
}

var roleAPIToSlug = map[string]string{
	"TOP":     "top",
	"JUNGLE":  "jungle",
	"MIDDLE":  "mid",
	"MID":     "mid",
	"BOTTOM":  "adc",
	"ADC":     "adc",
	"UTILITY": "support",
	"SUPPORT": "support",
}

var validRoleSlugs = map[string]bool{
	"top":     true,
	"jungle":  true,
	"mid":     true,
	"adc":     true,
	"support": true,
}

// transformedItemToPurchasable maps transformed non-store Riot item IDs
// (Tear/quest evolutions) to their purchasable shop counterparts so they
// appear both in RuneBuilder and inside the League of Legends in-game shop.
var transformedItemToPurchasable = map[int]int{
	3040: 3003, // Seraph's Embrace -> Archangel's Staff
	3042: 3004, // Muramana -> Manamune
	3121: 3119, // Fimbulwinter -> Winter's Approach
	2530: 2526, // Diadem of Songs -> Whispering Circlet
	3866: 3865, // Runic Compass -> World Atlas
	3867: 3865, // Bounty of Worlds -> World Atlas
}

func normalizeStoreItemID(id int) int {
	if mapped, ok := transformedItemToPurchasable[id]; ok {
		return mapped
	}
	return id
}

type Service struct {
	httpClient *http.Client
}

func NewService() *Service {
	return &Service{
		httpClient: &http.Client{
			Timeout: 18 * time.Second,
		},
	}
}

func normalizeRoleSlug(role string) string {
	r := strings.TrimSpace(role)
	if r == "" {
		return ""
	}
	if mapped, ok := roleAPIToSlug[strings.ToUpper(r)]; ok {
		return mapped
	}
	low := strings.ToLower(r)
	if validRoleSlugs[low] {
		return low
	}
	return ""
}

func (s *Service) FetchGuide(championKey, role, buildID string, trees []gamedata.RuneTree) (*GuideResult, error) {
	slug := strings.ToLower(strings.TrimSpace(championKey))
	if slug == "" {
		return nil, fmt.Errorf("campeón inválido")
	}

	roleSlug := normalizeRoleSlug(role)
	buildClean := strings.Trim(strings.TrimSpace(buildID), "/")

	targetURL := baseGuidesURL + "/" + url.PathEscape(slug)
	if roleSlug != "" {
		targetURL += "/" + url.PathEscape(roleSlug)
		if buildClean != "" {
			targetURL += "/" + url.PathEscape(buildClean)
		}
	}

	return s.fetchAndParse(targetURL, trees)
}

func (s *Service) FetchGuideByURL(rawURL string, trees []gamedata.RuneTree) (*GuideResult, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil, fmt.Errorf("introduce una URL de Skill-Capped")
	}
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		trimmed = "https://" + trimmed
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("URL inválida: %w", err)
	}

	host := strings.ToLower(parsed.Hostname())
	if host != "skill-capped.com" && host != "www.skill-capped.com" {
		return nil, fmt.Errorf("la URL debe pertenecer a skill-capped.com")
	}
	if !strings.HasPrefix(parsed.Path, "/lol/guides/builds/") {
		return nil, fmt.Errorf("la URL debe ser una guía de build (ej. skill-capped.com/lol/guides/builds/ryze/mid)")
	}

	cleanURL := "https://www.skill-capped.com" + parsed.Path
	return s.fetchAndParse(cleanURL, trees)
}

func (s *Service) fetchAndParse(targetURL string, trees []gamedata.RuneTree) (*GuideResult, error) {
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar con Skill-Capped: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("no se encontró guía en Skill-Capped para ese campeón/rol")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Skill-Capped devolvió HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta de Skill-Capped: %w", err)
	}

	finalURL := targetURL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	return ParseGuideHTML(string(body), finalURL, trees)
}

// ParseGuideHTML parses a public Skill-Capped Next.js App Router build guide HTML page.
func ParseGuideHTML(htmlStr string, finalURL string, trees []gamedata.RuneTree) (*GuideResult, error) {
	payload := extractNextFPayload(htmlStr)
	if payload == "" {
		return nil, fmt.Errorf("no se encontraron datos de build en la página de Skill-Capped")
	}

	buildDataRaw, ok := extractJSONValueAfterKey(payload, `"buildData":`, 0)
	if !ok {
		return nil, fmt.Errorf("esta página de Skill-Capped no contiene una guía de build disponible")
	}

	var bdRaw struct {
		RunesV3         json.RawMessage `json:"runesv3"`
		Skills          json.RawMessage `json:"skills"`
		ItemsSimpleV1   json.RawMessage `json:"itemsSimpleV1"`
		ItemsAdvancedV1 json.RawMessage `json:"itemsAdvancedV1"`
	}
	if err := json.Unmarshal([]byte(buildDataRaw), &bdRaw); err != nil {
		return nil, fmt.Errorf("error interpretando buildData de Skill-Capped: %w", err)
	}

	var bd rawBuildData
	if len(bdRaw.RunesV3) > 0 {
		var r rawRunesV3
		if json.Unmarshal(bdRaw.RunesV3, &r) == nil {
			bd.RunesV3 = &r
		}
	}
	if len(bdRaw.Skills) > 0 {
		_ = json.Unmarshal(bdRaw.Skills, &bd.Skills)
	}
	if len(bdRaw.ItemsSimpleV1) > 0 {
		var s rawItemsSimpleV1
		if json.Unmarshal(bdRaw.ItemsSimpleV1, &s) == nil {
			bd.ItemsSimpleV1 = &s
		}
	}
	if len(bdRaw.ItemsAdvancedV1) > 0 {
		var a rawItemsAdvancedV1
		if json.Unmarshal(bdRaw.ItemsAdvancedV1, &a) == nil {
			bd.ItemsAdvancedV1 = &a
		}
	}

	res := &GuideResult{
		URL:             finalURL,
		AvailableRoles:  []string{},
		Builds:          []BuildVariant{},
		SelectedPerkIDs: make([]int, 9),
		ItemBlocks:      []ItemBlock{},
		RuneNotes:       []RuneNote{},
		ItemNotes:       []ItemNote{},
		AdvancedNotes:   []ItemNote{},
	}

	flightRefs := parseFlightTextRefs(payload)

	// Extract champion slug & role from finalURL path: /lol/guides/builds/{slug}/{role}/{buildId?}
	if u, err := url.Parse(finalURL); err == nil {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		for i := 0; i < len(parts); i++ {
			if parts[i] == "builds" && i+1 < len(parts) {
				res.ChampionSlug = strings.ToLower(parts[i+1])
				if i+2 < len(parts) {
					res.Role = normalizeRoleSlug(parts[i+2])
				}
				if i+3 < len(parts) {
					res.ActiveBuildID = parts[i+3]
				}
				break
			}
		}
	}

	// Resolve canonical ChampionKey via championSlugToId
	if slugsRaw, ok := extractJSONValueAfterKey(payload, `"championSlugToId":`, 0); ok {
		var slugs map[string]string
		if json.Unmarshal([]byte(slugsRaw), &slugs) == nil && res.ChampionSlug != "" {
			if key, found := slugs[res.ChampionSlug]; found {
				res.ChampionKey = key
			}
		}
	}

	// Extract available guide roles for this champion
	if rolesRaw, ok := extractJSONValueAfterKey(payload, `"guideRolesByChampionId":`, 0); ok {
		var rolesMap map[string][]string
		if json.Unmarshal([]byte(rolesRaw), &rolesMap) == nil {
			key := res.ChampionKey
			if key == "" {
				// Case-insensitive match fallback
				for k := range rolesMap {
					if strings.EqualFold(k, res.ChampionSlug) {
						key = k
						res.ChampionKey = k
						break
					}
				}
			}
			if list, found := rolesMap[key]; found {
				seen := map[string]bool{}
				for _, r := range list {
					if slug := normalizeRoleSlug(r); slug != "" && !seen[slug] {
						seen[slug] = true
						res.AvailableRoles = append(res.AvailableRoles, slug)
					}
				}
			}
		}
	}

	// Extract build variants selector + activeBuildId + buildHrefs
	if buildsIdx := strings.Index(payload, `"builds":[{"id":`); buildsIdx >= 0 {
		if arrRaw, ok := extractJSONValueAfterKey(payload, `"builds":`, buildsIdx); ok {
			var rawBuilds []struct {
				ID    string `json:"id"`
				Label string `json:"label"`
			}
			if json.Unmarshal([]byte(arrRaw), &rawBuilds) == nil {
				var hrefs map[string]string
				if hrefsRaw, ok := extractJSONValueAfterKey(payload, `"buildHrefs":`, buildsIdx); ok {
					_ = json.Unmarshal([]byte(hrefsRaw), &hrefs)
				}
				if activeRaw, ok := extractJSONValueAfterKey(payload, `"activeBuildId":`, buildsIdx); ok {
					var activeID string
					if json.Unmarshal([]byte(activeRaw), &activeID) == nil && activeID != "" {
						res.ActiveBuildID = activeID
					}
				}
				for _, b := range rawBuilds {
					href := hrefs[b.ID]
					if href != "" && !strings.HasPrefix(href, "/lol/guides") && strings.HasPrefix(href, "/builds/") {
						href = "/lol/guides" + href
					}
					res.Builds = append(res.Builds, BuildVariant{
						ID:    b.ID,
						Label: b.Label,
						Href:  href,
					})
					if b.ID == res.ActiveBuildID {
						res.ActiveBuildName = b.Label
					}
				}
			}
		}
	}
	if res.ActiveBuildName == "" {
		if len(res.Builds) > 0 {
			res.ActiveBuildName = res.Builds[0].Label
			if res.ActiveBuildID == "" {
				res.ActiveBuildID = res.Builds[0].ID
			}
		} else {
			res.ActiveBuildName = "Recommended Build"
		}
	}

	// Extract displayTier and patch
	if tierRaw, ok := extractJSONValueAfterKey(payload, `"displayTier":`, 0); ok {
		var tier string
		if json.Unmarshal([]byte(tierRaw), &tier) == nil {
			res.Tier = tier
		}
	}
	if pwRaw, ok := extractJSONValueAfterKey(payload, `"patchWarning":`, 0); ok {
		var pw struct {
			Patch string `json:"patch"`
		}
		if json.Unmarshal([]byte(pwRaw), &pw) == nil && pw.Patch != "" {
			res.Patch = strings.TrimSpace(strings.TrimPrefix(pw.Patch, "Patch"))
		}
	}
	if res.Patch == "" {
		if m := titlePatchRe.FindStringSubmatch(htmlStr); len(m) > 1 {
			res.Patch = m[1]
		}
	}

	// Parse Runes & Summoner Spells
	if bd.RunesV3 != nil {
		applyRunes(res, bd.RunesV3, trees)
	}

	// Parse Item Blocks (prefer itemsSimpleV1, fallback to itemsAdvancedV1)
	var groupBlocks []ItemBlock
	if bd.ItemsSimpleV1 != nil {
		groupBlocks = buildGroupBlocksFromSimple(bd.ItemsSimpleV1)
	}
	if len(groupBlocks) == 0 && bd.ItemsAdvancedV1 != nil {
		groupBlocks = buildBlocksFromAdvanced(bd.ItemsAdvancedV1)
	}

	// Resolve Starter Items:
	// 1. Explicit itemsSimpleV1.startingItems.items
	// 2. Fallback to aggData.startingItemsTop[0] (used by Skill-Capped when startingItems is left empty, e.g. Ahri)
	// 3. Fallback by role so a Starting Items block is always created
	var agg rawAggData
	if aggRaw, ok := extractJSONValueAfterKey(payload, `"aggData":`, 0); ok {
		_ = json.Unmarshal([]byte(aggRaw), &agg)
	}

	// Fallback to aggData.summonerSpells when runesv3.summonerSpells is omitted (e.g. Qiyana Mid)
	if res.Spell1Key == "" && len(agg.SummonerSpells) > 0 {
		res.Spell1Key = normalizeSpellKey(agg.SummonerSpells[0])
	}
	if res.Spell2Key == "" && len(agg.SummonerSpells) > 1 {
		res.Spell2Key = normalizeSpellKey(agg.SummonerSpells[1])
	}

	if res.Role == "" && len(res.AvailableRoles) > 0 {
		res.Role = res.AvailableRoles[0]
	}

	starterItems := resolveStarterItems(bd.ItemsSimpleV1, &agg, res.Role)
	if len(starterItems) > 0 {
		res.ItemBlocks = append([]ItemBlock{{
			Title: "Starting Items",
			Items: starterItems,
		}}, groupBlocks...)
	} else {
		res.ItemBlocks = groupBlocks
	}

	// Extract structured Skill-Capped notes (runes, skills, items, advanced analysis)
	res.RuneNotes = extractRuneNotes(bd.RunesV3, flightRefs)
	res.SkillGuide = extractSkillGuide(bd.Skills, flightRefs)
	res.ItemNotes = extractItemNotes(bd.ItemsSimpleV1, starterItems, flightRefs)
	res.AdvancedNotes = extractAdvancedNotes(bd.ItemsAdvancedV1, flightRefs)

	return res, nil
}

type flexInt int

func (f *flexInt) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	s = strings.Trim(s, `"`)
	if v, err := strconv.Atoi(s); err == nil {
		*f = flexInt(v)
		return nil
	}
	*f = 0
	return nil
}

func normalizeSpellKey(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "Summoner") {
		return s
	}
	switch strings.ToLower(s) {
	case "flash":
		return "SummonerFlash"
	case "ignite":
		return "SummonerDot"
	case "teleport", "tp":
		return "SummonerTeleport"
	case "ghost":
		return "SummonerHaste"
	case "exhaust":
		return "SummonerExhaust"
	case "barrier":
		return "SummonerBarrier"
	case "heal":
		return "SummonerHeal"
	case "cleanse":
		return "SummonerBoost"
	case "smite":
		return "SummonerSmite"
	case "mark", "snowball":
		return "SummonerSnowball"
	case "clarity":
		return "SummonerMana"
	default:
		return s
	}
}

type rawBuildData struct {
	RunesV3         *rawRunesV3         `json:"runesv3"`
	Skills          []rawSkillSet       `json:"skills"`
	ItemsSimpleV1   *rawItemsSimpleV1   `json:"itemsSimpleV1"`
	ItemsAdvancedV1 *rawItemsAdvancedV1 `json:"itemsAdvancedV1"`
}

type rawSkillSet struct {
	Name     string   `json:"name"`
	Priority []string `json:"priority"`
	Order    []string `json:"order"`
	Insights []struct {
		Level  flexInt `json:"level"`
		Spell  string  `json:"spell"`
		Title  string  `json:"title"`
		Reason string  `json:"reason"`
	} `json:"insights"`
}

type rawRunesV3 struct {
	Primary struct {
		Tree          string    `json:"tree"`
		ActiveRuneIDs []flexInt `json:"activeRuneIds"`
	} `json:"primary"`
	Secondary struct {
		Tree          string    `json:"tree"`
		ActiveRuneIDs []flexInt `json:"activeRuneIds"`
	} `json:"secondary"`
	RuneInsights *struct {
		InsightsOrder []struct {
			ID string `json:"id"`
		} `json:"insightsOrder"`
		Insights map[string]struct {
			Tree         string  `json:"tree"`
			RuneID       flexInt `json:"runeId"`
			RuneID2      flexInt `json:"runeId2"`
			InsightTitle string  `json:"insightTitle"`
			Insight      string  `json:"insight"`
		} `json:"insights"`
	} `json:"runeInsights"`
	Stats          []json.RawMessage `json:"stats"`
	SummonerSpells []string          `json:"summonerSpells"`
}

type rawSimpleItem struct {
	ItemID   json.RawMessage `json:"itemId"`
	Quantity flexInt         `json:"quantity"`
	ItemText string          `json:"itemText"`
}

type rawItemsSimpleV1 struct {
	StartingItems struct {
		Items            []rawSimpleItem `json:"items"`
		SectionExplainer string          `json:"sectionExplainer"`
	} `json:"startingItems"`
	ItemGroups []struct {
		Title         string          `json:"title"`
		InsightHeader string          `json:"insightHeader"`
		Insight       string          `json:"insight"`
		Items         []rawSimpleItem `json:"items"`
	} `json:"itemGroups"`
}

type rawAggData struct {
	SummonerSpells   []string `json:"summonerSpells"`
	StartingItemsTop []struct {
		ItemIDs []json.RawMessage `json:"itemIds"`
	} `json:"startingItemsTop"`
}

type rawItemsAdvancedV1 struct {
	SectionTitle string `json:"sectionTitle"`
	Layouts      []struct {
		Title       string `json:"title"`
		ElementsTag string `json:"elementsTag"`
		Content     *struct {
			ContentTitle string `json:"contentTitle"`
			Content      string `json:"content"`
		} `json:"content"`
		Elements []struct {
			Type   string          `json:"type"`
			ItemID json.RawMessage `json:"itemId"`
		} `json:"elements"`
	} `json:"layouts"`
}

func parseFlexibleInt(raw json.RawMessage) int {
	s := strings.TrimSpace(string(raw))
	s = strings.Trim(s, `"`)
	if s == "" {
		return 0
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}

func applyRunes(res *GuideResult, r *rawRunesV3, trees []gamedata.RuneTree) {
	primaryID := treeNameToID[strings.ToLower(strings.TrimSpace(r.Primary.Tree))]
	subID := treeNameToID[strings.ToLower(strings.TrimSpace(r.Secondary.Tree))]

	treeByID := make(map[int]gamedata.RuneTree, len(trees))
	runeToTreeAndSlot := make(map[int][2]int)
	for _, tr := range trees {
		treeByID[tr.ID] = tr
		for slotIdx, slot := range tr.Slots {
			for _, ru := range slot.Runes {
				runeToTreeAndSlot[ru.ID] = [2]int{tr.ID, slotIdx}
			}
		}
	}

	if primaryID == 0 {
		for _, rawID := range r.Primary.ActiveRuneIDs {
			id := int(rawID)
			if info, ok := runeToTreeAndSlot[id]; ok {
				primaryID = info[0]
				break
			}
		}
	}
	if subID == 0 {
		for _, rawID := range r.Secondary.ActiveRuneIDs {
			id := int(rawID)
			if info, ok := runeToTreeAndSlot[id]; ok {
				subID = info[0]
				break
			}
		}
	}

	res.PrimaryStyleID = primaryID
	res.SubStyleID = subID

	// Place primary runes into slots [0..3] according to Data Dragon slot index.
	// Any ID not yet present in the local Data Dragon cache fills the first open primary slot.
	primarySlots := [4]int{}
	var unmatchedPrimary []int
	for _, rawID := range r.Primary.ActiveRuneIDs {
		id := int(rawID)
		if id <= 0 {
			continue
		}
		if info, ok := runeToTreeAndSlot[id]; ok && info[0] == primaryID && info[1] >= 0 && info[1] < 4 && primarySlots[info[1]] == 0 {
			primarySlots[info[1]] = id
		} else {
			unmatchedPrimary = append(unmatchedPrimary, id)
		}
	}
	for _, id := range unmatchedPrimary {
		for i := 0; i < 4; i++ {
			if primarySlots[i] == 0 {
				primarySlots[i] = id
				break
			}
		}
	}
	for i := 0; i < 4; i++ {
		res.SelectedPerkIDs[i] = primarySlots[i]
	}

	// Place secondary runes into slots [4..5], ordered by row (1..3).
	type secEntry struct {
		id  int
		row int
	}
	secList := make([]secEntry, 0, len(r.Secondary.ActiveRuneIDs))
	for _, rawID := range r.Secondary.ActiveRuneIDs {
		id := int(rawID)
		if id <= 0 {
			continue
		}
		row := 99
		if info, ok := runeToTreeAndSlot[id]; ok && info[0] == subID {
			row = info[1]
		}
		secList = append(secList, secEntry{id: id, row: row})
	}
	sort.SliceStable(secList, func(i, j int) bool {
		return secList[i].row < secList[j].row
	})
	for i := 0; i < len(secList) && i < 2; i++ {
		res.SelectedPerkIDs[4+i] = secList[i].id
	}

	// Stat shards into slots [6..8]
	for i := 0; i < len(r.Stats) && i < 3; i++ {
		if shardID := parseFlexibleInt(r.Stats[i]); shardID > 0 {
			res.SelectedPerkIDs[6+i] = shardID
		}
	}

	// Summoner spells
	if len(r.SummonerSpells) > 0 {
		res.Spell1Key = normalizeSpellKey(r.SummonerSpells[0])
	}
	if len(r.SummonerSpells) > 1 {
		res.Spell2Key = normalizeSpellKey(r.SummonerSpells[1])
	}
}

func resolveStarterItems(simple *rawItemsSimpleV1, agg *rawAggData, role string) []ItemEntry {
	// 1. Explicit startingItems from itemsSimpleV1
	if simple != nil && len(simple.StartingItems.Items) > 0 {
		entries := make([]ItemEntry, 0, len(simple.StartingItems.Items))
		indexByID := make(map[int]int)
		for _, it := range simple.StartingItems.Items {
			id := normalizeStoreItemID(parseFlexibleInt(it.ItemID))
			if id <= 0 {
				continue
			}
			qty := int(it.Quantity)
			if qty <= 0 {
				qty = 1
			}
			if idx, exists := indexByID[id]; exists {
				entries[idx].Count += qty
			} else {
				indexByID[id] = len(entries)
				entries = append(entries, ItemEntry{ID: id, Count: qty})
			}
		}
		if len(entries) > 0 {
			return entries
		}
	}

	// 2. Fallback to Skill-Capped's top aggregated starting items (e.g. Doran's Ring + 2x Health Potion)
	if agg != nil {
		for _, candidate := range agg.StartingItemsTop {
			if len(candidate.ItemIDs) == 0 {
				continue
			}
			entries := make([]ItemEntry, 0, len(candidate.ItemIDs))
			indexByID := make(map[int]int)
			for _, rawID := range candidate.ItemIDs {
				id := normalizeStoreItemID(parseFlexibleInt(rawID))
				if id <= 0 {
					continue
				}
				if idx, exists := indexByID[id]; exists {
					entries[idx].Count++
				} else {
					indexByID[id] = len(entries)
					entries = append(entries, ItemEntry{ID: id, Count: 1})
				}
			}
			if len(entries) > 0 {
				return entries
			}
		}
	}

	// 3. Final fallback by role so a Starting Items block is always present
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "support":
		return []ItemEntry{{ID: 3865, Count: 1}, {ID: 2003, Count: 2}}
	case "jungle":
		return []ItemEntry{{ID: 1101, Count: 1}, {ID: 2003, Count: 1}}
	case "mid":
		return []ItemEntry{{ID: 1056, Count: 1}, {ID: 2003, Count: 2}}
	default:
		return []ItemEntry{{ID: 1055, Count: 1}, {ID: 2003, Count: 1}}
	}
}

func buildGroupBlocksFromSimple(simple *rawItemsSimpleV1) []ItemBlock {
	var blocks []ItemBlock

	for _, g := range simple.ItemGroups {
		entries := make([]ItemEntry, 0, len(g.Items))
		for _, it := range g.Items {
			id := normalizeStoreItemID(parseFlexibleInt(it.ItemID))
			if id <= 0 {
				continue
			}
			qty := int(it.Quantity)
			if qty <= 0 {
				qty = 1
			}
			entries = append(entries, ItemEntry{ID: id, Count: qty})
		}
		if len(entries) > 0 {
			title := strings.TrimSpace(g.Title)
			if title == "" {
				title = "Items"
			}
			blocks = append(blocks, ItemBlock{
				Title: title,
				Items: entries,
			})
		}
	}

	return blocks
}

func buildBlocksFromAdvanced(adv *rawItemsAdvancedV1) []ItemBlock {
	var blocks []ItemBlock
	for _, layout := range adv.Layouts {
		seen := map[int]bool{}
		var entries []ItemEntry
		for _, el := range layout.Elements {
			if el.Type != "item" {
				continue
			}
			id := normalizeStoreItemID(parseFlexibleInt(el.ItemID))
			if id <= 0 || seen[id] {
				continue
			}
			seen[id] = true
			entries = append(entries, ItemEntry{ID: id, Count: 1})
		}
		if len(entries) > 0 {
			title := strings.TrimSpace(layout.ElementsTag)
			if title == "" {
				title = strings.TrimSpace(layout.Title)
			}
			if title == "" {
				title = "Build"
			}
			blocks = append(blocks, ItemBlock{
				Title: title,
				Items: entries,
			})
		}
	}
	return blocks
}

func parseFlightTextRefs(payload string) map[string]string {
	refs := make(map[string]string)
	pos := 0
	for pos < len(payload) {
		loc := flightTextRe.FindStringSubmatchIndex(payload[pos:])
		if loc == nil {
			break
		}
		matchStart := pos + loc[0]
		matchEnd := pos + loc[1]

		// Ensure the header starts at the beginning of the stream, after a newline,
		// or right after the end of a previous T-chunk (pos == matchStart).
		if matchStart > pos && payload[matchStart-1] != '\n' {
			pos = matchEnd
			continue
		}

		idHex := payload[pos+loc[2] : pos+loc[3]]
		lenHex := payload[pos+loc[4] : pos+loc[5]]
		byteLen, err := strconv.ParseInt(lenHex, 16, 32)
		if err != nil || byteLen <= 0 || matchEnd+int(byteLen) > len(payload) {
			pos = matchEnd
			continue
		}

		refs["$"+idHex] = payload[matchEnd : matchEnd+int(byteLen)]
		pos = matchEnd + int(byteLen)
	}
	return refs
}

func cleanSkillCappedText(raw string, refs map[string]string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "$") {
		if resolved, ok := refs[s]; ok {
			s = resolved
		} else {
			return ""
		}
	}

	s = scComboRe.ReplaceAllStringFunc(s, func(match string) string {
		sub := scComboRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return ""
		}
		var steps []string
		if json.Unmarshal([]byte(sub[1]), &steps) == nil && len(steps) > 0 {
			for i := range steps {
				steps[i] = strings.ToUpper(strings.TrimSpace(steps[i]))
			}
			return "[[" + strings.Join(steps, " → ") + "]]"
		}
		return ""
	})
	s = scAbilityRe.ReplaceAllStringFunc(s, func(match string) string {
		sub := scAbilityRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return ""
		}
		return "[[" + strings.ToUpper(strings.TrimSpace(sub[1])) + "]]"
	})
	s = scItemInlineRe.ReplaceAllString(s, "{{item:$1}}")
	s = scRuneInlineRe.ReplaceAllString(s, "{{rune:$1}}")
	s = scChampRe.ReplaceAllString(s, "**$1**")
	s = scSpanHighRe.ReplaceAllString(s, "==$1==")
	s = scSpanColorRe.ReplaceAllString(s, "==$1==")

	s = brTagRe.ReplaceAllString(s, "\n")
	s = closeBlockRe.ReplaceAllString(s, "\n\n")
	s = liOpenRe.ReplaceAllString(s, "\n• ")
	s = anyTagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")

	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	s = strings.Join(lines, "\n")
	s = multiNewlineRe.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func extractRuneNotes(r *rawRunesV3, refs map[string]string) []RuneNote {
	if r == nil || r.RuneInsights == nil || len(r.RuneInsights.Insights) == 0 {
		return []RuneNote{}
	}
	var out []RuneNote
	seen := make(map[string]bool)
	appendInsight := func(id string) {
		if seen[id] {
			return
		}
		ins, ok := r.RuneInsights.Insights[id]
		if !ok {
			return
		}
		seen[id] = true
		text := cleanSkillCappedText(ins.Insight, refs)
		title := cleanSkillCappedText(ins.InsightTitle, refs)
		if text == "" && title == "" {
			return
		}
		out = append(out, RuneNote{
			Title:   title,
			Tree:    ins.Tree,
			RuneID:  int(ins.RuneID),
			RuneID2: int(ins.RuneID2),
			Text:    text,
		})
	}
	for _, ord := range r.RuneInsights.InsightsOrder {
		appendInsight(ord.ID)
	}
	for id := range r.RuneInsights.Insights {
		appendInsight(id)
	}
	return out
}

func extractSkillGuide(skills []rawSkillSet, refs map[string]string) *SkillGuide {
	if len(skills) == 0 {
		return nil
	}
	s := skills[0]
	sg := &SkillGuide{
		Name:     strings.TrimSpace(s.Name),
		Priority: make([]string, 0, len(s.Priority)),
		Order:    make([]string, 0, len(s.Order)),
		Insights: make([]SkillInsight, 0, len(s.Insights)),
	}
	for _, p := range s.Priority {
		if clean := strings.ToUpper(strings.TrimSpace(p)); clean != "" {
			sg.Priority = append(sg.Priority, clean)
		}
	}
	for _, o := range s.Order {
		if clean := strings.ToUpper(strings.TrimSpace(o)); clean != "" {
			sg.Order = append(sg.Order, clean)
		}
	}
	for _, ins := range s.Insights {
		text := cleanSkillCappedText(ins.Reason, refs)
		title := cleanSkillCappedText(ins.Title, refs)
		if text == "" && title == "" {
			continue
		}
		sg.Insights = append(sg.Insights, SkillInsight{
			Level: int(ins.Level),
			Spell: strings.ToUpper(strings.TrimSpace(ins.Spell)),
			Title: title,
			Text:  text,
		})
	}
	if len(sg.Priority) == 0 && len(sg.Order) == 0 && len(sg.Insights) == 0 {
		return nil
	}
	return sg
}

func extractItemNotes(simple *rawItemsSimpleV1, starterItems []ItemEntry, refs map[string]string) []ItemNote {
	if simple == nil {
		return []ItemNote{}
	}
	var out []ItemNote
	if startText := cleanSkillCappedText(simple.StartingItems.SectionExplainer, refs); startText != "" {
		ids := make([]int, 0, len(starterItems))
		for _, e := range starterItems {
			ids = append(ids, e.ID)
		}
		out = append(out, ItemNote{
			Section: "Starting Items",
			Title:   "Starting Items",
			ItemIDs: ids,
			Text:    startText,
		})
	}
	for _, g := range simple.ItemGroups {
		text := cleanSkillCappedText(g.Insight, refs)
		title := cleanSkillCappedText(g.InsightHeader, refs)
		if text == "" {
			continue
		}
		ids := make([]int, 0, len(g.Items))
		for _, it := range g.Items {
			if id := normalizeStoreItemID(parseFlexibleInt(it.ItemID)); id > 0 {
				ids = append(ids, id)
			}
		}
		section := strings.TrimSpace(g.Title)
		if title == "" {
			title = section
		}
		out = append(out, ItemNote{
			Section: section,
			Title:   title,
			ItemIDs: ids,
			Text:    text,
		})
	}
	return out
}

func extractAdvancedNotes(adv *rawItemsAdvancedV1, refs map[string]string) []ItemNote {
	if adv == nil || len(adv.Layouts) == 0 {
		return []ItemNote{}
	}
	var out []ItemNote
	for _, layout := range adv.Layouts {
		if layout.Content == nil {
			continue
		}
		text := cleanSkillCappedText(layout.Content.Content, refs)
		if text == "" {
			continue
		}
		title := cleanSkillCappedText(layout.Content.ContentTitle, refs)
		section := strings.TrimSpace(layout.Title)
		if section == "" {
			section = strings.TrimSpace(layout.ElementsTag)
		}
		if title == "" {
			title = section
		}
		seen := map[int]bool{}
		var ids []int
		for _, el := range layout.Elements {
			if el.Type != "item" {
				continue
			}
			if id := normalizeStoreItemID(parseFlexibleInt(el.ItemID)); id > 0 && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		out = append(out, ItemNote{
			Section: section,
			Title:   title,
			ItemIDs: ids,
			Text:    text,
		})
	}
	return out
}

func extractNextFPayload(htmlStr string) string {
	matches := nextFPushRe.FindAllStringSubmatch(htmlStr, -1)
	if len(matches) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		var unescaped string
		if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &unescaped); err == nil {
			sb.WriteString(unescaped)
		} else {
			sb.WriteString(m[1])
		}
	}
	return sb.String()
}

// extractJSONValueAfterKey finds key starting at fromIdx and returns the complete
// JSON value (object, array, or string) immediately following it.
func extractJSONValueAfterKey(s string, key string, fromIdx int) (string, bool) {
	if fromIdx < 0 || fromIdx >= len(s) {
		return "", false
	}
	rel := strings.Index(s[fromIdx:], key)
	if rel < 0 {
		return "", false
	}
	i := fromIdx + rel + len(key)
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	if i >= len(s) {
		return "", false
	}

	open := s[i]
	if open == '"' {
		esc := false
		for j := i + 1; j < len(s); j++ {
			ch := s[j]
			if esc {
				esc = false
				continue
			}
			if ch == '\\' {
				esc = true
				continue
			}
			if ch == '"' {
				return s[i : j+1], true
			}
		}
		return "", false
	}

	var closeCh byte
	switch open {
	case '{':
		closeCh = '}'
	case '[':
		closeCh = ']'
	default:
		return "", false
	}

	depth := 0
	inStr := false
	esc := false
	for j := i; j < len(s); j++ {
		ch := s[j]
		if inStr {
			if esc {
				esc = false
				continue
			}
			if ch == '\\' {
				esc = true
				continue
			}
			if ch == '"' {
				inStr = false
			}
			continue
		}
		if ch == '"' {
			inStr = true
			continue
		}
		if ch == open {
			depth++
		} else if ch == closeCh {
			depth--
			if depth == 0 {
				return s[i : j+1], true
			}
		}
	}
	return "", false
}
