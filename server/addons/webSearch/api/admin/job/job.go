package job

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ListReq struct {
	g.Meta `path:"/job/list" method:"get" tags:"抓取任务" summary:"抓取任务列表"`
	sysin.JobListInp
}
type ListRes struct {
	form.PageRes
	List []*sysin.JobModel `json:"list"`
}
type RetryReq struct {
	g.Meta `path:"/job/retry" method:"post" tags:"抓取任务" summary:"重试抓取任务"`
	ID     int64 `json:"id" v:"required|min:1#任务ID不能为空|任务ID无效"`
}
type RetryRes struct {
	JobID int64 `json:"jobId"`
}
type URLsReq struct {
	g.Meta `path:"/job/urls" method:"get" tags:"抓取任务" summary:"抓取 URL 结果列表"`
	sysin.FrontierImageListInp
}
type URLsRes struct {
	form.PageRes
	List []*sysin.FrontierModel `json:"list"`
}
type URLDetailReq struct {
	g.Meta `path:"/job/url-detail" method:"get" tags:"抓取任务" summary:"查看 URL 抓取记录、当前索引及跨任务历史"`
	sysin.URLDetailInp
}
type URLDetailRes struct{ *sysin.URLDetailModel }

type FailedURLsReq struct {
	g.Meta `path:"/job/failed-urls" method:"get" tags:"抓取任务" summary:"查询可重试失败链接"`
	sysin.FrontierListInp
}
type FailedURLsRes struct {
	form.PageRes
	List []*sysin.FrontierModel `json:"list"`
}
type RetryURLReq struct {
	g.Meta `path:"/job/retry-url" method:"post" tags:"抓取任务" summary:"重试单条失败链接"`
	ID     int64 `json:"id" v:"required|min:1#链接ID不能为空|链接ID无效"`
}
type RetryURLRes struct {
	JobID int64 `json:"jobId"`
}
type StatsReq struct {
	g.Meta `path:"/job/stats" method:"get" tags:"抓取任务" summary:"抓取队列状态统计"`
	SiteID int64 `json:"siteId"`
}
type StatsRes struct {
	List []*sysin.FrontierStatsModel `json:"list"`
}
type ImageStatsReq struct {
	g.Meta `path:"/job/image-stats" method:"get" tags:"抓取任务" summary:"查看任务图片采集统计"`
	sysin.JobImageStatsInp
}
type ImageStatsRes struct{ *sysin.JobImageStatsModel }

type CleanupPreviewReq struct {
	g.Meta `path:"/site/cleanup-preview" method:"get" tags:"搜索站点" summary:"预览不符合当前规则的索引"`
	SiteID int64 `json:"siteId" v:"required|min:1#站点ID不能为空|站点ID无效"`
}
type CleanupPreviewRes struct{ *sysin.CleanupPreviewModel }
type CleanupApplyReq struct {
	g.Meta    `path:"/site/cleanup-apply" method:"post" tags:"搜索站点" summary:"清理不符合当前规则的索引"`
	SiteID    int64  `json:"siteId" v:"required|min:1#站点ID不能为空|站点ID无效"`
	RulesHash string `json:"rulesHash" v:"required#请先重新预览待清理索引"`
}
type CleanupApplyRes struct {
	Deleted int  `json:"deleted"`
	HasMore bool `json:"hasMore"`
}
