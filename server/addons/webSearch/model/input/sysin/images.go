package sysin

type ImageResult struct {
	ID          string `json:"id"`
	ImageURL    string `json:"imageUrl"`
	Description string `json:"description"`
	AltText     string `json:"altText,omitempty"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
	SourceTitle string `json:"sourceTitle"`
	SourceURL   string `json:"sourceUrl"`
	SiteName    string `json:"siteName"`
}

type ImageSearchModel struct {
	Query        string        `json:"query"`
	Results      []ImageResult `json:"results"`
	Total        int64         `json:"total"`
	Page         int           `json:"page"`
	PageSize     int           `json:"pageSize"`
	HasMore      bool          `json:"hasMore"`
	ResponseTime int64         `json:"responseTime"`
}
