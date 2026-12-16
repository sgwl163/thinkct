package sysin

type OfficialInput struct {
	Id           int64  `json:"id"`
	AdvertiserId int64  `json:"advertiserId"`
	OwnerVersion int64  `json:"ownerVersion"`
	Version      int64  `json:"version"`
	Page         int    `json:"page"`
	PageSize     int    `json:"pageSize"`
	Status       string `json:"status"`
	Keyword      string `json:"keyword"`
	Method       string `json:"method"`
	Reference    string `json:"reference"`
	Reason       string `json:"reason"`
	ExpiresAt    string `json:"expiresAt"`
}
