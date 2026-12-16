package sysin

type ClickInp struct {
	SearchID   string `json:"searchId"`
	DocumentID string `json:"documentId"`
	Source     string `json:"source"`
	Position   int    `json:"position"`
}

type KeywordCount struct {
	Keyword string `json:"keyword" orm:"keyword"`
	Count   int64  `json:"count" orm:"hits"`
}

type QualityModel struct {
	Enabled              bool           `json:"enabled"`
	Searches             int64          `json:"searches" orm:"searches"`
	Empty                int64          `json:"empty" orm:"zero_count"`
	Eligible             int64          `json:"eligible" orm:"eligible"`
	Clicked              int64          `json:"clicked" orm:"clicked"`
	OrganicClicks        int64          `json:"organicClicks" orm:"organic_clicks"`
	RecommendationClicks int64          `json:"recommendationClicks" orm:"recommendation_clicks"`
	AverageMS            float64        `json:"averageMs" orm:"avg_ms"`
	Hot                  []KeywordCount `json:"hot"`
	NoResults            []KeywordCount `json:"noResults"`
}
