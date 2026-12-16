package gamedata

type Champion struct {
	ID        int      `json:"id"`
	Key       string   `json:"key"`
	Name      string   `json:"name"`
	Title     string   `json:"title"`
	Tags      []string `json:"tags"`
	IconURL   string   `json:"iconUrl"`
	SplashURL string   `json:"splashUrl"`
}

type Rune struct {
	ID        int    `json:"id"`
	Key       string `json:"key"`
	Name      string `json:"name"`
	AltName   string `json:"altName,omitempty"`
	IconURL   string `json:"iconUrl"`
	ShortDesc string `json:"shortDesc"`
	LongDesc  string `json:"longDesc"`
}

type RuneSlot struct {
	Runes []Rune `json:"runes"`
}

type RuneTree struct {
	ID          int        `json:"id"`
	Key         string     `json:"key"`
	Name        string     `json:"name"`
	IconURL     string     `json:"iconUrl"`
	AccentColor string     `json:"accentColor"`
	Slots       []RuneSlot `json:"slots"`
}

type StatShard struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ShortDesc string `json:"shortDesc"`
	IconURL   string `json:"iconUrl"`
}

type StatShardRow struct {
	RowName string      `json:"rowName"`
	Shards  []StatShard `json:"shards"`
}

type SummonerSpell struct {
	ID          int      `json:"id"`
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Cooldown    float64  `json:"cooldown"`
	IconURL     string   `json:"iconUrl"`
	IsSR        bool     `json:"isSr"`
	IsARAM      bool     `json:"isAram"`
	Modes       []string `json:"modes"`
}

type Item struct {
	ID          int                `json:"id"`
	Name        string             `json:"name"`
	AltNames    []string           `json:"altNames,omitempty"`
	Plaintext   string             `json:"plaintext"`
	Description string             `json:"description"`
	TotalGold   int                `json:"totalGold"`
	BaseGold    int                `json:"baseGold"`
	SellGold    int                `json:"sellGold"`
	IconURL     string             `json:"iconUrl"`
	Tags        []string           `json:"tags"`
	From        []int              `json:"from"`
	Into        []int              `json:"into"`
	Depth       int                `json:"depth"`
	IsSR        bool               `json:"isSr"`
	IsARAM      bool               `json:"isAram"`
	Stats       map[string]float64 `json:"stats"`
}

type GameDataBundle struct {
	Version        string          `json:"version"`
	Language       string          `json:"language"`
	Champions      []Champion      `json:"champions"`
	RuneTrees      []RuneTree      `json:"runeTrees"`
	StatShardRows  []StatShardRow  `json:"statShardRows"`
	SummonerSpells []SummonerSpell `json:"summonerSpells"`
	Items          []Item          `json:"items"`
	CachedAt       int64           `json:"cachedAt"`
	Offline        bool            `json:"offline"`
}
