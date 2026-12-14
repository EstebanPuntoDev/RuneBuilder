package skillcapped

type BuildVariant struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Href  string `json:"href"`
}

type ItemEntry struct {
	ID    int `json:"id"`
	Count int `json:"count"`
}

type ItemBlock struct {
	Title string      `json:"title"`
	Items []ItemEntry `json:"items"`
}

type GuideResult struct {
	URL             string         `json:"url"`
	ChampionKey     string         `json:"championKey"`
	ChampionSlug    string         `json:"championSlug"`
	Role            string         `json:"role"`
	AvailableRoles  []string       `json:"availableRoles"`
	Patch           string         `json:"patch"`
	Tier            string         `json:"tier"`
	ActiveBuildID   string         `json:"activeBuildId"`
	ActiveBuildName string         `json:"activeBuildName"`
	Builds          []BuildVariant `json:"builds"`

	PrimaryStyleID  int         `json:"primaryStyleId"`
	SubStyleID      int         `json:"subStyleId"`
	SelectedPerkIDs []int       `json:"selectedPerkIds"`
	Spell1Key       string      `json:"spell1Key"`
	Spell2Key       string      `json:"spell2Key"`
	ItemBlocks      []ItemBlock `json:"itemBlocks"`
}
