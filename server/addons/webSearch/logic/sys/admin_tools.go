package sys

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/utility/simple"
)

const adminBatchLimit = 500

func (s *sSysJob) FailedURLs(ctx context.Context, in *sysin.FrontierListInp) ([]*sysin.FrontierModel, int, error) {
	if in.JobID > 0 && in.SiteID > 0 {
		var matches int
		var err error
		matches, err = g.DB().Model(jobTable).Ctx(ctx).Where("id", in.JobID).Where("site_id", in.SiteID).Count()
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
	mod := g.DB().Model(frontierTable).Ctx(ctx).Where("(status=? AND (last_error LIKE ? OR last_error LIKE ?))", frontierExcluded, "多次重试失败：%", "多次 worker lease 过期%")
	if in.JobID > 0 {
		mod = mod.Where("job_id", in.JobID)
	}
	if in.SiteID > 0 {
		mod = mod.Where("site_id", in.SiteID)
	}
	total, err := mod.Clone().Count()
	if err != nil {
		return nil, 0, err
	}
	var rows []sysin.FrontierModel
	err = mod.Fields("id,job_id,site_id,url,status,attempts,last_error,image_candidates,image_inserted,image_duplicates,image_filtered,image_scope_filtered,image_robots_filtered,image_quality_filtered,image_limit_filtered,image_directive_filtered,image_policy_error").OrderDesc("id").Page(in.Page, in.PerPage).Scan(&rows)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*sysin.FrontierModel, len(rows))
	for i := range rows {
		rows[i].SetImageStats()
		out[i] = &rows[i]
	}
	return out, total, nil
}

func (s *sSysJob) RetryURL(ctx context.Context, id int64) (int64, error) {
	if id <= 0 {
		return 0, gerror.New("链接ID无效")
	}
	var old sysin.FrontierModel
	if err := g.DB().Model(frontierTable).Ctx(ctx).Where("id", id).Where("(status=? AND (last_error LIKE ? OR last_error LIKE ?))", frontierExcluded, "多次重试失败：%", "多次 worker lease 过期%").Scan(&old); err != nil {
		return 0, err
	}
	if old.ID == 0 {
		return 0, gerror.New("该链接不存在或属于永久排除，不能单独重试")
	}
	var site siteConfig
	if err := g.DB().Model(siteTable).Ctx(ctx).Where("id", old.SiteID).Where("status", 1).WhereNull("deleted_at").Scan(&site); err != nil {
		return 0, err
	}
	if site.ID == 0 {
		return 0, gerror.New("搜索站点不存在或已停用")
	}
	client, _, err := site.clientAndSeed()
	if err != nil {
		return 0, err
	}
	normalized, err := client.ResolvePage(old.URL, "")
	if err != nil {
		return 0, gerror.New("该失败链接不符合站点当前抓取范围")
	}
	sum := sha256.Sum256([]byte(normalized))
	var jobID int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var e error
		jobID, e = tx.Model(jobTable).Ctx(ctx).Data(g.Map{"site_id": old.SiteID, "status": "queued", "image_stats_version": 1}).InsertAndGetId()
		if e != nil {
			return e
		}
		_, e = tx.Model(frontierTable).Ctx(ctx).Data(g.Map{"job_id": jobID, "site_id": old.SiteID, "url": normalized, "url_hash": sum[:], "depth": singleURLDepth, "status": frontierPending}).Insert()
		return e
	})
	if err != nil {
		return 0, gerror.Wrap(err, "创建失败链接重试任务失败")
	}
	backgroundCtx := context.WithoutCancel(ctx)
	simple.SafeGo(backgroundCtx, func(ctx context.Context) {
		if _, runErr := RunImmediateCrawlBatch(ctx, jobID); runErr != nil {
			g.Log().Warningf(ctx, "webSearch 单链接重试执行失败 job=%d err=%v", jobID, runErr)
		}
	})
	return jobID, nil
}

func (s *sSysJob) Stats(ctx context.Context, siteID int64) ([]*sysin.FrontierStatsModel, error) {
	mod := g.DB().Model(frontierTable).Ctx(ctx)
	if siteID > 0 {
		mod = mod.Where("site_id", siteID)
	}
	var rows []struct {
		SiteID int64 `orm:"site_id"`
		Status int   `orm:"status"`
		Total  int   `orm:"total"`
	}
	if err := mod.Fields("site_id,status,COUNT(*) AS total").Group("site_id,status").Scan(&rows); err != nil {
		return nil, err
	}
	bySite := map[int64]*sysin.FrontierStatsModel{}
	for _, r := range rows {
		v := bySite[r.SiteID]
		if v == nil {
			v = &sysin.FrontierStatsModel{SiteID: r.SiteID}
			bySite[r.SiteID] = v
		}
		switch r.Status {
		case frontierPending:
			v.Pending = r.Total
		case frontierLeased:
			v.Leased = r.Total
		case frontierDone:
			v.Done = r.Total
		case frontierExcluded:
			v.Excluded = r.Total
		case frontierRetry:
			v.Retry = r.Total
		}
	}
	failed := g.DB().Model(frontierTable).Ctx(ctx).Where("(status=? AND (last_error LIKE ? OR last_error LIKE ?))", frontierExcluded, "多次重试失败：%", "多次 worker lease 过期%")
	if siteID > 0 {
		failed = failed.Where("site_id", siteID)
	}
	var failures []struct {
		SiteID int64 `orm:"site_id"`
		Total  int   `orm:"total"`
	}
	if err := failed.Fields("site_id,COUNT(*) AS total").Group("site_id").Scan(&failures); err != nil {
		return nil, err
	}
	for _, f := range failures {
		v := bySite[f.SiteID]
		if v == nil {
			v = &sysin.FrontierStatsModel{SiteID: f.SiteID}
			bySite[f.SiteID] = v
		}
		v.Failed = f.Total
	}
	out := make([]*sysin.FrontierStatsModel, 0, len(bySite))
	for _, v := range bySite {
		out = append(out, v)
	}
	return out, nil
}

func (s *sSysJob) PreviewCleanup(ctx context.Context, in *sysin.CleanupInp) (*sysin.CleanupPreviewModel, error) {
	return collectCleanup(ctx, in.SiteID, false, "")
}
func (s *sSysJob) ApplyCleanup(ctx context.Context, in *sysin.CleanupInp) (int, bool, error) {
	if in.RulesHash == "" {
		return 0, false, gerror.New("请先预览待清理索引")
	}
	preview, err := collectCleanup(ctx, in.SiteID, true, in.RulesHash)
	if err != nil {
		return 0, false, err
	}
	return preview.Count, preview.HasMore, nil
}

func cleanupRulesHash(site siteConfig) (string, error) {
	payload, err := json.Marshal([]string{site.StartURL, site.AllowedHosts, site.IncludePatterns, site.ExcludePatterns, fmt.Sprint(site.Status)})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return fmt.Sprintf("%x", sum[:]), nil
}

type cleanupDocument struct {
	ID  int64  `orm:"id"`
	URL string `orm:"url"`
}

func collectCleanup(ctx context.Context, siteID int64, remove bool, expectedRulesHash string) (*sysin.CleanupPreviewModel, error) {
	if siteID <= 0 {
		return nil, gerror.New("站点ID无效")
	}
	var site siteConfig
	if err := g.DB().Model(siteTable).Ctx(ctx).Where("id", siteID).WhereNull("deleted_at").Scan(&site); err != nil {
		return nil, err
	}
	if site.ID == 0 {
		return nil, gerror.New("搜索站点不存在")
	}
	client, _, err := site.clientAndSeed()
	if err != nil {
		return nil, err
	}
	rulesHash, err := cleanupRulesHash(site)
	if err != nil {
		return nil, err
	}
	if expectedRulesHash != "" && expectedRulesHash != rulesHash {
		return nil, gerror.New("站点抓取规则已变更，请重新预览")
	}
	result := &sysin.CleanupPreviewModel{SiteID: siteID, RulesHash: rulesHash, URLs: []string{}}
	var lastID int64
	for {
		var docs []cleanupDocument
		if err = g.DB().Model(documentTable).Ctx(ctx).Where("site_id", siteID).Where("status", 1).WhereGT("id", lastID).Fields("id,url").OrderAsc("id").Limit(500).Scan(&docs); err != nil {
			return nil, err
		}
		if len(docs) == 0 {
			return result, nil
		}
		for _, doc := range docs {
			lastID = doc.ID
			if _, e := client.ResolvePage(doc.URL, ""); e == nil {
				continue
			}
			if result.Count >= adminBatchLimit {
				result.HasMore = true
				return result, nil
			}
			if len(result.URLs) < 100 {
				result.URLs = append(result.URLs, doc.URL)
			}
			if remove {
				if e := deleteDocumentByID(ctx, doc.ID); e != nil {
					return nil, e
				}
			}
			result.Count++
		}
		if len(docs) < 500 {
			return result, nil
		}
	}
}
func deleteDocumentByID(ctx context.Context, id int64) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// Acquire the document lock before touching child rows, as editing and crawling do.
		row, err := tx.Model(documentTable).Ctx(ctx).Where("id", id).Fields("id").LockUpdate().One()
		if err != nil || row.IsEmpty() {
			return err
		}
		if _, err := tx.Model(documentContentTable).Ctx(ctx).Where("document_id", id).Delete(); err != nil {
			return err
		}
		if _, err := tx.Model(documentImageTable).Ctx(ctx).Where("document_id", id).Delete(); err != nil {
			return err
		}
		_, err = tx.Model(documentTable).Ctx(ctx).Where("id", id).Delete()
		return err
	})
}
