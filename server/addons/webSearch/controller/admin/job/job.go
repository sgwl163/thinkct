package job

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	apiJob "hotgo/addons/webSearch/api/admin/job"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
)

var Job = cJob{}

type cJob struct{}

func (c *cJob) List(ctx context.Context, req *apiJob.ListReq) (*apiJob.ListRes, error) {
	list, total, err := service.SysJob().List(ctx, &req.JobListInp)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []*sysin.JobModel{}
	}
	res := &apiJob.ListRes{List: list}
	res.PageRes.Pack(&req.PageReq, total)
	return res, nil
}
func (c *cJob) Retry(ctx context.Context, req *apiJob.RetryReq) (*apiJob.RetryRes, error) {
	jobID, err := service.SysJob().Retry(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return &apiJob.RetryRes{JobID: jobID}, nil
}
func (c *cJob) URLs(ctx context.Context, req *apiJob.URLsReq) (*apiJob.URLsRes, error) {
	list, total, err := service.SysJob().URLs(ctx, &req.FrontierImageListInp)
	if err != nil {
		return nil, err
	}
	res := &apiJob.URLsRes{List: list}
	res.PageRes.Pack(&req.PageReq, total)
	return res, nil
}
func (c *cJob) URLDetail(ctx context.Context, req *apiJob.URLDetailReq) (*apiJob.URLDetailRes, error) {
	detail, err := service.SysJob().URLDetail(ctx, &req.URLDetailInp)
	if err != nil {
		return nil, err
	}
	return &apiJob.URLDetailRes{URLDetailModel: detail}, nil
}
func (c *cJob) FailedURLs(ctx context.Context, req *apiJob.FailedURLsReq) (*apiJob.FailedURLsRes, error) {
	list, total, err := service.SysJob().FailedURLs(ctx, &req.FrontierListInp)
	if err != nil {
		return nil, err
	}
	res := &apiJob.FailedURLsRes{List: list}
	res.PageRes.Pack(&req.PageReq, total)
	return res, nil
}
func (c *cJob) RetryURL(ctx context.Context, req *apiJob.RetryURLReq) (*apiJob.RetryURLRes, error) {
	id, err := service.SysJob().RetryURL(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return &apiJob.RetryURLRes{JobID: id}, nil
}
func (c *cJob) Stats(ctx context.Context, req *apiJob.StatsReq) (*apiJob.StatsRes, error) {
	list, err := service.SysJob().Stats(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	return &apiJob.StatsRes{List: list}, nil
}
func (c *cJob) ImageStats(ctx context.Context, req *apiJob.ImageStatsReq) (*apiJob.ImageStatsRes, error) {
	result, err := service.SysJob().ImageStats(ctx, &req.JobImageStatsInp)
	if err != nil {
		return nil, err
	}
	return &apiJob.ImageStatsRes{JobImageStatsModel: result}, nil
}
func (c *cJob) CleanupPreview(ctx context.Context, req *apiJob.CleanupPreviewReq) (*apiJob.CleanupPreviewRes, error) {
	result, err := service.SysJob().PreviewCleanup(ctx, &sysin.CleanupInp{SiteID: req.SiteID})
	if err != nil {
		return nil, err
	}
	return &apiJob.CleanupPreviewRes{CleanupPreviewModel: result}, nil
}
func (c *cJob) CleanupApply(ctx context.Context, req *apiJob.CleanupApplyReq) (*apiJob.CleanupApplyRes, error) {
	if req.SiteID <= 0 {
		return nil, gerror.New("站点ID无效")
	}
	deleted, more, err := service.SysJob().ApplyCleanup(ctx, &sysin.CleanupInp{SiteID: req.SiteID, RulesHash: req.RulesHash})
	if err != nil {
		return nil, err
	}
	return &apiJob.CleanupApplyRes{Deleted: deleted, HasMore: more}, nil
}
