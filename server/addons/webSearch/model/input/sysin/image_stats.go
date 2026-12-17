package sysin

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	ImageBucketScope       = "scope"
	ImageBucketRobots      = "robots"
	ImageBucketQuality     = "quality"
	ImageBucketLimit       = "limit"
	ImageBucketDirective   = "directive"
	ImageBucketDuplicates  = "duplicates"
	ImageBucketPolicyError = "policyError"
)

func (in *FrontierImageListInp) Filter(context.Context) error {
	if err := validateImageScope(in.SiteID, in.JobID); err != nil {
		return err
	}
	switch in.ImageBucket {
	case "":
		return nil
	case ImageBucketScope, ImageBucketRobots, ImageBucketQuality, ImageBucketLimit, ImageBucketDirective, ImageBucketDuplicates, ImageBucketPolicyError:
		if in.JobID == 0 {
			return gerror.New("按图片采集原因筛选前，请先选择抓取任务")
		}
		return nil
	default:
		return gerror.New("图片采集筛选原因无效")
	}
}

func validateImageScope(siteID, jobID int64) error {
	if siteID < 0 || jobID < 0 {
		return gerror.New("站点 ID 或任务 ID 无效")
	}
	return nil
}

type JobImageStatsInp struct {
	SiteID int64 `json:"siteId"`
	JobID  int64 `json:"jobId"`
}

func (in *JobImageStatsInp) Filter(context.Context) error {
	return validateImageScope(in.SiteID, in.JobID)
}

type CrawlImageCounts struct {
	Candidates        int64 `json:"candidates" orm:"image_candidates"`
	Inserted          int64 `json:"inserted" orm:"image_inserted"`
	Duplicates        int64 `json:"duplicates" orm:"image_duplicates"`
	Filtered          int64 `json:"filtered" orm:"image_filtered"`
	ScopeFiltered     int64 `json:"scopeFiltered" orm:"image_scope_filtered"`
	RobotsFiltered    int64 `json:"robotsFiltered" orm:"image_robots_filtered"`
	QualityFiltered   int64 `json:"qualityFiltered" orm:"image_quality_filtered"`
	LimitFiltered     int64 `json:"limitFiltered" orm:"image_limit_filtered"`
	DirectiveFiltered int64 `json:"directiveFiltered" orm:"image_directive_filtered"`
}

type JobImageSelection struct {
	JobID  int64  `json:"jobId" orm:"id"`
	SiteID int64  `json:"siteId" orm:"site_id"`
	Status string `json:"status"`
}

type JobImageSummary struct {
	CrawlImageCounts
	ProcessedPages   int64 `json:"processedPages"`
	PolicyErrorPages int64 `json:"policyErrorPages"`
	PolicyRetryPages int64 `json:"policyRetryPages"`
	CoveragePages    int64 `json:"coveragePages"`
	CoverageComplete bool  `json:"coverageComplete"`
}

type JobImageStatsModel struct {
	Selection *JobImageSelection `json:"selection"`
	Summary   *JobImageSummary   `json:"summary"`
	UpdatedAt *time.Time         `json:"updatedAt"`
}
