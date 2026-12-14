package lcu

type LockfileInfo struct {
	ProcessName string
	PID         int
	Port        int
	Password    string
	Protocol    string
	InstallDir  string
}

type SummonerInfo struct {
	SummonerID  int64  `json:"summonerId"`
	AccountID   int64  `json:"accountId"`
	DisplayName string `json:"displayName"`
	GameName    string `json:"gameName"`
	TagLine     string `json:"tagLine"`
}

type LCURunePage struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	PrimaryStyleID  int    `json:"primaryStyleId"`
	SubStyleID      int    `json:"subStyleId"`
	SelectedPerkIDs []int  `json:"selectedPerkIds"`
	Current         bool   `json:"current"`
	IsActive        bool   `json:"isActive"`
	IsEditable      bool   `json:"isEditable"`
	IsDeletable     bool   `json:"isDeletable"`
	IsValid         bool   `json:"isValid"`
}

type ChampSelectState struct {
	Active           bool   `json:"active"`
	ChampionID       int    `json:"championId"`
	IsLockedIn       bool   `json:"isLockedIn"`
	IsHovering       bool   `json:"isHovering"`
	Spell1ID         int    `json:"spell1Id"`
	Spell2ID         int    `json:"spell2Id"`
	AssignedPosition string `json:"assignedPosition"`
	MapID            int    `json:"mapId"` // 11 = SR, 12 = ARAM
	Simulated        bool   `json:"simulated"`
}

type StatusSnapshot struct {
	Connected   bool             `json:"connected"`
	Phase       string           `json:"phase"`
	Summoner    *SummonerInfo    `json:"summoner"`
	ChampSelect ChampSelectState `json:"champSelect"`
	InGame      bool             `json:"inGame"`
}
