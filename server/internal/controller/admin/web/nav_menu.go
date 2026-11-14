// Package web
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package web

import (
	"context"
	"hotgo/api/admin/web/navmenu"
	"hotgo/internal/model/input/webin"
	"hotgo/internal/service"
)

var (
	NavMenu = cNavMenu{}
)

type cNavMenu struct{}

// List 查看导航菜单列表
func (c *cNavMenu) List(ctx context.Context, req *navmenu.ListReq) (res *navmenu.ListRes, err error) {
	list, totalCount, err := service.WebNavMenu().List(ctx, &req.NavMenuListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*webin.NavMenuListModel{}
	}

	res = new(navmenu.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出导航菜单列表
func (c *cNavMenu) Export(ctx context.Context, req *navmenu.ExportReq) (res *navmenu.ExportRes, err error) {
	err = service.WebNavMenu().Export(ctx, &req.NavMenuListInp)
	return
}

// Edit 更新导航菜单
func (c *cNavMenu) Edit(ctx context.Context, req *navmenu.EditReq) (res *navmenu.EditRes, err error) {
	err = service.WebNavMenu().Edit(ctx, &req.NavMenuEditInp)
	return
}

// MaxSort 获取导航菜单最大排序
func (c *cNavMenu) MaxSort(ctx context.Context, req *navmenu.MaxSortReq) (res *navmenu.MaxSortRes, err error) {
	data, err := service.WebNavMenu().MaxSort(ctx, &req.NavMenuMaxSortInp)
	if err != nil {
		return
	}

	res = new(navmenu.MaxSortRes)
	res.NavMenuMaxSortModel = data
	return
}

// View 获取指定导航菜单信息
func (c *cNavMenu) View(ctx context.Context, req *navmenu.ViewReq) (res *navmenu.ViewRes, err error) {
	data, err := service.WebNavMenu().View(ctx, &req.NavMenuViewInp)
	if err != nil {
		return
	}

	res = new(navmenu.ViewRes)
	res.NavMenuViewModel = data
	return
}

// Delete 删除导航菜单
func (c *cNavMenu) Delete(ctx context.Context, req *navmenu.DeleteReq) (res *navmenu.DeleteRes, err error) {
	err = service.WebNavMenu().Delete(ctx, &req.NavMenuDeleteInp)
	return
}

// Status 更新导航菜单状态
func (c *cNavMenu) Status(ctx context.Context, req *navmenu.StatusReq) (res *navmenu.StatusRes, err error) {
	err = service.WebNavMenu().Status(ctx, &req.NavMenuStatusInp)
	return
}

// TreeOption 获取导航菜单关系树选项
func (c *cNavMenu) TreeOption(ctx context.Context, req *navmenu.TreeOptionReq) (res *navmenu.TreeOptionRes, err error) {
	data, err := service.WebNavMenu().TreeOption(ctx)
	if err != nil {
		return nil, err
	}

	if len(data) > 0 {
		res = (*navmenu.TreeOptionRes)(&data)
	} else {
		temp := make(navmenu.TreeOptionRes, 0)
		res = &temp
	}
	return
}