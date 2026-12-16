package sysin

type AdSettings struct {
	ApplyOpen       bool   `json:"applyOpen"`
	Contact         string `json:"contact"`
	DeliveryOpen    bool   `json:"deliveryOpen"`
	TopOpen         bool   `json:"topOpen"`
	SideOpen        bool   `json:"sideOpen"`
	EventOpen       bool   `json:"eventOpen"`
	DefaultIconPath string `json:"defaultIconPath"`
}
type AdKey struct {
	Id       int64  `json:"id"`
	Text     string `json:"text"`
	Mode     string `json:"mode"`
	Negative bool   `json:"negative"`
	Priority int    `json:"priority"`
}
type Sponsored struct {
	Slot        string `json:"slot"`
	Brand       string `json:"brand"`
	Host        string `json:"host"`
	Official    bool   `json:"official"`
	Icon        string `json:"icon,omitempty"`
	Image       string `json:"image,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Url         string `json:"url"`
	Token       string `json:"token,omitempty"`
}
type AdApplication struct {
	RequestId string `json:"requestId"`
	Brand     string `json:"brand"`
	Website   string `json:"website"`
	Contact   string `json:"contact"`
	Slot      string `json:"slot"`
	Keywords  string `json:"keywords"`
	Notes     string `json:"notes"`
	Consent   bool   `json:"consent"`
}
type AdEvent struct {
	Token string `json:"token"`
	Type  string `json:"type"`
}
type AdInput struct {
	AdSettings
	Id           int64   `json:"id"`
	Ids          []int64 `json:"ids"`
	Page         int     `json:"page"`
	PageSize     int     `json:"pageSize"`
	Keyword      string  `json:"keyword"`
	Status       string  `json:"status"`
	From         string  `json:"from"`
	To           string  `json:"to"`
	OwnerId      int64   `json:"ownerId"`
	AdvertiserId int64   `json:"advertiserId"`
	CampaignId   int64   `json:"campaignId"`
	Slot         string  `json:"slot"`
	Expiring     bool    `json:"expiring"`
	Daily        bool    `json:"daily"`
	Days         int     `json:"days"`
	Version      int64   `json:"version"`
	KeywordId    int64   `json:"keywordId"`
	Note         string  `json:"note"`
	Brand        string  `json:"brand"`
	Host         string  `json:"host"`

	IconPath     string  `json:"iconPath"`
	ContactOwner string  `json:"contactOwner"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Url          string  `json:"url"`
	ImagePath    string  `json:"imagePath"`
	Priority     int     `json:"priority"`
	StartAt      string  `json:"startAt"`
	EndAt        string  `json:"endAt"`
	Keywords     []AdKey `json:"keywords"`
	Reason       string  `json:"reason"`
	Query        string  `json:"query"`
	Viewport     string  `json:"viewport"`
	Text         string  `json:"text"`
	Mode         string  `json:"mode"`
	Negative     bool    `json:"negative"`
}

type AdInfo struct {
	ApplyOpen bool   `json:"applyOpen"`
	Contact   string `json:"contact"`
}
type AdReceipt struct {
	Receipt string `json:"receipt"`
}
