package sys

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/idna"
	"hotgo/addons/webSearch/crawler"
	"hotgo/addons/webSearch/model/input/sysin"
)

type searchSite struct {
	ID           int64  `orm:"id"`
	StartURL     string `orm:"start_url"`
	AllowedHosts string `orm:"allowed_hosts"`
}

func searchAllowedHosts(startURL, encoded string) map[string]bool {
	var allowed []string
	if json.Unmarshal([]byte(encoded), &allowed) != nil {
		allowed = strings.Split(encoded, ",")
	}
	if host, err := hostFromURL(startURL); err == nil {
		allowed = append(allowed, host)
	}
	hosts := make(map[string]bool, len(allowed))
	for _, raw := range allowed {
		host, err := idna.Lookup.ToASCII(strings.TrimSuffix(strings.TrimSpace(raw), "."))
		if err == nil && host != "" {
			hosts[strings.ToLower(host)] = true
		}
	}
	return hosts
}

func loadSearchSites(ctx context.Context, filter string) ([]searchSite, error) {
	host := strings.TrimSuffix(strings.TrimSpace(filter), ".")
	if filter != "" {
		if host == "" || strings.ContainsAny(host, ":/@?#") {
			return nil, gerror.New("站点筛选必须使用主机名")
		}
		var err error
		host, err = idna.Lookup.ToASCII(host)
		if err != nil {
			return nil, gerror.New("站点筛选主机名无效")
		}
		host = strings.ToLower(host)
	}
	var sites []searchSite
	if err := g.DB().Model(siteTable).Ctx(ctx).Where("status", 1).WhereNull("deleted_at").Fields("id,start_url,allowed_hosts").Scan(&sites); err != nil {
		return nil, gerror.Wrap(err, "读取已启用搜索站点失败")
	}
	if filter == "" {
		return sites, nil
	}
	matched := make([]searchSite, 0, len(sites))
	for _, site := range sites {
		if searchAllowedHosts(site.StartURL, site.AllowedHosts)[host] {
			matched = append(matched, site)
		}
	}
	return matched, nil
}

// searchImageURL applies the crawler's URL checks without fetching the image.
func searchImageURL(raw string, hosts map[string]bool) string {
	normalized, err := crawler.Normalize(raw, "")
	if err != nil || !strings.HasPrefix(normalized, "https://") || !hosts[crawler.Host(normalized)] {
		return ""
	}
	return normalized
}

func imageCandidateWhere(plan searchPlan) (string, []any) {
	const match = "(LOCATE(LOWER(?), LOWER(i.description)) > 0 OR LOCATE(LOWER(?), LOWER(i.alt_text)) > 0 OR LOCATE(LOWER(?), LOWER(i.title)) > 0 OR LOCATE(LOWER(?), LOWER(d.title)) > 0)"
	args := []any{plan.Phrase, plan.Phrase, plan.Phrase, plan.Phrase}
	if len(plan.Terms) == 0 {
		return match, args
	}
	parts := make([]string, 0, len(plan.Terms))
	for _, term := range plan.Terms {
		parts = append(parts, "("+match+" + 0)")
		args = append(args, term, term, term, term)
	}
	return "(" + match + " OR (" + strings.Join(parts, " + ") + " >= ?))", append(args, plan.MinTermMatches)
}

func imageScoreExpression(plan searchPlan) (string, []any) {
	parts := []string{
		"CASE WHEN LOWER(i.description) = LOWER(?) THEN 1000 ELSE 0 END",
		"CASE WHEN LOWER(i.alt_text) = LOWER(?) THEN 800 ELSE 0 END",
		"CASE WHEN LOCATE(LOWER(?), LOWER(i.description)) > 0 THEN 600 ELSE 0 END",
		"CASE WHEN LOCATE(LOWER(?), LOWER(i.alt_text)) > 0 THEN 600 ELSE 0 END",
		"CASE WHEN LOCATE(LOWER(?), LOWER(i.title)) > 0 THEN 400 ELSE 0 END",
		"CASE WHEN LOCATE(LOWER(?), LOWER(d.title)) > 0 THEN 200 ELSE 0 END",
	}
	args := []any{plan.Phrase, plan.Phrase, plan.Phrase, plan.Phrase, plan.Phrase, plan.Phrase}
	for _, term := range plan.Terms {
		parts = append(parts,
			"CASE WHEN LOCATE(LOWER(?), LOWER(i.description)) > 0 THEN 20 ELSE 0 END",
			"CASE WHEN LOCATE(LOWER(?), LOWER(i.alt_text)) > 0 THEN 20 ELSE 0 END",
			"CASE WHEN LOCATE(LOWER(?), LOWER(i.title)) > 0 THEN 12 ELSE 0 END",
			"CASE WHEN LOCATE(LOWER(?), LOWER(d.title)) > 0 THEN 4 ELSE 0 END")
		args = append(args, term, term, term, term)
	}
	return "(" + strings.Join(parts, " + ") + ")", args
}

func imageSearchSQL(plan searchPlan, siteIDs []int64, cutoff time.Time) (string, []any) {
	where, matchArgs := imageCandidateWhere(plan)
	score, scoreArgs := imageScoreExpression(plan)
	placeholders := strings.Repeat("?,", len(siteIDs)-1) + "?"
	query := "SELECT d.id,i.sort,d.site_id,i.image_url,i.description,i.alt_text,i.title,i.width,i.height,d.title,d.url,s.name,s.start_url,s.allowed_hosts " +
		"FROM `" + documentImageTable + "` AS i " +
		"INNER JOIN `" + documentTable + "` AS d ON d.id=i.document_id " +
		"INNER JOIN `" + siteTable + "` AS s ON s.id=d.site_id " +
		"WHERE d.site_id IN (" + placeholders + ") AND d.status=1 AND s.status=1 AND s.deleted_at IS NULL AND " + where
	args := make([]any, 0, len(siteIDs)+len(matchArgs)+len(scoreArgs)+1)
	for _, id := range siteIDs {
		args = append(args, id)
	}
	args = append(args, matchArgs...)
	if !cutoff.IsZero() {
		query += " AND d.fetched_at >= ?"
		args = append(args, cutoff)
	}
	query += " ORDER BY " + score + " * s.qp_weight DESC,d.fetched_at DESC,d.id ASC,i.sort ASC"
	return query, append(args, scoreArgs...)
}

type imageSearchRow struct {
	DocumentID  int64
	Sort        int
	SiteID      int64
	ImageURL    string
	Description string
	AltText     string
	Title       string
	Width       int
	Height      int
	SourceTitle string
	SourceURL   string
	SiteName    string
}

type imageResultSet struct {
	seen    map[[32]byte]bool
	offset  int64
	limit   int
	total   int64
	results []sysin.ImageResult
}

func (set *imageResultSet) add(row imageSearchRow, hosts map[string]bool) {
	imageURL := searchImageURL(row.ImageURL, hosts)
	if imageURL == "" {
		return
	}
	// Recompute from the normalized URL so legacy fragments/default ports also deduplicate.
	hash := sha256.Sum256([]byte(imageURL))
	if set.seen[hash] {
		return
	}
	set.seen[hash] = true
	set.total++
	if set.total <= set.offset || len(set.results) >= set.limit {
		return
	}
	description := strings.TrimSpace(row.Description)
	if description == "" {
		description = strings.TrimSpace(row.AltText)
	}
	if description == "" {
		description = strings.TrimSpace(row.Title)
	}
	set.results = append(set.results, sysin.ImageResult{
		ID: fmt.Sprintf("%d-%d", row.DocumentID, row.Sort), ImageURL: imageURL,
		Description: description, AltText: row.AltText, Width: row.Width, Height: row.Height,
		SourceTitle: row.SourceTitle, SourceURL: row.SourceURL, SiteName: row.SiteName,
	})
}

func (s *sSysSearch) Images(ctx context.Context, in *sysin.SearchInp) (*sysin.ImageSearchModel, error) {
	if in == nil {
		return nil, gerror.New("搜索参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	_, blocked, err := searchTermSettings(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkSearchQuery(in.Query, blocked); err != nil {
		return nil, err
	}
	started := time.Now()
	result := &sysin.ImageSearchModel{Query: in.Query, Results: []sysin.ImageResult{}, Page: in.Page, PageSize: in.PageSize}
	sites, err := loadSearchSites(ctx, in.Site)
	if err != nil {
		return nil, err
	}
	if len(sites) == 0 {
		result.ResponseTime = time.Since(started).Milliseconds()
		return result, nil
	}
	siteIDs := make([]int64, 0, len(sites))
	for _, site := range sites {
		siteIDs = append(siteIDs, site.ID)
	}
	query, args := imageSearchSQL(buildSearchPlan(in.Query), siteIDs, periodStart(in.Period))
	// Exact totals need a pass over all matching candidates. Bound the time a broad
	// query can hold a connection rather than returning a silently truncated count.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	link, err := g.DB().GetCore().GetLink(ctx, false, "")
	if err != nil {
		return nil, gerror.Wrap(err, "连接图片索引失败")
	}
	rows, err := link.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, gerror.Wrap(err, "查询图片结果失败")
	}
	defer rows.Close()
	set := imageResultSet{seen: make(map[[32]byte]bool), offset: int64((in.Page - 1) * in.PageSize), limit: in.PageSize, results: result.Results}
	allowed := make(map[int64]map[string]bool, len(sites))
	// Stream ranked candidates once. Host validation precedes URL deduplication and
	// pagination, and the same snapshot supplies the exact total and the selected page.
	for rows.Next() {
		var row imageSearchRow
		var startURL, allowedHosts string
		if err := rows.Scan(&row.DocumentID, &row.Sort, &row.SiteID, &row.ImageURL, &row.Description, &row.AltText, &row.Title,
			&row.Width, &row.Height, &row.SourceTitle, &row.SourceURL, &row.SiteName, &startURL, &allowedHosts); err != nil {
			return nil, gerror.Wrap(err, "读取图片结果失败")
		}
		hosts, ok := allowed[row.SiteID]
		if !ok {
			hosts = searchAllowedHosts(startURL, allowedHosts)
			allowed[row.SiteID] = hosts
		}
		set.add(row, hosts)
	}
	if err := rows.Err(); err != nil {
		return nil, gerror.Wrap(err, "读取图片结果失败")
	}
	result.Results, result.Total = set.results, set.total
	result.HasMore = in.Page < 100 && int64(in.Page*in.PageSize) < set.total
	result.ResponseTime = time.Since(started).Milliseconds()
	return result, nil
}
