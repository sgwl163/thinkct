package sys

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/idna"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/addons/webSearch/crawler"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
	"hotgo/utility/simple"
)

const (
	siteTable            = "hg_websearch_site"
	jobTable             = "hg_websearch_crawl_job"
	frontierTable        = "hg_websearch_frontier"
	documentTable        = "hg_websearch_document"
	documentContentTable = "hg_websearch_document_content"
	documentImageTable   = "hg_websearch_document_image"
)

type sSysSearch struct{}
type sSysSite struct{}
type sSysJob struct{}

type siteLinkRow struct {
	SiteID int64  `orm:"site_id"`
	Title  string `orm:"title"`
	URL    string `orm:"url"`
	Sort   int    `orm:"sort"`
	Status int    `orm:"status"`
}

func loadSiteLinks(ctx context.Context, siteIDs []int64) (map[int64][]sysin.SiteLink, error) {
	linksBySite := make(map[int64][]sysin.SiteLink, len(siteIDs))
	if len(siteIDs) == 0 {
		return linksBySite, nil
	}
	var rows []siteLinkRow
	if err := g.DB().Model("hg_websearch_site_link").Ctx(ctx).WhereIn("site_id", siteIDs).Where("status", 1).OrderAsc("sort,id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取搜索站点子链接失败")
	}
	for _, row := range rows {
		linksBySite[row.SiteID] = append(linksBySite[row.SiteID], sysin.SiteLink{Title: row.Title, URL: row.URL, Sort: row.Sort, Status: row.Status})
	}
	return linksBySite, nil
}

func isSiteHomepage(rawURL, startURL string) bool {
	normalizedURL, err := crawler.Normalize(rawURL, "")
	if err != nil {
		return false
	}
	normalizedStart, err := crawler.Normalize(startURL, "")
	return err == nil && normalizedURL == normalizedStart
}

// siteLinkHomepageOnly 只把站点子链接挂到该站点配置的起始页面，避免新闻、论坛等详情页重复显示。
func siteLinkHomepageOnly(rawURL, startURL string, links []sysin.SiteLink) []sysin.SiteLink {
	if len(links) == 0 || !isSiteHomepage(rawURL, startURL) {
		return nil
	}
	return links
}

func init() {
	service.RegisterSysSearch(&sSysSearch{})
	service.RegisterSysSite(&sSysSite{})
	service.RegisterSysJob(&sSysJob{})
}

func (s *sSysSearch) Search(ctx context.Context, in *sysin.SearchInp) (*sysin.SearchModel, error) {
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
	result, err := searchOrganic(ctx, in, blocked)
	if err != nil {
		return nil, err
	}
	attachExtensions(ctx, in, result)
	return result, nil
}

// 零结果也可以展示扩展，扩展失败不影响自然结果或广告统计。
func attachExtensions(ctx context.Context, in *sysin.SearchInp, result *sysin.SearchModel) {
	if in.Page != 1 {
		return
	}
	extensions, err := service.SysExtension().Match(ctx, in)
	if err != nil {
		g.Log().Warningf(ctx, "webSearch 搜索扩展不可用，已跳过：%v", err)
		return
	}
	result.Extensions = extensions
}

func searchOrganic(ctx context.Context, in *sysin.SearchInp, blocked []string) (*sysin.SearchModel, error) {
	plan := buildSearchPlan(in.Query)
	sites, err := loadSearchSites(ctx, in.Site)
	if err != nil {
		return nil, err
	}
	if len(sites) == 0 {
		return &sysin.SearchModel{Query: in.Query, HighlightTerms: plan.HighlightTerms(), Results: []sysin.SearchResult{}, Page: in.Page, PageSize: in.PageSize}, nil
	}
	siteIDs := make([]int64, 0, len(sites))
	for _, site := range sites {
		siteIDs = append(siteIDs, site.ID)
	}
	start := time.Now()
	periodCutoff := periodStart(in.Period)
	mod := g.DB().Model(documentTable+" d").Ctx(ctx).
		LeftJoin(documentContentTable+" c", "c.document_id=d.id").
		LeftJoin(siteTable+" s", "s.id=d.site_id").
		WhereIn("d.site_id", siteIDs).
		Where("d.status", 1).
		Where("s.status", 1).
		WhereNull("s.deleted_at")
	candidateWhere, matchArgs := searchCandidateWhere(plan)
	mod = mod.Where(candidateWhere, matchArgs...)
	if !periodCutoff.IsZero() {
		mod = mod.Where("d.fetched_at >= ?", periodCutoff)
	}
	total, err := mod.Clone().Count()
	if err != nil {
		return nil, gerror.Wrap(err, "统计搜索结果失败")
	}
	var resultRows []struct {
		ID           int64       `orm:"id"`
		SiteID       int64       `orm:"site_id"`
		URL          string      `orm:"url"`
		Title        string      `orm:"title"`
		SiteName     string      `orm:"site_name"`
		SiteLogoURL  string      `orm:"site_logo_url"`
		Snippet      string      `orm:"snippet"`
		ImageURL     string      `orm:"image_url"`
		StartURL     string      `orm:"start_url"`
		AllowedHosts string      `orm:"allowed_hosts"`
		PublishedAt  *gtime.Time `orm:"published_at"`
	}
	scoreExpr, scoreArgs := searchScoreExpression(plan)
	fields := "d.id,d.site_id,d.url,d.title,s.name AS site_name,s.logo_url AS site_logo_url,d.snippet,i.image_url,s.start_url,s.allowed_hosts,d.published_at"
	// 查询时使用站点权重，调整排序无需重新抓取已收录的页面。
	sql := "SELECT " + fields + ", (" + scoreExpr + ") * s.qp_weight AS relevance_score " +
		"FROM `" + documentTable + "` AS d " +
		"LEFT JOIN `" + documentContentTable + "` AS c ON c.document_id=d.id " +
		"LEFT JOIN `" + documentImageTable + "` AS i ON i.document_id=d.id AND i.sort=0 " +
		"LEFT JOIN `" + siteTable + "` AS s ON s.id=d.site_id " +
		"WHERE d.site_id IN (?) AND d.status=1 AND s.status=1 AND s.deleted_at IS NULL AND " + candidateWhere
	args := append([]any{}, scoreArgs...)
	args = append(args, siteIDs)
	args = append(args, matchArgs...)
	if !periodCutoff.IsZero() {
		sql += " AND d.fetched_at >= ?"
		args = append(args, periodCutoff)
	}
	sql += " ORDER BY relevance_score DESC, d.fetched_at DESC, d.id ASC LIMIT ? OFFSET ?"
	args = append(args, in.PageSize+recommendationLimit, (in.Page-1)*in.PageSize)
	if err = g.DB().GetScan(ctx, &resultRows, sql, args...); err != nil {
		return nil, gerror.Wrap(err, "查询搜索结果失败")
	}
	officialHosts, err := activeOfficialHosts(ctx)
	if err != nil {
		return nil, gerror.Wrap(err, "读取官网认证状态失败")
	}
	siteIDList := make([]int64, 0, len(resultRows))
	seenSiteIDs := make(map[int64]bool, len(resultRows))
	for _, row := range resultRows {
		if !seenSiteIDs[row.SiteID] {
			seenSiteIDs[row.SiteID] = true
			siteIDList = append(siteIDList, row.SiteID)
		}
	}
	linksBySite, err := loadSiteLinks(ctx, siteIDList)
	if err != nil {
		return nil, err
	}
	results := make([]sysin.SearchResult, 0, len(resultRows))
	for _, row := range resultRows {
		official := false
		if resultURL, parseErr := url.Parse(row.URL); parseErr == nil && (resultURL.Scheme == "http" || resultURL.Scheme == "https") && resultURL.User == nil {
			if host, hostErr := idna.Lookup.ToASCII(strings.TrimSuffix(resultURL.Hostname(), ".")); hostErr == nil {
				official = officialHosts[strings.ToLower(host)] && isSiteHomepage(row.URL, row.StartURL)
			}
		}
		result := sysin.SearchResult{ID: fmt.Sprint(row.ID), URL: row.URL, Title: row.Title, SiteName: row.SiteName, SiteLogoURL: row.SiteLogoURL, SiteLinks: siteLinkHomepageOnly(row.URL, row.StartURL, linksBySite[row.SiteID]), Official: official, Snippet: row.Snippet}
		if row.ImageURL != "" {
			result.ImageURL = searchImageURL(row.ImageURL, searchAllowedHosts(row.StartURL, row.AllowedHosts))
		}
		if row.PublishedAt != nil {
			result.PublishedAt = row.PublishedAt.UTC().Format(time.RFC3339)
		}
		results = append(results, result)
	}
	main, recommendations := splitResults(results, in.PageSize)
	return &sysin.SearchModel{
		Query: in.Query, HighlightTerms: plan.HighlightTerms(), Results: main,
		RelatedSearches: allowedSearchTerms(relatedSearches(plan.Phrase, results), blocked), Recommendations: recommendations,
		Total: int64(total), Page: in.Page, PageSize: in.PageSize,
		HasMore: in.Page < 100 && in.Page*in.PageSize < total, ResponseTime: time.Since(start).Milliseconds(),
	}, nil
}

func periodStart(period string) time.Time {
	switch period {
	case "hour":
		return time.Now().Add(-time.Hour)
	case "day":
		return time.Now().Add(-24 * time.Hour)
	case "week":
		return time.Now().Add(-7 * 24 * time.Hour)
	case "month":
		return time.Now().AddDate(0, -1, 0)
	case "year":
		return time.Now().AddDate(-1, 0, 0)
	default:
		return time.Time{}
	}
}

func normalizePatterns(patterns []string) []string {
	out := make([]string, 0, len(patterns))
	seen := make(map[string]bool, len(patterns))
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern != "" && !seen[pattern] {
			seen[pattern] = true
			out = append(out, pattern)
		}
	}
	return out
}

func hostFromURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", gerror.New("起始地址必须是有效的 HTTP 或 HTTPS URL")
	}
	host, err := idna.Lookup.ToASCII(strings.TrimSuffix(u.Hostname(), "."))
	if err != nil || host == "" {
		return "", gerror.New("起始地址主机名无效")
	}
	return strings.ToLower(host), nil
}
func normalizeHosts(start string, input []string) ([]string, error) {
	startHost, err := hostFromURL(start)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{startHost: true}
	for _, h := range input {
		h = strings.TrimSuffix(strings.TrimSpace(h), ".")
		if h == "" || strings.ContainsAny(h, "/:@?#") {
			return nil, gerror.New("允许主机名格式不正确")
		}
		h, err = idna.Lookup.ToASCII(h)
		if err != nil || h == "" {
			return nil, gerror.New("允许主机名格式不正确")
		}
		set[strings.ToLower(h)] = true
	}
	out := make([]string, 0, len(set))
	for h := range set {
		out = append(out, h)
	}
	return out, nil
}

func (s *sSysSite) List(ctx context.Context, in *sysin.SiteListInp) ([]*sysin.SiteModel, int, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 {
		in.PerPage = 10
	}
	if in.PerPage > 100 {
		in.PerPage = 100
	}
	mod := g.DB().Model(siteTable).Ctx(ctx).WhereNull("deleted_at")
	if in.Keyword != "" {
		keyword := "%" + strings.TrimSpace(in.Keyword) + "%"
		mod = mod.Where("(name LIKE ? OR start_url LIKE ?)", keyword, keyword)
	}
	if in.Status == 1 || in.Status == 2 {
		mod = mod.Where("status", in.Status)
	}
	total, err := mod.Clone().Count()
	if err != nil {
		return nil, 0, gerror.Wrap(err, "统计搜索站点失败")
	}
	var rows []struct {
		ID                int64       `orm:"id"`
		Name              string      `orm:"name"`
		StartURL          string      `orm:"start_url"`
		AllowedHosts      string      `orm:"allowed_hosts"`
		LogoURL           string      `orm:"logo_url"`
		IncludePatterns   string      `orm:"include_patterns"`
		ExcludePatterns   string      `orm:"exclude_patterns"`
		Status            int         `orm:"status"`
		MaxPages          int         `orm:"max_pages"`
		MaxDepth          int         `orm:"max_depth"`
		RequestIntervalMS int         `orm:"request_interval_ms"`
		QPWeight          float64     `orm:"qp_weight"`
		LastCrawledAt     *gtime.Time `orm:"last_crawled_at"`
		LastError         string      `orm:"last_error"`
	}
	if err = mod.OrderDesc("id").Page(in.Page, in.PerPage).Scan(&rows); err != nil {
		return nil, 0, gerror.Wrap(err, "查询搜索站点失败")
	}
	siteIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		siteIDs = append(siteIDs, row.ID)
	}
	linksBySite, err := loadSiteLinksAll(ctx, siteIDs)
	if err != nil {
		return nil, 0, err
	}
	list := make([]*sysin.SiteModel, 0, len(rows))
	for _, r := range rows {
		var hosts []string
		if json.Unmarshal([]byte(r.AllowedHosts), &hosts) != nil {
			hosts = strings.Split(r.AllowedHosts, ",")
		}
		includes, excludes, err := decodePatterns(r.IncludePatterns, r.ExcludePatterns)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, &sysin.SiteModel{ID: r.ID, Name: r.Name, StartURL: r.StartURL, LogoURL: r.LogoURL, SiteLinks: linksBySite[r.ID], AllowedHosts: hosts, IncludePatterns: includes, ExcludePatterns: excludes, Status: r.Status, MaxPages: r.MaxPages, MaxDepth: r.MaxDepth, RequestIntervalMS: r.RequestIntervalMS, QPWeight: r.QPWeight, LastCrawledAt: r.LastCrawledAt, LastError: r.LastError})
	}
	return list, total, nil
}

func loadSiteLinksAll(ctx context.Context, siteIDs []int64) (map[int64][]sysin.SiteLink, error) {
	linksBySite := make(map[int64][]sysin.SiteLink, len(siteIDs))
	if len(siteIDs) == 0 {
		return linksBySite, nil
	}
	var rows []siteLinkRow
	if err := g.DB().Model("hg_websearch_site_link").Ctx(ctx).WhereIn("site_id", siteIDs).OrderAsc("sort,id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取搜索站点子链接失败")
	}
	for _, row := range rows {
		linksBySite[row.SiteID] = append(linksBySite[row.SiteID], sysin.SiteLink{Title: row.Title, URL: row.URL, Sort: row.Sort, Status: row.Status})
	}
	return linksBySite, nil
}

func (s *sSysSite) Edit(ctx context.Context, in *sysin.SiteEditInp) error {
	if err := in.Filter(ctx); err != nil {
		return err
	}
	hosts, err := normalizeHosts(in.StartURL, in.AllowedHosts)
	if err != nil {
		return err
	}
	encoded, _ := json.Marshal(hosts)
	includePatterns := normalizePatterns(in.IncludePatterns)
	excludePatterns := normalizePatterns(in.ExcludePatterns)
	if _, err = crawler.NewWithPatterns(hosts, 0, includePatterns, excludePatterns).ResolvePage(in.StartURL, ""); err != nil {
		return gerror.New("起始 URL 无效或不符合抓取规则，请检查包含和排除条件")
	}
	data := g.Map{"name": strings.TrimSpace(in.Name), "start_url": in.StartURL, "allowed_hosts": string(encoded), "status": in.Status, "max_pages": in.MaxPages, "max_depth": in.MaxDepth, "request_interval_ms": in.RequestIntervalMS}
	if in.LogoURL != nil {
		data["logo_url"] = *in.LogoURL
	}
	if in.QPWeight != nil {
		data["qp_weight"] = *in.QPWeight
	}
	// Older clients omit these fields. Only an explicit empty array clears a rule set.
	if in.ID == 0 || in.IncludePatterns != nil {
		value, _ := json.Marshal(includePatterns)
		data["include_patterns"] = string(value)
	}
	if in.ID == 0 || in.ExcludePatterns != nil {
		value, _ := json.Marshal(excludePatterns)
		data["exclude_patterns"] = string(value)
	}
	var siteID int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if in.ID > 0 {
			res, txErr := tx.Model(siteTable).Ctx(ctx).Where("id", in.ID).WhereNull("deleted_at").Data(data).Update()
			if txErr != nil {
				return gerror.Wrap(txErr, "更新搜索站点失败")
			}
			changed, txErr := res.RowsAffected()
			if txErr != nil {
				return txErr
			}
			if changed == 0 {
				var exists int
				txErr = tx.Model(siteTable).Ctx(ctx).Where("id", in.ID).WhereNull("deleted_at").Fields("id").Scan(&exists)
				if txErr != nil {
					return txErr
				}
				if exists == 0 {
					return gerror.New("搜索站点不存在")
				}
			}
			siteID = in.ID
		} else {
			var txErr error
			siteID, txErr = tx.Model(siteTable).Ctx(ctx).Data(data).InsertAndGetId()
			if txErr != nil {
				return gerror.Wrap(txErr, "新增搜索站点失败")
			}
		}
		if in.SiteLinks != nil {
			if _, txErr := tx.Model("hg_websearch_site_link").Ctx(ctx).Where("site_id", siteID).Delete(); txErr != nil {
				return gerror.Wrap(txErr, "清理搜索站点子链接失败")
			}
			for _, link := range *in.SiteLinks {
				if _, txErr := tx.Model("hg_websearch_site_link").Ctx(ctx).Data(g.Map{
					"site_id": siteID, "title": link.Title, "url": link.URL, "sort": link.Sort, "status": link.Status,
				}).Insert(); txErr != nil {
					return gerror.Wrap(txErr, "保存搜索站点子链接失败")
				}
			}
		}
		return nil
	})
	return err
}

func (s *sSysSite) Delete(ctx context.Context, in *sysin.SiteDeleteInp) error {
	if err := in.Filter(ctx); err != nil {
		return err
	}
	_, err := g.DB().Model(siteTable).Ctx(ctx).WhereIn("id", in.IDs).WhereNull("deleted_at").Data(g.Map{"status": 2, "deleted_at": gtime.Now()}).Update()
	if err != nil {
		return gerror.Wrap(err, "删除搜索站点失败")
	}
	return nil
}

func (s *sSysSite) StartCrawl(ctx context.Context, in *sysin.SiteCrawlInp) (int64, error) {
	if err := g.Validator().Data(in).Run(ctx); err != nil {
		return 0, err.Current()
	}
	var row siteConfig
	if err := g.DB().Model(siteTable).Ctx(ctx).Where("id", in.SiteID).Where("status", 1).WhereNull("deleted_at").Scan(&row); err != nil {
		return 0, gerror.Wrap(err, "读取搜索站点失败")
	}
	if row.ID == 0 {
		return 0, gerror.New("搜索站点不存在或已停用")
	}
	_, normalized, err := row.clientAndSeed()
	if err != nil {
		return 0, err
	}
	sum := sha256.Sum256([]byte(normalized))
	var id int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var insertErr error
		id, insertErr = tx.Model(jobTable).Ctx(ctx).Data(g.Map{"site_id": row.ID, "status": "queued", "image_stats_version": 1}).InsertAndGetId()
		if insertErr != nil {
			return gerror.Wrap(insertErr, "创建抓取任务失败")
		}
		if _, insertErr = tx.Model(frontierTable).Ctx(ctx).Data(g.Map{"job_id": id, "site_id": row.ID, "url": normalized, "url_hash": sum[:], "depth": 0, "status": frontierPending}).Insert(); insertErr != nil {
			return gerror.Wrap(insertErr, "创建起始抓取记录失败")
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	// The request only creates durable queue state; the runner continues in the background.
	backgroundCtx := context.WithoutCancel(ctx)
	simple.SafeGo(backgroundCtx, func(ctx context.Context) {
		if started, runErr := RunImmediateCrawlBatch(ctx, id); runErr != nil {
			g.Log().Warningf(ctx, "webSearch 立即抓取执行失败 job=%d err=%v", id, runErr)
		} else if !started {
			g.Log().Infof(ctx, "webSearch 立即抓取未获得 worker，等待定时任务接续 job=%d", id)
		}
	})
	return id, nil
}

func (s *sSysJob) List(ctx context.Context, in *sysin.JobListInp) ([]*sysin.JobModel, int, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 {
		in.PerPage = 10
	}
	if in.PerPage > 100 {
		in.PerPage = 100
	}
	mod := g.DB().Model(jobTable).Ctx(ctx)
	if in.SiteID > 0 {
		mod = mod.Where("site_id", in.SiteID)
	}
	total, err := mod.Clone().Count()
	if err != nil {
		return nil, 0, gerror.Wrap(err, "统计抓取任务失败")
	}
	var rows []sysin.JobModel
	if err = mod.OrderDesc("id").Page(in.Page, in.PerPage).Scan(&rows); err != nil {
		return nil, 0, gerror.Wrap(err, "查询抓取任务失败")
	}
	return ptrJobs(rows), total, nil
}
func (s *sSysJob) URLs(ctx context.Context, in *sysin.FrontierImageListInp) ([]*sysin.FrontierModel, int, error) {
	if err := in.Filter(ctx); err != nil {
		return nil, 0, err
	}
	if in.JobID > 0 && in.SiteID > 0 {
		matches, err := g.DB().Model(jobTable).Ctx(ctx).Where("id", in.JobID).Where("site_id", in.SiteID).Count()
		if err != nil {
			return nil, 0, err
		}
		if matches == 0 {
			return nil, 0, gerror.New("抓取任务不存在或不属于当前站点")
		}
	}
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 {
		in.PerPage = 20
	}
	if in.PerPage > 100 {
		in.PerPage = 100
	}
	mod := g.DB().Model(frontierTable).As("f").Ctx(ctx).LeftJoin(documentTable+" d", "d.site_id=f.site_id AND d.url_hash=f.url_hash")
	if in.JobID > 0 {
		mod = mod.Where("f.job_id", in.JobID)
	}
	if in.SiteID > 0 {
		mod = mod.Where("f.site_id", in.SiteID)
	}
	mod = applyImageBucket(mod, in.ImageBucket)
	total, err := mod.Clone().Count()
	if err != nil {
		return nil, 0, gerror.Wrap(err, "统计抓取 URL 失败")
	}
	var rows []sysin.FrontierModel
	if err = mod.Fields("f.id,f.job_id,f.site_id,f.url,f.status,f.attempts,f.last_error,d.title,f.image_candidates,f.image_inserted,f.image_duplicates,f.image_filtered,f.image_scope_filtered,f.image_robots_filtered,f.image_quality_filtered,f.image_limit_filtered,f.image_directive_filtered,f.image_policy_error").OrderDesc("f.id").Page(in.Page, in.PerPage).Scan(&rows); err != nil {
		return nil, 0, gerror.Wrap(err, "查询抓取 URL 失败")
	}
	out := make([]*sysin.FrontierModel, len(rows))
	for i := range rows {
		rows[i].SetImageStats()
		out[i] = &rows[i]
	}
	return out, total, nil
}
func (s *sSysSite) AccessCheck(ctx context.Context, in *sysin.SiteAccessCheckInp) (*sysin.SiteAccessCheckModel, error) {
	if in.SiteID <= 0 {
		return nil, gerror.New("站点ID无效")
	}
	var site siteConfig
	if err := g.DB().Model(siteTable).Ctx(ctx).Where("id", in.SiteID).Where("status", 1).WhereNull("deleted_at").Scan(&site); err != nil {
		return nil, err
	}
	if site.ID == 0 {
		return nil, gerror.New("站点不存在或已停用")
	}
	client, _, err := site.clientAndSeed()
	if err != nil {
		return nil, err
	}
	result := &sysin.SiteAccessCheckModel{CheckedAt: time.Now()}
	if _, err = client.ResolvePage(in.URL, ""); err != nil {
		result.Reason = "URL 不在该站点允许的主机或路径规则内"
		return result, nil
	}
	result.AllowedByConfig = true
	page, fetchErr := client.CheckAccess(ctx, in.URL)
	if fetchErr != nil {
		result.Reason = fetchErr.Error()
		if marker := strings.LastIndex(fetchErr.Error(), "HTTP "); marker >= 0 {
			parts := strings.Fields(fetchErr.Error()[marker+len("HTTP "):])
			if len(parts) > 0 {
				result.Status, _ = strconv.Atoi(parts[0])
			}
		}
		return result, nil
	}
	result.Accessible = true
	result.Status = 200
	result.FinalURL = page.URL
	result.Title = page.Title
	if page.NoIndex {
		result.Reason = "页面声明 noindex，不会加入搜索结果"
	} else {
		result.Reason = "可抓取的公开 HTML 页面"
	}
	return result, nil
}
func ptrJobs(rows []sysin.JobModel) []*sysin.JobModel {
	out := make([]*sysin.JobModel, len(rows))
	for i := range rows {
		out[i] = &rows[i]
	}
	return out
}
func (s *sSysJob) Retry(ctx context.Context, id int64) (int64, error) {
	if id <= 0 {
		return 0, gerror.New("任务ID无效")
	}
	var job sysin.JobModel
	if err := g.DB().Model(jobTable).Ctx(ctx).Where("id", id).Fields("id,site_id,status").Scan(&job); err != nil {
		return 0, gerror.Wrap(err, "读取抓取任务失败")
	}
	return retryJob(ctx, job, service.SysSite().StartCrawl)
}

func retryJob(ctx context.Context, job sysin.JobModel, start func(context.Context, *sysin.SiteCrawlInp) (int64, error)) (int64, error) {
	if job.ID == 0 {
		return 0, gerror.New("抓取任务不存在")
	}
	switch job.Status {
	case "completed", "completed_with_errors", "failed", "cancelled":
		return start(ctx, &sysin.SiteCrawlInp{SiteID: job.SiteID})
	default:
		return 0, gerror.New("当前任务状态不支持重试")
	}
}
