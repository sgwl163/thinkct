// Package webcarousel
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package webcarousel

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/webin"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询站点轮播列表
type ListReq struct {
	g.Meta `path:"/webCarousel/list" method:"get" tags:"站点轮播" summary:"获取站点轮播列表"`
	webin.WebCarouselListInp
}

type ListRes struct {
	form.PageRes
	List []*webin.WebCarouselListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出站点轮播列表
type ExportReq struct {
	g.Meta `path:"/webCarousel/export" method:"get" tags:"站点轮播" summary:"导出站点轮播列表"`
	webin.WebCarouselListInp
}

type ExportRes struct{}

// ViewReq 获取站点轮播指定信息
type ViewReq struct {
	g.Meta `path:"/webCarousel/view" method:"get" tags:"站点轮播" summary:"获取站点轮播指定信息"`
	webin.WebCarouselViewInp
}

type ViewRes struct {
	*webin.WebCarouselViewModel
}

// EditReq 修改/新增站点轮播
type EditReq struct {
	g.Meta `path:"/webCarousel/edit" method:"post" tags:"站点轮播" summary:"修改/新增站点轮播"`
	webin.WebCarouselEditInp
}

type EditRes struct{}

// DeleteReq 删除站点轮播
type DeleteReq struct {
	g.Meta `path:"/webCarousel/delete" method:"post" tags:"站点轮播" summary:"删除站点轮播"`
	webin.WebCarouselDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取站点轮播最大排序
type MaxSortReq struct {
	g.Meta `path:"/webCarousel/maxSort" method:"get" tags:"站点轮播" summary:"获取站点轮播最大排序"`
	webin.WebCarouselMaxSortInp
}

type MaxSortRes struct {
	*webin.WebCarouselMaxSortModel
}

// StatusReq 更新站点轮播状态
type StatusReq struct {
	g.Meta `path:"/webCarousel/status" method:"post" tags:"站点轮播" summary:"更新站点轮播状态"`
	webin.WebCarouselStatusInp
}

type StatusRes struct{}