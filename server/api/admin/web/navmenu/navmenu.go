// Package navmenu
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package navmenu

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/webin"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询导航菜单列表
type ListReq struct {
	g.Meta `path:"/navMenu/list" method:"get" tags:"导航菜单" summary:"获取导航菜单列表"`
	webin.NavMenuListInp
}

type ListRes struct {
	form.PageRes
	List []*webin.NavMenuListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出导航菜单列表
type ExportReq struct {
	g.Meta `path:"/navMenu/export" method:"get" tags:"导航菜单" summary:"导出导航菜单列表"`
	webin.NavMenuListInp
}

type ExportRes struct{}

// ViewReq 获取导航菜单指定信息
type ViewReq struct {
	g.Meta `path:"/navMenu/view" method:"get" tags:"导航菜单" summary:"获取导航菜单指定信息"`
	webin.NavMenuViewInp
}

type ViewRes struct {
	*webin.NavMenuViewModel
}

// EditReq 修改/新增导航菜单
type EditReq struct {
	g.Meta `path:"/navMenu/edit" method:"post" tags:"导航菜单" summary:"修改/新增导航菜单"`
	webin.NavMenuEditInp
}

type EditRes struct{}

// DeleteReq 删除导航菜单
type DeleteReq struct {
	g.Meta `path:"/navMenu/delete" method:"post" tags:"导航菜单" summary:"删除导航菜单"`
	webin.NavMenuDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取导航菜单最大排序
type MaxSortReq struct {
	g.Meta `path:"/navMenu/maxSort" method:"get" tags:"导航菜单" summary:"获取导航菜单最大排序"`
	webin.NavMenuMaxSortInp
}

type MaxSortRes struct {
	*webin.NavMenuMaxSortModel
}

// StatusReq 更新导航菜单状态
type StatusReq struct {
	g.Meta `path:"/navMenu/status" method:"post" tags:"导航菜单" summary:"更新导航菜单状态"`
	webin.NavMenuStatusInp
}

type StatusRes struct{}

// TreeOptionReq 获取导航菜单关系树选项
type TreeOptionReq struct {
	g.Meta `path:"/navMenu/treeOption" method:"get" tags:"导航菜单" summary:"获取导航菜单关系树选项"`
}

type TreeOptionRes []tree.Node