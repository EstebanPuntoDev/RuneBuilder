package gamedata

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	ddragonBase = "https://ddragon.leagueoflegends.com"
	cdragonBase = "https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global"
)

var treeOrder = map[int]int{
	8000: 0, // Precision
	8100: 1, // Domination
	8200: 2, // Sorcery
	8400: 3, // Resolve
	8300: 4, // Inspiration
}

var treeAccentColors = map[int]string{
	8000: "#C8AA6E", // Precision - Warm Gold
	8100: "#D44242", // Domination - Crimson
	8200: "#6C8CFF", // Sorcery - Arcane Cobalt
	8400: "#5AC478", // Resolve - Jade Emerald
	8300: "#49B8C6", // Inspiration - Hextech Cyan
}

var spellOrder = map[int]int{
	4:  0,  // Flash
	14: 1,  // Ignite
	12: 2,  // Teleport
	11: 3,  // Smite
	7:  4,  // Heal
	21: 5,  // Barrier
	3:  6,  // Exhaust
	6:  7,  // Ghost
	1:  8,  // Cleanse
	32: 9,  // Mark (ARAM Snowball)
	13: 10, // Clarity (ARAM)
}

type Service struct {
	cacheDir string
	client   *http.Client
	mu       sync.RWMutex
	bundles  map[string]*GameDataBundle
}

func NewService(appDataDir string) *Service {
	cacheDir := filepath.Join(appDataDir, "cache")
	_ = os.MkdirAll(cacheDir, 0o755)
	return &Service{
		cacheDir: cacheDir,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
		bundles: make(map[string]*GameDataBundle),
	}
}

func normalizeLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "en", "en_us", "en-us":
		return "en_US"
	default:
		return "es_ES"
	}
}

func (s *Service) GetBundle(lang string, forceRefresh bool) (*GameDataBundle, error) {
	lang = normalizeLanguage(lang)

	if !forceRefresh {
		s.mu.RLock()
		if b, ok := s.bundles[lang]; ok {
			s.mu.RUnlock()
			return b, nil
		}
		s.mu.RUnlock()
	}

	latestVersion, verErr := s.fetchLatestVersion()
	if verErr == nil && !forceRefresh {
		if cached, err := s.loadCache(latestVersion, lang); err == nil {
			s.mu.Lock()
			s.bundles[lang] = cached
			s.mu.Unlock()
			return cached, nil
		}
	}

	// If offline or version fetch failed, try newest cached file on disk.
	if verErr != nil {
		if cached, err := s.loadNewestCache(lang); err == nil {
			cached.Offline = true
			s.mu.Lock()
			s.bundles[lang] = cached
			s.mu.Unlock()
			return cached, nil
		}
		return nil, fmt.Errorf("no se pudo obtener la versión de Data Dragon y no hay caché local: %w", verErr)
	}

	bundle, err := s.downloadBundle(latestVersion, lang)
	if err != nil {
		// Fallback to any local cache if download fails midway
		if cached, cErr := s.loadNewestCache(lang); cErr == nil {
			cached.Offline = true
			s.mu.Lock()
			s.bundles[lang] = cached
			s.mu.Unlock()
			return cached, nil
		}
		return nil, err
	}

	_ = s.saveCache(bundle)
	s.mu.Lock()
	s.bundles[lang] = bundle
	s.mu.Unlock()
	return bundle, nil
}

func (s *Service) fetchLatestVersion() (string, error) {
	body, err := s.httpGet(ddragonBase + "/api/versions.json")
	if err != nil {
		return "", err
	}
	var versions []string
	if err := json.Unmarshal(body, &versions); err != nil {
		return "", err
	}
	if len(versions) == 0 {
		return "", fmt.Errorf("versions.json vacío")
	}
	return versions[0], nil
}

func (s *Service) downloadBundle(version, lang string) (*GameDataBundle, error) {
	var (
		wg        sync.WaitGroup
		champions []Champion
		trees     []RuneTree
		shards    []StatShardRow
		spells    []SummonerSpell
		items     []Item
		errs      [4]error
	)

	wg.Add(5)

	go func() {
		defer wg.Done()
		champions, errs[0] = s.fetchChampions(version, lang)
	}()
	go func() {
		defer wg.Done()
		trees, errs[1] = s.fetchRuneTrees(version, lang)
	}()
	go func() {
		defer wg.Done()
		shards = s.fetchStatShards(lang)
	}()
	go func() {
		defer wg.Done()
		spells, errs[2] = s.fetchSummonerSpells(version, lang)
	}()
	go func() {
		defer wg.Done()
		items, errs[3] = s.fetchItems(version, lang)
	}()

	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	return &GameDataBundle{
		Version:        version,
		Language:       lang,
		Champions:      champions,
		RuneTrees:      trees,
		StatShardRows:  shards,
		SummonerSpells: spells,
		Items:          items,
		CachedAt:       time.Now().Unix(),
		Offline:        false,
	}, nil
}

func (s *Service) fetchChampions(version, lang string) ([]Champion, error) {
	url := fmt.Sprintf("%s/cdn/%s/data/%s/champion.json", ddragonBase, version, lang)
	body, err := s.httpGet(url)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data map[string]struct {
			ID    string   `json:"id"`
			Key   string   `json:"key"`
			Name  string   `json:"name"`
			Title string   `json:"title"`
			Tags  []string `json:"tags"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	out := make([]Champion, 0, len(payload.Data))
	for _, c := range payload.Data {
		numID, err := strconv.Atoi(c.Key)
		if err != nil {
			continue
		}
		out = append(out, Champion{
			ID:        numID,
			Key:       c.ID,
			Name:      c.Name,
			Title:     c.Title,
			Tags:      c.Tags,
			IconURL:   fmt.Sprintf("%s/cdn/%s/img/champion/%s.png", ddragonBase, version, c.ID),
			SplashURL: fmt.Sprintf("%s/cdn/img/champion/splash/%s_0.jpg", ddragonBase, c.ID),
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

func (s *Service) fetchRuneTrees(version, lang string) ([]RuneTree, error) {
	primaryURL := fmt.Sprintf("%s/cdn/%s/data/%s/runesReforged.json", ddragonBase, version, lang)
	altLang := "en_US"
	if lang == "en_US" {
		altLang = "es_ES"
	}
	altURL := fmt.Sprintf("%s/cdn/%s/data/%s/runesReforged.json", ddragonBase, version, altLang)

	var (
		wg          sync.WaitGroup
		body        []byte
		altBody     []byte
		primaryErr  error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		body, primaryErr = s.httpGet(primaryURL)
	}()
	go func() {
		defer wg.Done()
		if b, err := s.httpGet(altURL); err == nil {
			altBody = b
		}
	}()
	wg.Wait()

	if primaryErr != nil {
		return nil, primaryErr
	}

	type rawTreePayload []struct {
		ID    int    `json:"id"`
		Key   string `json:"key"`
		Name  string `json:"name"`
		Icon  string `json:"icon"`
		Slots []struct {
			Runes []struct {
				ID        int    `json:"id"`
				Key       string `json:"key"`
				Icon      string `json:"icon"`
				Name      string `json:"name"`
				ShortDesc string `json:"shortDesc"`
				LongDesc  string `json:"longDesc"`
			} `json:"runes"`
		} `json:"slots"`
	}

	var raw rawTreePayload
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	altNameByID := make(map[int]string)
	if len(altBody) > 0 {
		var altRaw rawTreePayload
		if json.Unmarshal(altBody, &altRaw) == nil {
			for _, t := range altRaw {
				for _, sl := range t.Slots {
					for _, r := range sl.Runes {
						altNameByID[r.ID] = r.Name
					}
				}
			}
		}
	}

	out := make([]RuneTree, 0, len(raw))
	for _, t := range raw {
		accent := treeAccentColors[t.ID]
		if accent == "" {
			accent = "#C8AA6E"
		}
		slots := make([]RuneSlot, 0, len(t.Slots))
		for _, sl := range t.Slots {
			runes := make([]Rune, 0, len(sl.Runes))
			for _, r := range sl.Runes {
				altName := altNameByID[r.ID]
				if strings.EqualFold(altName, r.Name) {
					altName = ""
				}
				runes = append(runes, Rune{
					ID:        r.ID,
					Key:       r.Key,
					Name:      r.Name,
					AltName:   altName,
					IconURL:   fmt.Sprintf("%s/cdn/img/%s", ddragonBase, r.Icon),
					ShortDesc: r.ShortDesc,
					LongDesc:  r.LongDesc,
				})
			}
			slots = append(slots, RuneSlot{Runes: runes})
		}
		out = append(out, RuneTree{
			ID:          t.ID,
			Key:         t.Key,
			Name:        t.Name,
			IconURL:     fmt.Sprintf("%s/cdn/img/%s", ddragonBase, t.Icon),
			AccentColor: accent,
			Slots:       slots,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		oi, oki := treeOrder[out[i].ID]
		oj, okj := treeOrder[out[j].ID]
		if !oki {
			oi = 99
		}
		if !okj {
			oj = 99
		}
		return oi < oj
	})

	return out, nil
}

func (s *Service) fetchStatShards(lang string) []StatShardRow {
	cdLang := "es_es"
	rowNames := []string{"Ofensivo", "Flexible", "Defensivo"}
	if lang == "en_US" {
		cdLang = "default"
		rowNames = []string{"Offense", "Flex", "Defense"}
	}

	// Fetch live stat shard definitions & slot layout from CommunityDragon
	stylesBody, errStyles := s.httpGet(fmt.Sprintf("%s/%s/v1/perkstyles.json", cdragonBase, cdLang))
	perksBody, errPerks := s.httpGet(fmt.Sprintf("%s/%s/v1/perks.json", cdragonBase, cdLang))

	if errStyles == nil && errPerks == nil {
		var stylesResp struct {
			Styles []struct {
				Slots []struct {
					Type  string `json:"type"`
					Perks []int  `json:"perks"`
				} `json:"slots"`
			} `json:"styles"`
		}
		var perksResp []struct {
			ID        int    `json:"id"`
			Name      string `json:"name"`
			ShortDesc string `json:"shortDesc"`
			Tooltip   string `json:"tooltip"`
			IconPath  string `json:"iconPath"`
		}

		if json.Unmarshal(stylesBody, &stylesResp) == nil && json.Unmarshal(perksBody, &perksResp) == nil && len(stylesResp.Styles) > 0 {
			perkMap := make(map[int]struct {
				Name      string
				ShortDesc string
				IconPath  string
			}, len(perksResp))
			for _, p := range perksResp {
				desc := p.ShortDesc
				if desc == "" {
					desc = p.Tooltip
				}
				perkMap[p.ID] = struct {
					Name      string
					ShortDesc string
					IconPath  string
				}{Name: p.Name, ShortDesc: desc, IconPath: p.IconPath}
			}

			var rows []StatShardRow
			rowIdx := 0
			for _, sl := range stylesResp.Styles[0].Slots {
				if sl.Type != "kStatMod" || len(sl.Perks) == 0 {
					continue
				}
				shards := make([]StatShard, 0, len(sl.Perks))
				for _, pid := range sl.Perks {
					info := perkMap[pid]
					shards = append(shards, StatShard{
						ID:        pid,
						Name:      info.Name,
						ShortDesc: info.ShortDesc,
						IconURL:   resolveStatShardIcon(pid, info.IconPath),
					})
				}
				name := fmt.Sprintf("Row %d", rowIdx+1)
				if rowIdx < len(rowNames) {
					name = rowNames[rowIdx]
				}
				rows = append(rows, StatShardRow{
					RowName: name,
					Shards:  shards,
				})
				rowIdx++
			}
			if len(rows) == 3 {
				return rows
			}
		}
	}

	return fallbackStatShards(lang)
}

func resolveStatShardIcon(id int, cdragonIconPath string) string {
	known := map[int]string{
		5008: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsAdaptiveForceIcon.png",
		5005: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsAttackSpeedIcon.png",
		5007: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsCDRScalingIcon.png",
		5010: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsMovementSpeedIcon.png",
		5001: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsHealthScalingIcon.png",
		5011: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsHealthPlusIcon.png",
		5013: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsTenacityIcon.png",
		5002: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsArmorIcon.png",
		5003: ddragonBase + "/cdn/img/perk-images/StatMods/StatModsMagicResIcon.png",
	}
	if u, ok := known[id]; ok {
		return u
	}
	if cdragonIconPath != "" {
		lower := strings.ToLower(strings.TrimPrefix(cdragonIconPath, "/lol-game-data/assets/"))
		return "https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/default/" + lower
	}
	return known[5008]
}

func fallbackStatShards(lang string) []StatShardRow {
	if lang == "en_US" {
		return []StatShardRow{
			{
				RowName: "Offense",
				Shards: []StatShard{
					{ID: 5008, Name: "Adaptive Force", ShortDesc: "+9 Adaptive Force", IconURL: resolveStatShardIcon(5008, "")},
					{ID: 5005, Name: "Attack Speed", ShortDesc: "+10% Attack Speed", IconURL: resolveStatShardIcon(5005, "")},
					{ID: 5007, Name: "Ability Haste", ShortDesc: "+8 Ability Haste", IconURL: resolveStatShardIcon(5007, "")},
				},
			},
			{
				RowName: "Flex",
				Shards: []StatShard{
					{ID: 5008, Name: "Adaptive Force", ShortDesc: "+9 Adaptive Force", IconURL: resolveStatShardIcon(5008, "")},
					{ID: 5010, Name: "Move Speed", ShortDesc: "+2% Move Speed", IconURL: resolveStatShardIcon(5010, "")},
					{ID: 5001, Name: "Health Scaling", ShortDesc: "+10-180 Health (based on level)", IconURL: resolveStatShardIcon(5001, "")},
				},
			},
			{
				RowName: "Defense",
				Shards: []StatShard{
					{ID: 5011, Name: "Health", ShortDesc: "+65 Health", IconURL: resolveStatShardIcon(5011, "")},
					{ID: 5013, Name: "Tenacity and Slow Resist", ShortDesc: "+10% Tenacity and Slow Resist", IconURL: resolveStatShardIcon(5013, "")},
					{ID: 5001, Name: "Health Scaling", ShortDesc: "+10-180 Health (based on level)", IconURL: resolveStatShardIcon(5001, "")},
				},
			},
		}
	}

	return []StatShardRow{
		{
			RowName: "Ofensivo",
			Shards: []StatShard{
				{ID: 5008, Name: "Fuerza adaptable", ShortDesc: "+9 de fuerza adaptable", IconURL: resolveStatShardIcon(5008, "")},
				{ID: 5005, Name: "Velocidad de ataque", ShortDesc: "+10% de velocidad de ataque", IconURL: resolveStatShardIcon(5005, "")},
				{ID: 5007, Name: "Velocidad de habilidades", ShortDesc: "+8 de velocidad de habilidades", IconURL: resolveStatShardIcon(5007, "")},
			},
		},
		{
			RowName: "Flexible",
			Shards: []StatShard{
				{ID: 5008, Name: "Fuerza adaptable", ShortDesc: "+9 de fuerza adaptable", IconURL: resolveStatShardIcon(5008, "")},
				{ID: 5010, Name: "Velocidad de movimiento", ShortDesc: "+2% de velocidad de movimiento", IconURL: resolveStatShardIcon(5010, "")},
				{ID: 5001, Name: "Vida progresiva", ShortDesc: "+10-180 de vida (según el nivel)", IconURL: resolveStatShardIcon(5001, "")},
			},
		},
		{
			RowName: "Defensivo",
			Shards: []StatShard{
				{ID: 5011, Name: "Vida", ShortDesc: "+65 de vida", IconURL: resolveStatShardIcon(5011, "")},
				{ID: 5013, Name: "Tenacidad y resistencia a ralentizaciones", ShortDesc: "+10% de tenacidad y resistencia a ralentizaciones", IconURL: resolveStatShardIcon(5013, "")},
				{ID: 5001, Name: "Vida progresiva", ShortDesc: "+10-180 de vida (según el nivel)", IconURL: resolveStatShardIcon(5001, "")},
			},
		},
	}
}

func (s *Service) fetchSummonerSpells(version, lang string) ([]SummonerSpell, error) {
	url := fmt.Sprintf("%s/cdn/%s/data/%s/summoner.json", ddragonBase, version, lang)
	body, err := s.httpGet(url)
	if err != nil {
		return nil, err
	}

	var payload struct {
		Data map[string]struct {
			ID          string    `json:"id"`
			Key         string    `json:"key"`
			Name        string    `json:"name"`
			Description string    `json:"description"`
			Cooldown    []float64 `json:"cooldown"`
			Modes       []string  `json:"modes"`
			Image       struct {
				Full string `json:"full"`
			} `json:"image"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	out := make([]SummonerSpell, 0, 12)
	for _, sp := range payload.Data {
		id, err := strconv.Atoi(sp.Key)
		if err != nil {
			continue
		}
		// Only keep real playable SR / ARAM spells
		if _, allowed := spellOrder[id]; !allowed {
			continue
		}
		isSR := false
		isARAM := false
		for _, m := range sp.Modes {
			if m == "CLASSIC" {
				isSR = true
			}
			if m == "ARAM" {
				isARAM = true
			}
		}
		if !isSR && !isARAM {
			continue
		}
		cd := 0.0
		if len(sp.Cooldown) > 0 {
			cd = sp.Cooldown[0]
		}
		out = append(out, SummonerSpell{
			ID:          id,
			Key:         sp.ID,
			Name:        sp.Name,
			Description: sp.Description,
			Cooldown:    cd,
			IconURL:     fmt.Sprintf("%s/cdn/%s/img/spell/%s", ddragonBase, version, sp.Image.Full),
			IsSR:        isSR,
			IsARAM:      isARAM,
			Modes:       sp.Modes,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return spellOrder[out[i].ID] < spellOrder[out[j].ID]
	})
	return out, nil
}

func (s *Service) fetchItems(version, lang string) ([]Item, error) {
	primaryURL := fmt.Sprintf("%s/cdn/%s/data/%s/item.json", ddragonBase, version, lang)
	altLang := "en_US"
	if lang == "en_US" {
		altLang = "es_ES"
	}
	altURL := fmt.Sprintf("%s/cdn/%s/data/%s/item.json", ddragonBase, version, altLang)

	var (
		wg          sync.WaitGroup
		primaryBody []byte
		altBody     []byte
		primaryErr  error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		primaryBody, primaryErr = s.httpGet(primaryURL)
	}()
	go func() {
		defer wg.Done()
		// Best-effort fetch of the alternate language so item search works in both ES and EN.
		if body, err := s.httpGet(altURL); err == nil {
			altBody = body
		}
	}()
	wg.Wait()

	if primaryErr != nil {
		return nil, primaryErr
	}
	return parseItemsFromPayloads(version, primaryBody, altBody)
}

type rawItemEntry struct {
	Name             string             `json:"name"`
	Plaintext        string             `json:"plaintext"`
	Description      string             `json:"description"`
	RequiredAlly     string             `json:"requiredAlly"`
	RequiredChampion string             `json:"requiredChampion"`
	InStore          *bool              `json:"inStore"`
	HideFromAll      bool               `json:"hideFromAll"`
	SpecialRecipe    int                `json:"specialRecipe"`
	From             []string           `json:"from"`
	Into             []string           `json:"into"`
	Depth            int                `json:"depth"`
	Tags             []string           `json:"tags"`
	Maps             map[string]bool    `json:"maps"`
	Stats            map[string]float64 `json:"stats"`
	Gold             struct {
		Base        int  `json:"base"`
		Total       int  `json:"total"`
		Sell        int  `json:"sell"`
		Purchasable bool `json:"purchasable"`
	} `json:"gold"`
	Image struct {
		Full string `json:"full"`
	} `json:"image"`
}

func parseItemsFromPayloads(version string, primaryBody, altBody []byte) ([]Item, error) {
	var payload struct {
		Data map[string]rawItemEntry `json:"data"`
	}
	if err := json.Unmarshal(primaryBody, &payload); err != nil {
		return nil, err
	}

	var altData map[string]rawItemEntry
	if len(altBody) > 0 {
		var altPayload struct {
			Data map[string]rawItemEntry `json:"data"`
		}
		if json.Unmarshal(altBody, &altPayload) == nil {
			altData = altPayload.Data
		}
	}

	// Collect names of transformed items (e.g. Seraph's Embrace / Abrazo del Serafín -> Archangel's Staff,
	// Muramana -> Manamune, Fimbulwinter -> Winter's Approach, Diadem of Songs -> Whispering Circlet)
	// across BOTH languages so searching in ES or EN always finds the purchasable store item.
	transformedAliases := make(map[int][]string)
	collectTransformed := func(src map[string]rawItemEntry) {
		for idStr, raw := range src {
			id, err := strconv.Atoi(idStr)
			if err != nil || id >= 10000 || raw.SpecialRecipe <= 0 || raw.Name == "" {
				continue
			}
			if raw.Maps["11"] || raw.Maps["12"] {
				transformedAliases[raw.SpecialRecipe] = append(transformedAliases[raw.SpecialRecipe], raw.Name)
			}
		}
	}
	collectTransformed(payload.Data)
	collectTransformed(altData)

	out := make([]Item, 0, 280)
	for idStr, raw := range payload.Data {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}
		// Exclude Arena/Swiftplay/Special mode duplicates (IDs >= 10000, e.g. 123xxx/22xxxx/32xxxx/66xxxx) and Ornn/champ-specific items
		if id >= 10000 || raw.RequiredAlly != "" || raw.RequiredChampion != "" {
			continue
		}
		if !raw.Gold.Purchasable || raw.HideFromAll {
			continue
		}
		if raw.InStore != nil && !*raw.InStore {
			continue
		}
		isSR := raw.Maps["11"]
		isARAM := raw.Maps["12"]
		if !isSR && !isARAM {
			continue
		}

		fromIDs := parseStringIntSlice(raw.From)
		intoIDs := parseStringIntSlice(raw.Into)

		var altNames []string
		seenAlt := map[string]bool{strings.ToLower(strings.TrimSpace(raw.Name)): true}
		addAlt := func(candidate string) {
			c := strings.TrimSpace(candidate)
			if c == "" {
				return
			}
			low := strings.ToLower(c)
			if seenAlt[low] {
				return
			}
			seenAlt[low] = true
			altNames = append(altNames, c)
		}

		if altRaw, ok := altData[idStr]; ok {
			addAlt(altRaw.Name)
		}
		for _, alias := range transformedAliases[id] {
			addAlt(alias)
		}

		plaintext := raw.Plaintext
		for _, alias := range altNames {
			if !strings.Contains(strings.ToLower(plaintext), strings.ToLower(alias)) {
				if plaintext != "" {
					plaintext += " · "
				}
				plaintext += alias
			}
		}

		out = append(out, Item{
			ID:          id,
			Name:        raw.Name,
			AltNames:    altNames,
			Plaintext:   plaintext,
			Description: raw.Description,
			TotalGold:   raw.Gold.Total,
			BaseGold:    raw.Gold.Base,
			SellGold:    raw.Gold.Sell,
			IconURL:     fmt.Sprintf("%s/cdn/%s/img/item/%s", ddragonBase, version, raw.Image.Full),
			Tags:        raw.Tags,
			From:        fromIDs,
			Into:        intoIDs,
			Depth:       raw.Depth,
			IsSR:        isSR,
			IsARAM:      isARAM,
			Stats:       raw.Stats,
		})
	}

	// Sort: Legendaries / expensive first or ascending gold? Ascending gold by tier feels super clean in shop, or Legendary first then cost. Let's sort by TotalGold desc then Name asc so full items are immediately visible when browsing!
	sort.Slice(out, func(i, j int) bool {
		if out[i].TotalGold != out[j].TotalGold {
			return out[i].TotalGold > out[j].TotalGold
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})

	return out, nil
}

func parseStringIntSlice(in []string) []int {
	if len(in) == 0 {
		return nil
	}
	out := make([]int, 0, len(in))
	for _, s := range in {
		if v, err := strconv.Atoi(s); err == nil && v < 10000 {
			out = append(out, v)
		}
	}
	return out
}

func (s *Service) httpGet(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "RuneBuilder/1.0")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d al consultar %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

func (s *Service) cachePath(version, lang string) string {
	return filepath.Join(s.cacheDir, fmt.Sprintf("bundle_v4_%s_%s.json", version, lang))
}

func (s *Service) loadCache(version, lang string) (*GameDataBundle, error) {
	data, err := os.ReadFile(s.cachePath(version, lang))
	if err != nil {
		return nil, err
	}
	var b GameDataBundle
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *Service) loadNewestCache(lang string) (*GameDataBundle, error) {
	entries, err := os.ReadDir(s.cacheDir)
	if err != nil {
		return nil, err
	}
	suffix := "_" + lang + ".json"
	var newestPath string
	var newestMod time.Time
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), suffix) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(newestMod) {
			newestMod = info.ModTime()
			newestPath = filepath.Join(s.cacheDir, e.Name())
		}
	}
	if newestPath == "" {
		return nil, os.ErrNotExist
	}
	data, err := os.ReadFile(newestPath)
	if err != nil {
		return nil, err
	}
	var b GameDataBundle
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *Service) saveCache(b *GameDataBundle) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	path := s.cachePath(b.Version, b.Language)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
