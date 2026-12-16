package site

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ListReq struct {
	g.Meta `path:"/site/list" method:"get" tags:"搜索站点" summary:"搜索站点列表"`
	sysin.SiteListInp
}
type ListRes struct {
	form.PageRes
	List []*sysin.SiteModel `json:"list"`
}
type AccessCheckReq struct {
	g.Meta `path:"/site/access-check" method:"post" tags:"搜索站点" summary:"检查目标 URL 抓取访问状态"`
	sysin.SiteAccessCheckInp
}
type AccessCheckRes struct{ *sysin.SiteAccessCheckModel }
type PreviewReq struct {
	g.Meta `path:"/site/preview" method:"post" tags:"搜索站点" summary:"预览搜索结果，不计入统计"`
	sysin.SearchInp
}
type PreviewRes struct{ *sysin.SearchModel }

type EditReq struct {
	g.Meta `path:"/site/edit" method:"post" tags:"搜索站点" summary:"新增或修改搜索站点"`
	sysin.SiteEditInp
}
type EditRes struct{}
type DeleteReq struct {
	g.Meta `path:"/site/delete" method:"post" tags:"搜索站点" summary:"删除搜索站点"`
	sysin.SiteDeleteInp
}
type DeleteRes struct{}
type CrawlReq struct {
	g.Meta `path:"/site/crawl" method:"post" tags:"搜索站点" summary:"启动站点抓取任务"`
	sysin.SiteCrawlInp
}
type CrawlRes struct {
	JobID int64 `json:"jobId"`
}
