package sysin

import (
	"context"
	"math"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/consts"
	"hotgo/internal/model/input/form"
)

type SearchInp struct {
	Device   string `json:"device" dc:"展示终端 desktop/mobile，默认 desktop"`
	Query    string `json:"query" v:"required|length:1,200#请输入搜索词|搜索词长度不能超过200个字符" dc:"搜索关键词"`
	Page     int    `json:"page" dc:"页码"`
	PageSize int    `json:"pageSize" dc:"每页条数"`
	Site     string `json:"site" dc:"限定站点主机名"`
	Period   string `json:"period" dc:"时间范围 hour/day/week/month/year"`
}

func (in *SearchInp) Filter(ctx context.Context) error {
	if err := g.Validator().Data(in).Run(ctx); err != nil {
		return err.Current()
	}
	in.Query = strings.TrimSpace(in.Query)
	if len([]rune(in.Query)) == 0 || len([]rune(in.Query)) > 200 {
		return gerror.New("搜索词长度必须为1到200个字符")
	}
	if in.Page < 1 {
		in.Page = 1
	}
	if in.Page > 100 {
		return gerror.New("页码不能超过100")
	}
	if in.PageSize <= 0 {
		in.PageSize = 10
	}
	if in.PageSize > 20 {
		in.PageSize = 20
	}
	switch in.Device {
	case "":
		in.Device = consts.ExtensionDesktop
	case consts.ExtensionDesktop, consts.ExtensionMobile:
	default:
		return gerror.New("设备类型必须是 desktop 或 mobile")
	}
	switch in.Period {
	case "", "hour", "day", "week", "month", "year":
	default:
		return gerror.New("时间范围参数不正确")
	}
	return nil
}

type SearchResult struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	URL         string     `json:"url"`
	SiteName    string     `json:"siteName"`
	SiteLogoURL string     `json:"siteLogoUrl,omitempty"`
	SiteLinks   []SiteLink `json:"siteLinks,omitempty"`
	Official    bool       `json:"official,omitempty"`
	Snippet     string     `json:"snippet"`
	PublishedAt string     `json:"publishedAt,omitempty"`
	ImageURL    string     `json:"imageUrl,omitempty"`
}

type SearchModel struct {
	Extensions      []SearchExtension `json:"extensions,omitempty"`
	Sponsored       []Sponsored       `json:"sponsored,omitempty"`
	SearchID        string            `json:"searchId,omitempty"`
	Query           string            `json:"query"`
	HighlightTerms  []string          `json:"highlightTerms,omitempty"`
	Results         []SearchResult    `json:"results"`
	RelatedSearches []string          `json:"relatedSearches,omitempty"`
	Recommendations []SearchResult    `json:"recommendations,omitempty"`
	Total           int64             `json:"total"`
	Page            int               `json:"page"`
	PageSize        int               `json:"pageSize"`
	HasMore         bool              `json:"hasMore"`
	ResponseTime    int64             `json:"responseTime"`
}

type SiteListInp struct {
	form.PageReq
	Keyword string `json:"keyword"`
	Status  int    `json:"status"`
}

type SiteEditInp struct {
	ID                int64       `json:"id"`
	Name              string      `json:"name"`
	StartURL          string      `json:"startUrl"`
	LogoURL           *string     `json:"logoUrl"`
	SiteLinks         *[]SiteLink `json:"siteLinks"`
	AllowedHosts      []string    `json:"allowedHosts"`
	IncludePatterns   []string    `json:"includePatterns"`
	ExcludePatterns   []string    `json:"excludePatterns"`
	Status            int         `json:"status"`
	MaxPages          int         `json:"maxPages"`
	MaxDepth          int         `json:"maxDepth"`
	RequestIntervalMS int         `json:"requestIntervalMs"`
	QPWeight          *float64    `json:"qpWeight"`
}

func (in *SiteEditInp) Filter(ctx context.Context) error {
	if strings.TrimSpace(in.Name) == "" || len([]rune(in.Name)) > 120 {
		return gerror.New("站点名称不能为空且不能超过120个字符")
	}
	if in.LogoURL != nil && len(*in.LogoURL) > 2048 {
		return gerror.New("站点 Logo 地址不能超过2048字节")
	}
	if in.LogoURL != nil {
		logoURL := strings.TrimSpace(*in.LogoURL)
		if logoURL == "" {
			in.LogoURL = &logoURL
		} else {
			logo, err := url.Parse(logoURL)
			if err != nil || (logo.Scheme != "http" && logo.Scheme != "https") || logo.Hostname() == "" || logo.User != nil {
				return gerror.New("站点 Logo 必须使用有效的 HTTP 或 HTTPS 图片地址")
			}
			in.LogoURL = &logoURL
		}
	}
	if in.Status != 1 && in.Status != 2 {
		return gerror.New("站点状态不正确")
	}
	if in.MaxPages < 1 || in.MaxPages > 5000 {
		return gerror.New("单次抓取页面数必须在1到5000之间")
	}
	if in.MaxDepth < 0 || in.MaxDepth > 8 {
		return gerror.New("抓取深度必须在0到8之间")
	}
	if in.RequestIntervalMS < 250 || in.RequestIntervalMS > 30000 {
		return gerror.New("站点抓取间隔必须在250到30000毫秒之间")
	}
	if in.QPWeight != nil {
		weight := *in.QPWeight
		if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0.1 || weight > 10 || math.Abs(weight-math.Round(weight*100)/100) > 1e-8 {
			return gerror.New("QP 权重必须在0.1到10之间，最多保留2位小数")
		}
	}
	if err := ValidateURLPatterns(in.IncludePatterns); err != nil {
		return err
	}
	if err := ValidateURLPatterns(in.ExcludePatterns); err != nil {
		return err
	}
	if in.SiteLinks != nil {
		links, err := validateSiteLinks(*in.SiteLinks)
		if err != nil {
			return err
		}
		in.SiteLinks = &links
	}
	return nil
}

func ValidateURLPatterns(patterns []string) error {
	if len(patterns) > 50 {
		return gerror.New("每类 URL 规则最多50条")
	}
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		_, err := url.PathUnescape(pattern)
		if err != nil || len(pattern) > 300 || !strings.HasPrefix(pattern, "/") || strings.HasPrefix(pattern, "//") ||
			strings.ContainsAny(pattern, `\#`) || strings.IndexFunc(pattern, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 ||
			strings.Count(pattern, "*") > 3 || strings.Contains(strings.TrimSuffix(pattern, "$"), "$") {
			return gerror.New("URL 规则必须以 / 开头，长度不超过300，且仅支持 * 通配符和末尾 $")
		}
	}
	return nil
}

type SiteDeleteInp struct {
	IDs []int64 `json:"ids" v:"required|min-length:1|max-length:100#请选择搜索站点|删除站点数量不能超过100"`
}

func (in *SiteDeleteInp) Filter(ctx context.Context) error {
	if len(in.IDs) == 0 || len(in.IDs) > 100 {
		return gerror.New("请选择1到100个搜索站点")
	}
	for _, id := range in.IDs {
		if id <= 0 {
			return gerror.New("站点ID无效")
		}
	}
	return nil
}

type SiteCrawlInp struct {
	SiteID int64 `json:"siteId" v:"required|min:1#站点ID不能为空|站点ID无效"`
}
type SiteAccessCheckInp struct {
	SiteID int64  `json:"siteId" v:"required|min:1#站点ID不能为空|站点ID无效"`
	URL    string `json:"url" v:"required|url#URL不能为空|URL 格式无效"`
}
type SiteAccessCheckModel struct {
	AllowedByConfig bool      `json:"allowedByConfig"`
	Accessible      bool      `json:"accessible"`
	Status          int       `json:"status"`
	Reason          string    `json:"reason"`
	FinalURL        string    `json:"finalUrl"`
	Title           string    `json:"title"`
	CheckedAt       time.Time `json:"checkedAt"`
}
type JobListInp struct {
	form.PageReq
	SiteID int64 `json:"siteId"`
}
type FrontierListInp struct {
	form.PageReq
	JobID  int64 `json:"jobId"`
	SiteID int64 `json:"siteId"`
}
type FrontierImageListInp struct {
	FrontierListInp
	ImageBucket string `json:"imageBucket"`
}
type FrontierModel struct {
	ID               int64             `json:"id"`
	JobID            int64             `json:"jobId"`
	SiteID           int64             `json:"siteId"`
	URL              string            `json:"url"`
	Status           int               `json:"status"`
	Attempts         int               `json:"attempts"`
	LastError        string            `json:"lastError"`
	Title            string            `json:"title"`
	ImageStats       *CrawlImageCounts `json:"imageStats" orm:"-"`
	ImagePolicyError bool              `json:"imagePolicyError" orm:"image_policy_error"`
	ImageCandidates  *int64            `json:"-" orm:"image_candidates"`
	ImageInserted    int64             `json:"-" orm:"image_inserted"`
	ImageDuplicates  int64             `json:"-" orm:"image_duplicates"`
	ImageFiltered    int64             `json:"-" orm:"image_filtered"`
	ImageScope       int64             `json:"-" orm:"image_scope_filtered"`
	ImageRobots      int64             `json:"-" orm:"image_robots_filtered"`
	ImageQuality     int64             `json:"-" orm:"image_quality_filtered"`
	ImageLimit       int64             `json:"-" orm:"image_limit_filtered"`
	ImageDirective   int64             `json:"-" orm:"image_directive_filtered"`
}

func (m *FrontierModel) SetImageStats() {
	if m.ImageCandidates == nil {
		return
	}
	m.ImageStats = &CrawlImageCounts{
		Candidates: *m.ImageCandidates, Inserted: m.ImageInserted, Duplicates: m.ImageDuplicates, Filtered: m.ImageFiltered,
		ScopeFiltered: m.ImageScope, RobotsFiltered: m.ImageRobots, QualityFiltered: m.ImageQuality,
		LimitFiltered: m.ImageLimit, DirectiveFiltered: m.ImageDirective,
	}
}

type FrontierStatsModel struct {
	SiteID   int64 `json:"siteId"`
	Pending  int   `json:"pending"`
	Leased   int   `json:"leased"`
	Done     int   `json:"done"`
	Excluded int   `json:"excluded"`
	Retry    int   `json:"retry"`
	Failed   int   `json:"failed"`
}
type CleanupInp struct {
	SiteID    int64  `json:"siteId"`
	RulesHash string `json:"rulesHash"`
}
type CleanupPreviewModel struct {
	SiteID    int64    `json:"siteId"`
	RulesHash string   `json:"rulesHash"`
	Count     int      `json:"count"`
	HasMore   bool     `json:"hasMore"`
	URLs      []string `json:"urls"`
}
type PageResult[T any] struct {
	List     []T `json:"list"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type SiteModel struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	StartURL          string     `json:"startUrl"`
	LogoURL           string     `json:"logoUrl"`
	SiteLinks         []SiteLink `json:"siteLinks"`
	AllowedHosts      []string   `json:"allowedHosts"`
	IncludePatterns   []string   `json:"includePatterns"`
	ExcludePatterns   []string   `json:"excludePatterns"`
	Status            int        `json:"status"`
	MaxPages          int        `json:"maxPages"`
	MaxDepth          int        `json:"maxDepth"`
	RequestIntervalMS int        `json:"requestIntervalMs"`
	QPWeight          float64    `json:"qpWeight"`
	LastCrawledAt     any        `json:"lastCrawledAt"`
	LastError         string     `json:"lastError"`
}
type JobModel struct {
	ID             int64  `json:"id"`
	SiteID         int64  `json:"siteId"`
	Status         string `json:"status"`
	ProcessedCount int    `json:"processedCount"`
	IndexedCount   int    `json:"indexedCount"`
	FailedCount    int    `json:"failedCount"`
	LastError      string `json:"lastError"`
	CreatedAt      any    `json:"createdAt"`
	FinishedAt     any    `json:"finishedAt"`
}
type EmptyModel struct{}
