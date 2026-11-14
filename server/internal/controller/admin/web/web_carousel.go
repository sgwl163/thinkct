// Package web
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package web

import (
	"context"
	"hotgo/api/admin/web/webcarousel"
	"hotgo/internal/model/input/webin"
	"hotgo/internal/service"
)

var (
	WebCarousel = cWebCarousel{}
)

type cWebCarousel struct{}

// List 查看站点轮播列表
func (c *cWebCarousel) List(ctx context.Context, req *webcarousel.ListReq) (res *webcarousel.ListRes, err error) {
	list, totalCount, err := service.WebWebCarousel().List(ctx, &req.WebCarouselListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*webin.WebCarouselListModel{}
	}

	res = new(webcarousel.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出站点轮播列表
func (c *cWebCarousel) Export(ctx context.Context, req *webcarousel.ExportReq) (res *webcarousel.ExportRes, err error) {
	err = service.WebWebCarousel().Export(ctx, &req.WebCarouselListInp)
	return
}

// Edit 更新站点轮播
func (c *cWebCarousel) Edit(ctx context.Context, req *webcarousel.EditReq) (res *webcarousel.EditRes, err error) {
	err = service.WebWebCarousel().Edit(ctx, &req.WebCarouselEditInp)
	return
}

// MaxSort 获取站点轮播最大排序
func (c *cWebCarousel) MaxSort(ctx context.Context, req *webcarousel.MaxSortReq) (res *webcarousel.MaxSortRes, err error) {
	data, err := service.WebWebCarousel().MaxSort(ctx, &req.WebCarouselMaxSortInp)
	if err != nil {
		return
	}

	res = new(webcarousel.MaxSortRes)
	res.WebCarouselMaxSortModel = data
	return
}

// View 获取指定站点轮播信息
func (c *cWebCarousel) View(ctx context.Context, req *webcarousel.ViewReq) (res *webcarousel.ViewRes, err error) {
	data, err := service.WebWebCarousel().View(ctx, &req.WebCarouselViewInp)
	if err != nil {
		return
	}

	res = new(webcarousel.ViewRes)
	res.WebCarouselViewModel = data
	return
}

// Delete 删除站点轮播
func (c *cWebCarousel) Delete(ctx context.Context, req *webcarousel.DeleteReq) (res *webcarousel.DeleteRes, err error) {
	err = service.WebWebCarousel().Delete(ctx, &req.WebCarouselDeleteInp)
	return
}

// Status 更新站点轮播状态
func (c *cWebCarousel) Status(ctx context.Context, req *webcarousel.StatusReq) (res *webcarousel.StatusRes, err error) {
	err = service.WebWebCarousel().Status(ctx, &req.WebCarouselStatusInp)
	return
}