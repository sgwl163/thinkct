package sys

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/crawler"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/library/hgrds/lock"
)

const (
	frontierPending  = 0
	frontierLeased   = 1
	frontierDone     = 2
	frontierExcluded = 3
	frontierRetry    = 4
	maxAttempts      = 5
	leaseDuration    = 2 * time.Minute
	workerBatch      = 20
)

type workItem struct {
	ID         int64  `orm:"id"`
	JobID      int64  `orm:"job_id"`
	SiteID     int64  `orm:"site_id"`
	URL        string `orm:"url"`
	Depth      int    `orm:"depth"`
	Attempts   int    `orm:"attempts"`
	LeaseOwner string `orm:"lease_owner"`
}
type siteConfig struct {
	ID                int64  `orm:"id"`
	Name              string `orm:"name"`
	StartURL          string `orm:"start_url"`
	AllowedHosts      string `orm:"allowed_hosts"`
	Status            int    `orm:"status"`
	MaxPages          int    `orm:"max_pages"`
	MaxDepth          int    `orm:"max_depth"`
	RequestIntervalMS int    `orm:"request_interval_ms"`
	IncludePatterns   string `orm:"include_patterns"`
	ExcludePatterns   string `orm:"exclude_patterns"`
}

func decodePatterns(include, exclude string) ([]string, []string, error) {
	var result [2][]string
	for i, raw := range []string{include, exclude} {
		result[i] = []string{}
		if raw == "" {
			continue
		} // NULL on pre-v1.0.3 sites
		if json.Unmarshal([]byte(raw), &result[i]) != nil || result[i] == nil {
			return nil, nil, gerror.New("站点抓取规则不是有效的 JSON 数组")
		}
		if err := sysin.ValidateURLPatterns(result[i]); err != nil {
			return nil, nil, err
		}
	}
	return result[0], result[1], nil
}

func (site siteConfig) clientAndSeed() (*crawler.Client, string, error) {
	var hosts []string
	if json.Unmarshal([]byte(site.AllowedHosts), &hosts) != nil {
		hosts = strings.Split(site.AllowedHosts, ",")
	}
	includes, excludes, err := decodePatterns(site.IncludePatterns, site.ExcludePatterns)
	if err != nil {
		return nil, "", err
	}
	client := crawler.NewWithPatterns(hosts, time.Duration(site.RequestIntervalMS)*time.Millisecond, includes, excludes)
	seed, err := client.ResolvePage(site.StartURL, "")
	if err != nil {
		return nil, "", gerror.New("起始 URL 无效或不符合站点抓取范围")
	}
	return client, seed, nil
}

func RunCrawlBatch(ctx context.Context) error {
	if err := activateNextJob(ctx); err != nil {
		return err
	}
	var jobs []struct {
		ID int64 `orm:"id"`
	}
	if err := g.DB().Model(jobTable).Ctx(ctx).Where("status", "running").OrderAsc("id").Limit(1).Scan(&jobs); err != nil {
		return gerror.Wrap(err, "读取运行中的抓取任务失败")
	}
	if len(jobs) == 0 {
		return nil
	}
	return runCrawlJobBatch(ctx, jobs[0].ID)
}

// RunWebSearchWorker coordinates scheduled maintenance and crawling with immediate runs.
func RunWebSearchWorker(ctx context.Context) error {
	if err := expireOfficial(ctx); err != nil {
		g.Log().Warning(ctx, "官网认证到期维护失败")
	}
	if err := purgeAds(ctx); err != nil {
		g.Log().Warning(ctx, "推广资料清理失败，请检查插件升级状态")
	}
	if err := purgeQualityEvents(ctx); err != nil {
		g.Log().Warning(ctx, "webSearch 搜索统计清理失败，请检查插件结构与定时任务")
	}
	release, ok := lock.Try(ctx, "webSearch:crawl-worker")
	if !ok {
		return nil
	}
	defer release()
	if err := ReconcileJobLeases(ctx); err != nil {
		return err
	}
	if err := RunCrawlBatch(ctx); err != nil {
		return err
	}
	return RunIndexMaintenance(ctx)
}

// RunImmediateCrawlBatch tries one batch for the specific job and never selects another job.
func RunImmediateCrawlBatch(ctx context.Context, jobID int64) (bool, error) {
	if jobID <= 0 {
		return false, gerror.New("抓取任务 ID 无效")
	}
	release, ok := lock.Try(ctx, "webSearch:crawl-worker")
	if !ok {
		return false, nil
	}
	defer release()
	var other []struct {
		ID int64 `orm:"id"`
	}
	if err := g.DB().Model(jobTable).Ctx(ctx).Where("status", "running").Where("id <> ?", jobID).Limit(1).Scan(&other); err != nil {
		return false, gerror.Wrap(err, "查询其他运行中的抓取任务失败")
	}
	if len(other) > 0 {
		return false, nil
	}
	var job struct {
		ID     int64  `orm:"id"`
		SiteID int64  `orm:"site_id"`
		Status string `orm:"status"`
	}
	if err := g.DB().Model(jobTable).Ctx(ctx).Where("id", jobID).Scan(&job); err != nil {
		return false, gerror.Wrap(err, "读取指定抓取任务失败")
	}
	if job.ID == 0 || job.Status != "queued" && job.Status != "running" {
		return false, nil
	}
	if job.Status == "queued" {
		res, err := g.DB().Model(jobTable).Ctx(ctx).Where("id", job.ID).Where("status", "queued").Data(g.Map{"status": "running", "started_at": time.Now()}).Update()
		if err != nil {
			return false, gerror.Wrap(err, "启动指定抓取任务失败")
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return false, nil
		}
	}
	return true, processJobBatch(ctx, job.ID, job.SiteID)
}

func runCrawlJobBatch(ctx context.Context, jobID int64) error {
	var job struct {
		ID     int64 `orm:"id"`
		SiteID int64 `orm:"site_id"`
	}
	if err := g.DB().Model(jobTable).Ctx(ctx).Where("id", jobID).Where("status", "running").Scan(&job); err != nil {
		return gerror.Wrap(err, "读取运行中的抓取任务失败")
	}
	if job.ID == 0 {
		return nil
	}
	return processJobBatch(ctx, job.ID, job.SiteID)
}

func processJobBatch(ctx context.Context, jobID, siteID int64) error {
	var site siteConfig
	if err := g.DB().Model(siteTable).Ctx(ctx).Where("id", siteID).Where("status", 1).WhereNull("deleted_at").Scan(&site); err != nil {
		return gerror.Wrap(err, "读取抓取站点失败")
	}
	if site.ID == 0 {
		return finishJob(ctx, jobID, "cancelled", "站点已停用")
	}
	fetcher, _, err := site.clientAndSeed()
	if err != nil {
		return finishJob(ctx, jobID, "failed", err.Error())
	}
	for n := 0; n < workerBatch; n++ {
		finished, err := g.DB().Model(frontierTable).Ctx(ctx).Where("job_id", jobID).WhereIn("status", []int{frontierDone, frontierExcluded}).Count()
		if err != nil {
			return gerror.Wrap(err, "统计抓取页面数失败")
		}
		if finished >= site.MaxPages {
			_, err = g.DB().Model(frontierTable).Ctx(ctx).Where("job_id", jobID).WhereIn("status", []int{frontierPending, frontierRetry}).Data(g.Map{"status": frontierExcluded, "last_error": "达到站点页面上限"}).Update()
			if err != nil {
				return gerror.Wrap(err, "停止超出页面上限的队列失败")
			}
			break
		}
		item, err := claim(ctx, jobID)
		if err != nil {
			return err
		}
		if item == nil {
			break
		}
		if err = processItem(ctx, fetcher, site, *item); err != nil {
			g.Log().Warningf(ctx, "webSearch 抓取记录处理失败 job=%d frontier=%d err=%v", item.JobID, item.ID, err)
		}
	}
	return updateJobState(ctx, jobID)
}

func activateNextJob(ctx context.Context) error {
	var active int
	var err error
	if active, err = g.DB().Model(jobTable).Ctx(ctx).Where("status", "running").Count(); err != nil {
		return gerror.Wrap(err, "查询运行中的抓取任务失败")
	}
	if active > 0 {
		return nil
	}
	var queued []struct {
		ID int64 `orm:"id"`
	}
	if err = g.DB().Model(jobTable).Ctx(ctx).Where("status", "queued").OrderAsc("id").Limit(1).Scan(&queued); err != nil {
		return gerror.Wrap(err, "查询待处理抓取任务失败")
	}
	if len(queued) == 0 {
		return nil
	}
	if _, err = g.DB().Model(jobTable).Ctx(ctx).Where("id", queued[0].ID).Where("status", "queued").Data(g.Map{"status": "running", "started_at": time.Now()}).Update(); err != nil {
		return gerror.Wrap(err, "启动抓取任务失败")
	}
	return nil
}

func claim(ctx context.Context, jobID int64) (*workItem, error) {
	var item workItem
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var rows []workItem
		now := time.Now()
		if err := tx.Model(frontierTable).Ctx(ctx).Where("job_id", jobID).Where("((status IN (?,?) AND (next_attempt_at IS NULL OR next_attempt_at <= ?)) OR (status = ? AND lease_until < ?))", frontierPending, frontierRetry, now, frontierLeased, now).OrderAsc("id").LockUpdate().Limit(1).Scan(&rows); err != nil {
			return gerror.Wrap(err, "领取抓取队列失败")
		}
		if len(rows) == 0 {
			return nil
		}
		item = rows[0]
		item.Attempts++
		item.LeaseOwner = fmt.Sprintf("websearch-worker-%d", time.Now().UnixNano())
		_, err := tx.Model(frontierTable).Ctx(ctx).Where("id", item.ID).Data(g.Map{"status": frontierLeased, "lease_owner": item.LeaseOwner, "lease_until": now.Add(leaseDuration), "attempts": item.Attempts}).Update()
		return err
	})
	if err != nil {
		return nil, err
	}
	if item.ID == 0 {
		return nil, nil
	}
	return &item, nil
}

// Single-URL retries must remain isolated even when the site depth changes while queued.
const singleURLDepth = -1

func (item workItem) canExpand(site siteConfig) bool {
	return item.Depth >= 0 && item.Depth < site.MaxDepth
}

func mapBudget(site siteConfig, item workItem) int {
	if item.Depth != 0 || item.Attempts != 1 || site.MaxDepth < 1 {
		return 0
	}
	return max(0, site.MaxPages-1)
}

func enqueueLinks(ctx context.Context, client *crawler.Client, item workItem, base string, links []string) error {
	rows := make([]g.Map, 0, len(links))
	for _, link := range links {
		normalized, err := client.ResolvePage(link, base)
		if err != nil {
			continue
		}
		sum := sha256.Sum256([]byte(normalized))
		rows = append(rows, g.Map{"job_id": item.JobID, "site_id": item.SiteID, "url": normalized, "url_hash": sum[:], "depth": item.Depth + 1, "status": frontierPending})
	}
	if len(rows) == 0 {
		return nil
	}
	// Duplicate URLs must preserve the original depth, attempt count and lease.
	_, err := g.DB().Model(frontierTable).Ctx(ctx).Data(rows).Batch(100).OnDuplicate("url_hash").Save()
	return err
}

func processItem(ctx context.Context, fetcher *crawler.Client, site siteConfig, item workItem) error {
	if budget := mapBudget(site, item); budget > 0 {
		links := fetcher.Discover(ctx, item.URL, budget)
		if err := enqueueLinks(ctx, fetcher, item, item.URL, links); err != nil {
			g.Log().Warningf(ctx, "webSearch Sitemap 入队失败 job=%d", item.JobID)
		}
	}
	page, err := fetcher.Fetch(ctx, item.URL)
	if stats := page.ImageStats; err == nil || stats.PolicyError || stats.Suppressed {
		g.Log().Debugf(ctx, "webSearch 图片采集 job=%d frontier=%d candidates=%d kept=%d filtered=%d scope=%d robots=%d quality=%d limit=%d directive=%d duplicates=%d policy_error=%t",
			item.JobID, item.ID, stats.Candidates, stats.Kept, stats.Filtered, stats.ScopeFiltered, stats.RobotsFiltered, stats.QualityFiltered, stats.LimitFiltered, stats.DirectiveFiltered, stats.Duplicates, stats.PolicyError)
	}
	return applyCrawlResult(page, err, crawlResultActions{
		save: func() error { return savePage(ctx, item, page) },
		enqueue: func() error {
			if !item.canExpand(site) {
				return nil
			}
			return enqueueLinks(ctx, fetcher, item, page.URL, page.Links)
		},
		finish: func(status int, message string) error {
			return finishFrontier(ctx, item, status, message, false, imagePolicyClear)
		},
		retry: func(cause error, policy imagePolicyState) error {
			return retryFrontier(ctx, item, cause, policy)
		},
	})
}

type imagePolicyState uint8

const (
	imagePolicyUnchanged imagePolicyState = iota
	imagePolicyClear
	imagePolicyUnavailable
)

type crawlResultActions struct {
	save    func() error
	enqueue func() error
	finish  func(status int, message string) error
	retry   func(cause error, policy imagePolicyState) error
}

func applyCrawlResult(page crawler.Page, fetchErr error, actions crawlResultActions) error {
	if errors.Is(fetchErr, crawler.ErrImagePolicyUnavailable) {
		return actions.retry(fetchErr, imagePolicyUnavailable)
	}
	if fetchErr != nil && !page.NoIndex {
		if errors.Is(fetchErr, crawler.ErrExcluded) {
			return actions.finish(frontierExcluded, fetchErr.Error())
		}
		return actions.retry(fetchErr, imagePolicyUnchanged)
	}
	if err := actions.save(); err != nil {
		if errors.Is(err, errFrontierLeaseLost) {
			return err
		}
		return actions.retry(err, imagePolicyClear)
	}
	if err := actions.enqueue(); err != nil {
		return actions.retry(err, imagePolicyClear)
	}
	if page.NoIndex {
		return actions.finish(frontierExcluded, "页面声明 noindex")
	}
	return actions.finish(frontierDone, "")
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

func needsBodyWrite(previous, current string, hasBody bool) bool {
	return !hasBody || previous != current
}

var errFrontierLeaseLost = gerror.New("抓取记录租约已失效")

func ownedFrontier(model *gdb.Model, item workItem) *gdb.Model {
	return model.Where("id", item.ID).Where("job_id", item.JobID).Where("site_id", item.SiteID).
		Where("status", frontierLeased).Where("lease_owner", item.LeaseOwner)
}

func savePage(ctx context.Context, item workItem, page crawler.Page) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var jobStatus string
		if err := tx.Model(jobTable).Ctx(ctx).Where("id", item.JobID).Where("site_id", item.SiteID).LockUpdate().Fields("status").Scan(&jobStatus); err != nil {
			return err
		}
		if jobStatus != "running" {
			return errFrontierLeaseLost
		}
		frontier := ownedFrontier(tx.Model(frontierTable).Ctx(ctx).Safe(), item)
		row, err := frontier.Fields("lease_until").LockUpdate().One()
		if err != nil {
			return err
		}
		if row.IsEmpty() || !row["lease_until"].Time().After(time.Now()) {
			return errFrontierLeaseLost
		}
		var inserted int
		if page.NoIndex {
			err = purgeNoIndex(ctx, item, page, func(_ context.Context, siteID int64, rawURL string) error {
				return removeDocument(tx, siteID, rawURL)
			})
		} else {
			inserted, err = replaceIndexedPage(ctx, tx, item.SiteID, page)
		}
		if err != nil {
			return err
		}
		if !row["lease_until"].Time().After(time.Now()) {
			return errFrontierLeaseLost
		}
		snapshot := imageSnapshotData(page.ImageStats, inserted)
		snapshot["image_policy_error"] = 0
		if err = updateOwnedFrontier(frontier, item, snapshot); err != nil {
			return err
		}
		return nil
	})
}

func replaceIndexedPage(ctx context.Context, tx gdb.TX, siteID int64, page crawler.Page) (int, error) {
	urlHash := sha256.Sum256([]byte(page.URL))
	contentHash := fmt.Sprintf("%x", sha256.Sum256([]byte(page.Text)))
	var documentID int64
	var prior struct {
		ContentHash string `orm:"content_hash"`
		BodyID      int64  `orm:"body_id"`
	}
	if err := tx.Model(documentTable).As("d").Ctx(ctx).LeftJoin(documentContentTable+" c", "c.document_id=d.id").Where("d.site_id", siteID).Where("d.url_hash", urlHash[:]).Fields("d.content_hash,c.document_id AS body_id").LockUpdate().Scan(&prior); err != nil && !isNoRows(err) {
		return 0, err
	}
	// Recrawling refreshes the index data without undoing an administrator's decision to disable it.
	result, err := tx.Model(documentTable).Ctx(ctx).Data(g.Map{"site_id": siteID, "url": page.URL, "url_hash": urlHash[:], "content_hash": contentHash, "title": page.Title, "snippet": page.Snippet, "language": page.Language, "published_at": page.PublishedAt, "fetched_at": time.Now(), "index_id": "", "status": consts.DocumentIndexed}).OnConflict("(site_id,url_hash)").OnDuplicateEx("status").Save()
	if err != nil {
		return 0, err
	}
	if documentID, err = result.LastInsertId(); err != nil || documentID == 0 {
		var row struct {
			ID int64 `orm:"id"`
		}
		if err = tx.Model(documentTable).Ctx(ctx).Where("site_id", siteID).Where("url_hash", urlHash[:]).Fields("id").Scan(&row); err != nil {
			return 0, err
		}
		documentID = row.ID
	}
	if needsBodyWrite(prior.ContentHash, contentHash, prior.BodyID != 0) {
		if _, err = tx.Model(documentContentTable).Ctx(ctx).Data(g.Map{"document_id": documentID, "content": page.Text}).OnConflict("(document_id)").Save(); err != nil {
			return 0, err
		}
	}
	// Image metadata is independent of the body hash.
	if _, err = tx.Model(documentImageTable).Ctx(ctx).Where("document_id", documentID).Delete(); err != nil {
		return 0, gerror.Wrap(err, "清理网页旧图片失败")
	}
	rows := indexedImageRows(documentID, page.Images)
	if len(rows) > 0 {
		if _, err = tx.Model(documentImageTable).Ctx(ctx).Data(rows).Insert(); err != nil {
			return 0, gerror.Wrap(err, "保存网页图片失败")
		}
	}
	return len(rows), nil
}

func indexedImageRows(documentID int64, images []crawler.Image) []g.Map {
	rows := make([]g.Map, 0, len(images))
	for sort, image := range images {
		rows = append(rows, g.Map{
			"document_id": documentID, "sort": sort,
			"image_url": image.URL, "image_hash": fmt.Sprintf("%x", sha256.Sum256([]byte(image.URL))),
			"description": image.Description, "alt_text": image.AltText, "title": image.Title,
			"source": image.Source, "width": image.Width, "height": image.Height,
		})
	}
	return rows
}

func updateOwnedFrontier(model *gdb.Model, item workItem, data g.Map) error {
	res, err := ownedFrontier(model, item).WhereGT("lease_until", time.Now()).Data(data).Update()
	if err != nil {
		return gerror.Wrap(err, "更新抓取记录状态失败")
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errFrontierLeaseLost
	}
	return nil
}

func frontierTransition(status int, message string, policy imagePolicyState) g.Map {
	data := g.Map{"status": status, "lease_owner": "", "lease_until": nil, "last_error": clip(message, 1000)}
	switch policy {
	case imagePolicyClear:
		data["image_policy_error"] = 0
	case imagePolicyUnavailable:
		data["image_policy_error"] = 1
	}
	return data
}

func finishFrontier(ctx context.Context, item workItem, status int, message string, failed bool, policy imagePolicyState) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var jobStatus string
		if err := tx.Model(jobTable).Ctx(ctx).Where("id", item.JobID).LockUpdate().Fields("status").Scan(&jobStatus); err != nil {
			return err
		}
		if jobStatus != "running" {
			return errFrontierLeaseLost
		}
		if err := updateOwnedFrontier(tx.Model(frontierTable).Ctx(ctx), item, frontierTransition(status, message, policy)); err != nil {
			return err
		}
		data := g.Map{"processed_count": gdb.Raw("processed_count + 1")}
		if status == frontierDone {
			data["indexed_count"] = gdb.Raw("indexed_count + 1")
		}
		if failed {
			data["failed_count"] = gdb.Raw("failed_count + 1")
		}
		_, err := tx.Model(jobTable).Ctx(ctx).Where("id", item.JobID).Data(data).Update()
		return err
	})
}
func retryFrontier(ctx context.Context, item workItem, cause error, policy imagePolicyState) error {
	if item.Attempts >= maxAttempts {
		return finishFrontier(ctx, item, frontierExcluded, "多次重试失败："+cause.Error(), true, policy)
	}
	delay := time.Duration(1<<min(item.Attempts-1, 8)) * time.Minute
	data := frontierTransition(frontierRetry, cause.Error(), policy)
	data["next_attempt_at"] = time.Now().Add(delay)
	return updateOwnedFrontier(g.DB().Model(frontierTable).Ctx(ctx), item, data)
}

// A redirect may leave a previous entry under the requested URL as well as the final URL.
func purgeNoIndex(ctx context.Context, item workItem, page crawler.Page, remove func(context.Context, int64, string) error) error {
	if err := remove(ctx, item.SiteID, page.URL); err != nil {
		return err
	}
	if item.URL != page.URL {
		return remove(ctx, item.SiteID, item.URL)
	}
	return nil
}

func removeDocument(tx gdb.TX, siteID int64, rawURL string) error {
	sum := sha256.Sum256([]byte(rawURL))
	_, err := tx.Exec(`DELETE d,c,i FROM hg_websearch_document d
        LEFT JOIN hg_websearch_document_content c ON c.document_id=d.id
        LEFT JOIN hg_websearch_document_image i ON i.document_id=d.id
        WHERE d.site_id=? AND d.url_hash=?`, siteID, sum[:])
	return err
}

func updateJobState(ctx context.Context, id int64) error {
	open, err := g.DB().Model(frontierTable).Ctx(ctx).Where("job_id", id).WhereIn("status", []int{frontierPending, frontierLeased, frontierRetry}).Count()
	if err != nil || open > 0 {
		return err
	}
	_, err = g.DB().Model(jobTable).Ctx(ctx).Where("id", id).Where("status", "running").Data(g.Map{"status": gdb.Raw("IF(failed_count>0,'completed_with_errors','completed')"), "finished_at": time.Now()}).Update()
	return err
}
func finishJob(ctx context.Context, id int64, state, message string) error {
	_, err := g.DB().Model(jobTable).Ctx(ctx).Where("id", id).Data(g.Map{"status": state, "finished_at": time.Now(), "last_error": message}).Update()
	return err
}
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
