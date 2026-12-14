package skillcapped

import (
	"encoding/json"
	"fmt"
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
	nextFPushRe = regexp.MustCompile(`self\.__next_f\.push\(\[1,"((?:[^"\\]|\\.)*)"\]\)`)
	titlePatchRe = regexp.MustCompile(`Patch\s+([0-9]+\.[0-9]+)`)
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

	var bd rawBuildData
	if err := json.Unmarshal([]byte(buildDataRaw), &bd); err != nil {
		return nil, fmt.Errorf("error interpretando buildData de Skill-Capped: %w", err)
	}

	res := &GuideResult{
		URL:             finalURL,
		AvailableRoles:  []string{},
		Builds:          []BuildVariant{},
		SelectedPerkIDs: make([]int, 9),
		ItemBlocks:      []ItemBlock{},
	}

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
	if bd.ItemsSimpleV1 != nil {
		res.ItemBlocks = buildBlocksFromSimple(bd.ItemsSimpleV1)
	}
	if len(res.ItemBlocks) == 0 && bd.ItemsAdvancedV1 != nil {
		res.ItemBlocks = buildBlocksFromAdvanced(bd.ItemsAdvancedV1)
	}

	if res.Role == "" && len(res.AvailableRoles) > 0 {
		res.Role = res.AvailableRoles[0]
	}

	return res, nil
}

type rawBuildData struct {
	RunesV3         *rawRunesV3         `json:"runesv3"`
	ItemsSimpleV1   *rawItemsSimpleV1   `json:"itemsSimpleV1"`
	ItemsAdvancedV1 *rawItemsAdvancedV1 `json:"itemsAdvancedV1"`
}

type rawRunesV3 struct {
	Primary struct {
		Tree          string `json:"tree"`
		ActiveRuneIDs []int  `json:"activeRuneIds"`
	} `json:"primary"`
	Secondary struct {
		Tree          string `json:"tree"`
		ActiveRuneIDs []int  `json:"activeRuneIds"`
	} `json:"secondary"`
	Stats          []json.RawMessage `json:"stats"`
	SummonerSpells []string          `json:"summonerSpells"`
}

type rawSimpleItem struct {
	ItemID   json.RawMessage `json:"itemId"`
	Quantity int             `json:"quantity"`
	ItemText string          `json:"itemText"`
}

type rawItemsSimpleV1 struct {
	StartingItems struct {
		Items []rawSimpleItem `json:"items"`
	} `json:"startingItems"`
	ItemGroups []struct {
		Title string          `json:"title"`
		Items []rawSimpleItem `json:"items"`
	} `json:"itemGroups"`
}

type rawItemsAdvancedV1 struct {
	Layouts []struct {
		Title       string `json:"title"`
		ElementsTag string `json:"elementsTag"`
		Elements    []struct {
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
		for _, id := range r.Primary.ActiveRuneIDs {
			if info, ok := runeToTreeAndSlot[id]; ok {
				primaryID = info[0]
				break
			}
		}
	}
	if subID == 0 {
		for _, id := range r.Secondary.ActiveRuneIDs {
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
	for _, id := range r.Primary.ActiveRuneIDs {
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
	for _, id := range r.Secondary.ActiveRuneIDs {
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
		res.Spell1Key = strings.TrimSpace(r.SummonerSpells[0])
	}
	if len(r.SummonerSpells) > 1 {
		res.Spell2Key = strings.TrimSpace(r.SummonerSpells[1])
	}
}

func buildBlocksFromSimple(simple *rawItemsSimpleV1) []ItemBlock {
	var blocks []ItemBlock

	if len(simple.StartingItems.Items) > 0 {
		entries := make([]ItemEntry, 0, len(simple.StartingItems.Items))
		for _, it := range simple.StartingItems.Items {
			id := normalizeStoreItemID(parseFlexibleInt(it.ItemID))
			if id <= 0 {
				continue
			}
			qty := it.Quantity
			if qty <= 0 {
				qty = 1
			}
			entries = append(entries, ItemEntry{ID: id, Count: qty})
		}
		if len(entries) > 0 {
			blocks = append(blocks, ItemBlock{
				Title: "Starting Items",
				Items: entries,
			})
		}
	}

	for _, g := range simple.ItemGroups {
		entries := make([]ItemEntry, 0, len(g.Items))
		for _, it := range g.Items {
			id := normalizeStoreItemID(parseFlexibleInt(it.ItemID))
			if id <= 0 {
				continue
			}
			qty := it.Quantity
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
