package lcu

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"RuneBuilder/internal/storage"
)

const managedItemSetUIDPrefix = "runebuilder-"

type Client struct {
	info       LockfileInfo
	baseURL    string
	authHeader string
	httpClient *http.Client
}

func NewClient(info LockfileInfo) *Client {
	proto := info.Protocol
	if proto == "" {
		proto = "https"
	}
	auth := base64.StdEncoding.EncodeToString([]byte("riot:" + info.Password))
	return &Client{
		info:       info,
		baseURL:    fmt.Sprintf("%s://127.0.0.1:%d", proto, info.Port),
		authHeader: "Basic " + auth,
		httpClient: &http.Client{
			Timeout: 6 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true, // Riot local self-signed cert
				},
			},
		},
	}
}

func (c *Client) Info() LockfileInfo {
	return c.info
}

func (c *Client) AuthHeader() string {
	return c.authHeader
}

func (c *Client) doJSON(method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("LCU %s %s -> HTTP %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	if out != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) GetCurrentSummoner() (*SummonerInfo, error) {
	var raw struct {
		SummonerID  int64  `json:"summonerId"`
		AccountID   int64  `json:"accountId"`
		DisplayName string `json:"displayName"`
		GameName    string `json:"gameName"`
		TagLine     string `json:"tagLine"`
	}
	if err := c.doJSON(http.MethodGet, "/lol-summoner/v1/current-summoner", nil, &raw); err != nil {
		return nil, err
	}
	display := raw.DisplayName
	if raw.GameName != "" {
		if raw.TagLine != "" {
			display = raw.GameName + "#" + raw.TagLine
		} else {
			display = raw.GameName
		}
	}
	return &SummonerInfo{
		SummonerID:  raw.SummonerID,
		AccountID:   raw.AccountID,
		DisplayName: display,
		GameName:    raw.GameName,
		TagLine:     raw.TagLine,
	}, nil
}

func (c *Client) GetGameflowPhase() (string, error) {
	var phase string
	if err := c.doJSON(http.MethodGet, "/lol-gameflow/v1/gameflow-phase", nil, &phase); err != nil {
		return "", err
	}
	return phase, nil
}

func (c *Client) GetGameflowMapID() int {
	var session struct {
		Map struct {
			ID int `json:"id"`
		} `json:"map"`
		GameData struct {
			Queue struct {
				MapID int `json:"mapId"`
			} `json:"queue"`
		} `json:"gameData"`
	}
	if err := c.doJSON(http.MethodGet, "/lol-gameflow/v1/session", nil, &session); err != nil {
		return 11
	}
	if session.Map.ID > 0 {
		return session.Map.ID
	}
	if session.GameData.Queue.MapID > 0 {
		return session.GameData.Queue.MapID
	}
	return 11
}

type rawChampSelectSession struct {
	LocalPlayerCellID int `json:"localPlayerCellId"`
	MyTeam            []struct {
		CellID             int    `json:"cellId"`
		ChampionID         int    `json:"championId"`
		ChampionPickIntent int    `json:"championPickIntent"`
		Spell1ID           int    `json:"spell1Id"`
		Spell2ID           int    `json:"spell2Id"`
		AssignedPosition   string `json:"assignedPosition"`
	} `json:"myTeam"`
	Actions [][]struct {
		ActorCellID  int    `json:"actorCellId"`
		ChampionID   int    `json:"championId"`
		Completed    bool   `json:"completed"`
		IsInProgress bool   `json:"isInProgress"`
		Type         string `json:"type"`
	} `json:"actions"`
}

func ParseChampSelectSession(raw json.RawMessage, mapID int) ChampSelectState {
	var sess rawChampSelectSession
	if err := json.Unmarshal(raw, &sess); err != nil {
		return ChampSelectState{}
	}

	state := ChampSelectState{
		Active: true,
		MapID:  mapID,
	}
	if state.MapID == 0 {
		state.MapID = 11
	}

	var myTeamEntryFound bool
	for _, member := range sess.MyTeam {
		if member.CellID == sess.LocalPlayerCellID {
			myTeamEntryFound = true
			state.Spell1ID = member.Spell1ID
			state.Spell2ID = member.Spell2ID
			state.AssignedPosition = member.AssignedPosition
			if member.ChampionID > 0 {
				state.ChampionID = member.ChampionID
			} else if member.ChampionPickIntent > 0 {
				state.ChampionID = member.ChampionPickIntent
				state.IsHovering = true
			}
			break
		}
	}
	if !myTeamEntryFound {
		return state
	}

	hasPickAction := false
	pickCompleted := false
	for _, group := range sess.Actions {
		for _, act := range group {
			if act.ActorCellID == sess.LocalPlayerCellID && act.Type == "pick" {
				hasPickAction = true
				if act.Completed {
					pickCompleted = true
					if act.ChampionID > 0 {
						state.ChampionID = act.ChampionID
					}
				} else if act.IsInProgress && act.ChampionID > 0 {
					state.ChampionID = act.ChampionID
					state.IsHovering = true
				}
			}
		}
	}

	if state.ChampionID > 0 {
		if !hasPickAction || pickCompleted {
			state.IsLockedIn = true
			state.IsHovering = false
		}
	}
	return state
}

func (c *Client) GetChampSelectSession() (ChampSelectState, error) {
	var raw json.RawMessage
	if err := c.doJSON(http.MethodGet, "/lol-champ-select/v1/session", nil, &raw); err != nil {
		return ChampSelectState{}, err
	}
	return ParseChampSelectSession(raw, c.GetGameflowMapID()), nil
}

func (c *Client) GetRunePages() ([]LCURunePage, error) {
	var pages []LCURunePage
	if err := c.doJSON(http.MethodGet, "/lol-perks/v1/pages", nil, &pages); err != nil {
		return nil, err
	}
	return pages, nil
}

func (c *Client) GetCurrentRunePage() (*LCURunePage, error) {
	var page LCURunePage
	if err := c.doJSON(http.MethodGet, "/lol-perks/v1/currentpage", nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

func (c *Client) getOwnedRunePageCount() int {
	var inv struct {
		OwnedPageCount int `json:"ownedPageCount"`
	}
	if err := c.doJSON(http.MethodGet, "/lol-perks/v1/inventory", nil, &inv); err != nil {
		return 2
	}
	if inv.OwnedPageCount <= 0 {
		return 2
	}
	return inv.OwnedPageCount
}

var (
	scRunePrefixRe  = regexp.MustCompile(`(?i)^sc\b[^·•|:\-–—]*[·•|:\-–—]\s*`)
	buildSuffixRe   = regexp.MustCompile(`(?i)\s+build$`)
	multiSpaceRe    = regexp.MustCompile(`\s+`)
)

// FormatLCURunePageName builds the rune page title shown inside the LoL client
// using the format "<Champion> - <Label>" while fitting within Riot's 25-character limit.
func FormatLCURunePageName(championName, pageName, lang string) string {
	const maxRunes = 25
	champ := strings.TrimSpace(championName)
	label := strings.TrimSpace(pageName)

	// Strip Skill-Capped boilerplate like "SC Mid · " and trailing " Build"
	if cleaned := strings.TrimSpace(scRunePrefixRe.ReplaceAllString(label, "")); cleaned != "" {
		label = cleaned
	}
	if cleaned := strings.TrimSpace(buildSuffixRe.ReplaceAllString(label, "")); cleaned != "" {
		label = cleaned
	}

	if champ != "" {
		// Strip leading "<Champion>" (e.g. "Ahri - Escalado", "Ahri #1", "Ahri vs Zed")
		leadRe := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(champ) + `(?:$|[\s\-·•|:/–—]+)`)
		if leadRe.MatchString(label) {
			label = strings.TrimSpace(leadRe.ReplaceAllString(label, ""))
		} else {
			// Strip trailing redundant "<Champion>" (e.g. "Oneshot Syndra" -> "Oneshot"),
			// but preserve mirror-match labels like "vs Ahri".
			trailRe := regexp.MustCompile(`(?i)[\s\-·•|:/–—]+` + regexp.QuoteMeta(champ) + `$`)
			if loc := trailRe.FindStringIndex(label); loc != nil {
				before := strings.TrimSpace(label[:loc[0]])
				if before != "" && !strings.HasSuffix(strings.ToLower(before), "vs") {
					label = before
				}
			}
		}

		label = strings.Trim(label, " -·•|:/–—")
		label = multiSpaceRe.ReplaceAllString(label, " ")
	}

	// Localize common generic Skill-Capped build names when UI is in Spanish
	if lang != "en_US" {
		switch strings.ToLower(label) {
		case "recommended":
			label = "Recomendada"
		case "standard":
			label = "Estándar"
		case "scaling":
			label = "Escalado"
		}
	}

	var title string
	switch {
	case champ != "" && label != "":
		title = champ + " - " + label
	case champ != "":
		title = champ
	case label != "":
		title = label
	default:
		title = "RuneBuilder"
	}

	runes := []rune(title)
	if len(runes) > maxRunes {
		title = strings.TrimRight(string(runes[:maxRunes]), " -·•|:/–—")
	}
	return title
}

// ImportRunePage writes the given rune page into the LoL client using a dedicated
// managed editable slot (or the user-chosen editable slot) without ever touching Riot presets.
func (c *Client) ImportRunePage(page storage.RunePage, championName string, preferredSlotID int, lastManagedPageID int, legacyPrefix string, lang string) (*LCURunePage, bool, error) {
	if legacyPrefix == "" {
		legacyPrefix = "RuneBuilder"
	}
	pages, err := c.GetRunePages()
	if err != nil {
		return nil, false, err
	}
	ownedCount := c.getOwnedRunePageCount()

	editablePages := make([]LCURunePage, 0, len(pages))
	for _, p := range pages {
		if p.IsEditable {
			editablePages = append(editablePages, p)
		}
	}

	var targetToDelete *LCURunePage
	replacedPreferredSlot := false

	// 1. Explicit preferred slot ID configured in Settings
	if preferredSlotID > 0 {
		for i := range editablePages {
			if editablePages[i].ID == preferredSlotID {
				targetToDelete = &editablePages[i]
				replacedPreferredSlot = true
				break
			}
		}
	}

	// 2. Previously created RuneBuilder managed page (tracked by LCU page ID)
	if targetToDelete == nil && lastManagedPageID > 0 {
		for i := range editablePages {
			if editablePages[i].ID == lastManagedPageID {
				targetToDelete = &editablePages[i]
				break
			}
		}
	}

	// 3. Legacy RuneBuilder managed page using the old "<prefix>:" naming scheme
	if targetToDelete == nil {
		tagPrefix := legacyPrefix + ":"
		for i := range editablePages {
			if strings.HasPrefix(editablePages[i].Name, tagPrefix) {
				targetToDelete = &editablePages[i]
				break
			}
		}
	}

	// 4. If no dedicated page yet and user is already at their owned cap, recycle an editable page
	if targetToDelete == nil && len(editablePages) >= ownedCount && len(editablePages) > 0 {
		// Prefer currently selected editable page, otherwise last editable page
		for i := range editablePages {
			if editablePages[i].Current {
				targetToDelete = &editablePages[i]
				break
			}
		}
		if targetToDelete == nil {
			targetToDelete = &editablePages[len(editablePages)-1]
		}
	}

	if targetToDelete != nil {
		if err := c.doJSON(http.MethodDelete, fmt.Sprintf("/lol-perks/v1/pages/%d", targetToDelete.ID), nil, nil); err != nil {
			return nil, false, fmt.Errorf("no se pudo reemplazar la página editable (%s): %w", targetToDelete.Name, err)
		}
	}

	// Clean perk IDs (remove zeros just in case)
	perks := make([]int, 0, len(page.SelectedPerkIDs))
	for _, id := range page.SelectedPerkIDs {
		if id > 0 {
			perks = append(perks, id)
		}
	}

	title := FormatLCURunePageName(championName, page.Name, lang)

	payload := map[string]any{
		"name":            title,
		"primaryStyleId":  page.PrimaryStyleID,
		"subStyleId":      page.SubStyleID,
		"selectedPerkIds": perks,
		"current":         true,
	}

	var created LCURunePage
	if err := c.doJSON(http.MethodPost, "/lol-perks/v1/pages", payload, &created); err != nil {
		return nil, false, fmt.Errorf("no se pudo crear la página en LoL: %w", err)
	}

	// Explicitly activate it to guarantee immediate selection in Champ Select
	_ = c.doJSON(http.MethodPut, "/lol-perks/v1/currentpage", created.ID, nil)

	return &created, replacedPreferredSlot, nil
}

// SetSummonerSpells sets D and F summoner spells during Champ Select, respecting FlashKey preference.
func (c *Client) SetSummonerSpells(spell1ID, spell2ID int, flashKey string) error {
	if spell1ID <= 0 && spell2ID <= 0 {
		return nil
	}
	const flashID = 4
	s1, s2 := spell1ID, spell2ID
	if flashKey == "F" {
		if s1 == flashID && s2 != flashID {
			s1, s2 = s2, s1
		}
	} else {
		if s2 == flashID && s1 != flashID {
			s1, s2 = s2, s1
		}
	}

	payload := map[string]any{}
	if s1 > 0 {
		payload["spell1Id"] = s1
	}
	if s2 > 0 {
		payload["spell2Id"] = s2
	}
	return c.doJSON(http.MethodPatch, "/lol-champ-select/v1/session/my-selection", payload, nil)
}

// SyncItemSets pushes RuneBuilder item sets to the LoL client while preserving all user-created Riot sets.
func (c *Client) SyncItemSets(sets []storage.ItemSet) error {
	summoner, err := c.GetCurrentSummoner()
	if err != nil {
		return fmt.Errorf("no se pudo obtener el invocador actual: %w", err)
	}

	path := fmt.Sprintf("/lol-item-sets/v1/item-sets/%d/sets", summoner.SummonerID)
	var existing struct {
		AccountID int64            `json:"accountId"`
		ItemSets  []map[string]any `json:"itemSets"`
		Timestamp int64            `json:"timestamp"`
	}
	if err := c.doJSON(http.MethodGet, path, nil, &existing); err != nil {
		// Initialize empty wrapper if first time
		existing.AccountID = summoner.AccountID
		existing.ItemSets = []map[string]any{}
	}

	// Keep all non-RuneBuilder sets untouched
	merged := make([]map[string]any, 0, len(existing.ItemSets)+len(sets))
	for _, s := range existing.ItemSets {
		uid, _ := s["uid"].(string)
		if strings.HasPrefix(uid, managedItemSetUIDPrefix) {
			continue
		}
		merged = append(merged, s)
	}

	for idx, is := range sets {
		lcuMap := "any"
		assocMaps := []int{}
		switch strings.ToUpper(is.Map) {
		case "SR":
			lcuMap = "SR"
			assocMaps = []int{11}
		case "ARAM", "HA":
			lcuMap = "HA"
			assocMaps = []int{12}
		}

		assocChamps := []int{}
		if is.ChampionID > 0 {
			assocChamps = []int{is.ChampionID}
		}

		lcuBlocks := make([]map[string]any, 0, len(is.Blocks))
		for _, b := range is.Blocks {
			if len(b.Items) == 0 {
				continue
			}
			lcuItems := make([]map[string]any, 0, len(b.Items))
			for _, it := range b.Items {
				cnt := it.Count
				if cnt <= 0 {
					cnt = 1
				}
				storeID := normalizeLCUItemID(it.ID)
				lcuItems = append(lcuItems, map[string]any{
					"id":    strconv.Itoa(storeID),
					"count": cnt,
				})
			}
			lcuBlocks = append(lcuBlocks, map[string]any{
				"type":                b.Title,
				"items":               lcuItems,
				"hideIfSummonerSpell": "",
				"showIfSummonerSpell": "",
			})
		}

		if len(lcuBlocks) == 0 {
			continue
		}

		merged = append(merged, map[string]any{
			"uid":                 managedItemSetUIDPrefix + is.ID,
			"title":               "RuneBuilder: " + is.Title,
			"type":                "custom",
			"map":                 lcuMap,
			"mode":                "any",
			"associatedChampions": assocChamps,
			"associatedMaps":      assocMaps,
			"blocks":              lcuBlocks,
			"preferredItemSlots":  []any{},
			"sortrank":            idx,
			"startedFrom":         "blank",
		})
	}

	payload := map[string]any{
		"accountId": summoner.AccountID,
		"itemSets":  merged,
		"timestamp": time.Now().UnixMilli(),
	}

	return c.doJSON(http.MethodPut, path, payload, nil)
}

func normalizeLCUItemID(id int) int {
	switch id {
	case 3040:
		return 3003 // Seraph's Embrace -> Archangel's Staff
	case 3042:
		return 3004 // Muramana -> Manamune
	case 3121:
		return 3119 // Fimbulwinter -> Winter's Approach
	case 2530:
		return 2526 // Diadem of Songs -> Whispering Circlet
	case 3866, 3867:
		return 3865 // Runic Compass / Bounty of Worlds -> World Atlas
	default:
		return id
	}
}
