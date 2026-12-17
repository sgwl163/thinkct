package sys

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/crawler"
	"hotgo/addons/webSearch/model/input/sysin"
)

func imageSnapshotData(stats crawler.ImageStats, inserted int) g.Map {
	return g.Map{
		"image_candidates": stats.Candidates, "image_inserted": inserted,
		"image_filtered": stats.Filtered, "image_duplicates": stats.Duplicates,
		"image_scope_filtered": stats.ScopeFiltered, "image_robots_filtered": stats.RobotsFiltered,
		"image_quality_filtered": stats.QualityFiltered, "image_limit_filtered": stats.LimitFiltered,
		"image_directive_filtered": stats.DirectiveFiltered,
	}
}

func (s *sSysJob) ImageStats(ctx context.Context, in *sysin.JobImageStatsInp) (*sysin.JobImageStatsModel, error) {
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	result := &sysin.JobImageStatsModel{UpdatedAt: ptrTime(time.Now())}
	var selected sysin.JobImageSelection
	if in.JobID > 0 {
		query := g.DB().Model(jobTable).Ctx(ctx).Where("id", in.JobID)
		if in.SiteID > 0 {
			query = query.Where("site_id", in.SiteID)
		}
		if err := query.Fields("id,site_id,status").Scan(&selected); err != nil {
			return nil, gerror.Wrap(err, "读取指定抓取任务失败")
		}
		if selected.JobID == 0 {
			return nil, gerror.New("指定抓取任务不存在或不属于当前站点")
		}
	} else {
		query := g.DB().Model(jobTable).Ctx(ctx)
		if in.SiteID > 0 {
			query = query.Where("site_id", in.SiteID)
		}
		var jobs []sysin.JobImageSelection
		for _, statuses := range [][]string{{"running"}, {"completed", "completed_with_errors"}, {"queued", "failed", "cancelled"}} {
			candidate := query.Clone().WhereIn("status", statuses)
			if err := candidate.OrderDesc("id").Limit(1).Fields("id,site_id,status").Scan(&jobs); err != nil {
				return nil, gerror.Wrap(err, "选择抓取任务失败")
			}
			if len(jobs) > 0 {
				break
			}
		}
		if len(jobs) == 0 {
			return result, nil
		}
		selected = jobs[0]
	}
	result.Selection = &selected

	var job struct {
		ProcessedCount int64 `orm:"processed_count"`
		StatsVersion   *int  `orm:"image_stats_version"`
	}
	if err := g.DB().Model(jobTable).Ctx(ctx).Where("id", selected.JobID).Fields("processed_count,image_stats_version").Scan(&job); err != nil {
		return nil, gerror.Wrap(err, "读取抓取任务统计覆盖状态失败")
	}
	summary := &sysin.JobImageSummary{ProcessedPages: job.ProcessedCount, CoverageComplete: job.StatsVersion != nil}
	var aggregate struct {
		CoveragePages     int64 `orm:"coverage_pages"`
		Candidates        int64 `orm:"image_candidates"`
		Inserted          int64 `orm:"image_inserted"`
		Filtered          int64 `orm:"image_filtered"`
		Duplicates        int64 `orm:"image_duplicates"`
		ScopeFiltered     int64 `orm:"image_scope_filtered"`
		RobotsFiltered    int64 `orm:"image_robots_filtered"`
		QualityFiltered   int64 `orm:"image_quality_filtered"`
		LimitFiltered     int64 `orm:"image_limit_filtered"`
		DirectiveFiltered int64 `orm:"image_directive_filtered"`
	}
	if err := g.DB().Model(frontierTable).Ctx(ctx).Where("job_id", selected.JobID).WhereNotNull("image_candidates").Fields(`COUNT(*) AS coverage_pages,
		COALESCE(SUM(image_candidates),0) AS image_candidates, COALESCE(SUM(image_inserted),0) AS image_inserted,
		COALESCE(SUM(image_filtered),0) AS image_filtered, COALESCE(SUM(image_duplicates),0) AS image_duplicates,
		COALESCE(SUM(image_scope_filtered),0) AS image_scope_filtered, COALESCE(SUM(image_robots_filtered),0) AS image_robots_filtered,
		COALESCE(SUM(image_quality_filtered),0) AS image_quality_filtered, COALESCE(SUM(image_limit_filtered),0) AS image_limit_filtered,
		COALESCE(SUM(image_directive_filtered),0) AS image_directive_filtered`).Scan(&aggregate); err != nil {
		return nil, gerror.Wrap(err, "汇总图片采集快照失败")
	}
	summary.CoveragePages = aggregate.CoveragePages
	summary.CrawlImageCounts = sysin.CrawlImageCounts{
		Candidates: aggregate.Candidates, Inserted: aggregate.Inserted, Filtered: aggregate.Filtered,
		Duplicates: aggregate.Duplicates, ScopeFiltered: aggregate.ScopeFiltered, RobotsFiltered: aggregate.RobotsFiltered,
		QualityFiltered: aggregate.QualityFiltered, LimitFiltered: aggregate.LimitFiltered, DirectiveFiltered: aggregate.DirectiveFiltered,
	}
	var err error
	var count int
	if count, err = g.DB().Model(frontierTable).Ctx(ctx).Where("job_id", selected.JobID).Where("image_policy_error", 1).Count(); err != nil {
		return nil, gerror.Wrap(err, "统计图片来源策略错误页面失败")
	}
	summary.PolicyErrorPages = int64(count)
	if count, err = g.DB().Model(frontierTable).Ctx(ctx).Where("job_id", selected.JobID).Where("image_policy_error", 1).Where("status", frontierRetry).Count(); err != nil {
		return nil, gerror.Wrap(err, "统计等待图片策略重试页面失败")
	}
	summary.PolicyRetryPages = int64(count)
	result.Summary = summary
	return result, nil
}

func ptrTime(value time.Time) *time.Time { return &value }

func applyImageBucket(mod *gdb.Model, bucket string) *gdb.Model {
	switch bucket {
	case sysin.ImageBucketScope:
		return mod.Where("f.image_scope_filtered > 0")
	case sysin.ImageBucketRobots:
		return mod.Where("f.image_robots_filtered > 0")
	case sysin.ImageBucketQuality:
		return mod.Where("f.image_quality_filtered > 0")
	case sysin.ImageBucketLimit:
		return mod.Where("f.image_limit_filtered > 0")
	case sysin.ImageBucketDirective:
		return mod.Where("f.image_directive_filtered > 0")
	case sysin.ImageBucketDuplicates:
		return mod.Where("f.image_duplicates > 0")
	case sysin.ImageBucketPolicyError:
		return mod.Where("f.image_policy_error = 1")
	default:
		return mod
	}
}
