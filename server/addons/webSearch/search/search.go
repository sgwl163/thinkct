// Package search 仅查询和维护当前插件的自有网页索引。
package search

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

type IndexStore interface {
	Ensure(context.Context) error
	Index(context.Context, []Document) error
	Delete(context.Context, []string) error
	Search(context.Context, Query) (*Response, error)
}

type Document struct {
	ID          string     `json:"id"`
	SiteID      int64      `json:"site_id"`
	SiteName    string     `json:"site_name"`
	Host        string     `json:"host"`
	URL         string     `json:"url"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Snippet     string     `json:"snippet"`
	Language    string     `json:"language"`
	Weight      int        `json:"weight"`
	FetchedAt   time.Time  `json:"fetched_at"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
}

type Query struct {
	Query          string
	Page, PageSize int
	Site, Period   string
	SiteIDs        []int64 `json:"-"` // 仅由服务端从启用站点中取得。
}

type Result struct {
	ID          string     `json:"id"`
	URL         string     `json:"url"`
	Title       string     `json:"title"`
	SiteName    string     `json:"siteName"`
	Snippet     string     `json:"snippet"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
}

type Response struct {
	Query        string   `json:"query"`
	Results      []Result `json:"results"`
	Page         int      `json:"page"`
	PageSize     int      `json:"pageSize"`
	Total        int64    `json:"total"`
	HasMore      bool     `json:"hasMore"`
	ResponseTime int64    `json:"responseTime"` // 毫秒
}

var periods = map[string]string{"hour": "now-1h", "day": "now-1d", "week": "now-1w", "month": "now-1M", "year": "now-1y"}

func normalizeHost(host string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
}

func (q Query) requestBody() object {
	filters := []object{{"terms": object{"site_id": q.SiteIDs}}}
	if q.Site != "" {
		filters = append(filters, object{"term": object{"host": normalizeHost(q.Site)}})
	}
	if q.Period != "" {
		filters = append(filters, object{"range": object{"published_at": object{"gte": periods[q.Period], "lte": "now"}}})
	}
	match := object{"multi_match": object{"query": q.Query, "fields": []string{"title^4", "snippet^2", "content"}}}
	// 标题优先，站点权重取对数，避免高权重站点覆盖强相关结果。
	score := object{
		"query": object{"bool": object{"must": match, "filter": filters}},
		"functions": []object{
			{"field_value_factor": object{"field": "weight", "modifier": "log1p", "missing": 1}, "weight": 0.25},
			{"gauss": object{"fetched_at": object{"origin": "now", "scale": "90d"}}, "weight": 0.25},
		},
		"score_mode": "sum", "boost_mode": "sum",
	}
	return object{
		"from": (q.Page - 1) * q.PageSize, "size": q.PageSize, "track_total_hits": true,
		"_source": []string{"title", "url", "site_name", "snippet", "published_at"},
		"query":   object{"function_score": score},
		"sort":    []object{{"_score": "desc"}, {"fetched_at": "desc"}, {"id": "asc"}},
	}
}

func (o *OpenSearch) Search(ctx context.Context, q Query) (*Response, error) {
	start := time.Now()
	q.Query = strings.TrimSpace(q.Query)
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 10
	}
	if q.Query == "" || utf8.RuneCountInString(q.Query) > 200 || q.Page < 1 || q.Page > 100 || q.PageSize < 1 || q.PageSize > 20 || len(q.Site) > 253 || (q.Period != "" && periods[q.Period] == "") {
		return nil, errors.New("搜索条件不正确")
	}
	res := &Response{Query: q.Query, Page: q.Page, PageSize: q.PageSize, Results: []Result{}}
	if len(q.SiteIDs) == 0 {
		return res, nil
	}
	var data struct {
		TimedOut *bool `json:"timed_out"`
		Shards   struct {
			Failed *int `json:"failed"`
		} `json:"_shards"`
		Hits struct {
			Total struct {
				Value    *int64 `json:"value"`
				Relation string `json:"relation"`
			} `json:"total"`
			Hits []struct {
				ID     string   `json:"_id"`
				Source Document `json:"_source"`
			} `json:"hits"`
		}
	}
	q.Site = normalizeHost(q.Site)
	if err := o.jsonRequest(ctx, http.MethodPost, "/"+url.PathEscape(o.alias)+"/_search?allow_partial_search_results=false", q.requestBody(), &data, http.StatusOK); err != nil {
		return nil, err
	}
	if data.TimedOut == nil || *data.TimedOut || data.Shards.Failed == nil || *data.Shards.Failed != 0 || data.Hits.Total.Value == nil || *data.Hits.Total.Value < 0 || data.Hits.Total.Relation != "eq" || data.Hits.Hits == nil || len(data.Hits.Hits) > q.PageSize {
		return nil, errors.New("搜索索引返回的结果不完整")
	}
	for _, hit := range data.Hits.Hits {
		d := hit.Source
		res.Results = append(res.Results, Result{ID: hit.ID, SiteName: d.SiteName, URL: d.URL, Title: d.Title, Snippet: d.Snippet, PublishedAt: d.PublishedAt})
	}
	res.Total = *data.Hits.Total.Value
	res.HasMore = q.Page < 100 && int64(q.Page*q.PageSize) < res.Total
	res.ResponseTime = time.Since(start).Milliseconds()
	return res, nil
}
