// Package webin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package webin

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/utility/tree"
)

// NavMenuUpdateFields 修改导航菜单字段过滤
type NavMenuUpdateFields struct {
	Pid      int64  `json:"pid"      dc:"上级ID"`
	Level    int    `json:"level"    dc:"关系树级别"`
	Tree     string `json:"tree"     dc:"关系树"`
	Name     string `json:"name"     dc:"导航名称"`
	Url      string `json:"url"      dc:"链接地址"`
	Image    string `json:"image"    dc:"图片"`
	ImageAlt string `json:"imageAlt" dc:"图片替代文本"`
	Sort     int    `json:"sort"     dc:"排序"`
	Status   int    `json:"status"   dc:"状态"`
}

// NavMenuInsertFields 新增导航菜单字段过滤
type NavMenuInsertFields struct {
	Pid      int64  `json:"pid"      dc:"上级ID"`
	Level    int    `json:"level"    dc:"关系树级别"`
	Tree     string `json:"tree"     dc:"关系树"`
	Name     string `json:"name"     dc:"导航名称"`
	Url      string `json:"url"      dc:"链接地址"`
	Image    string `json:"image"    dc:"图片"`
	ImageAlt string `json:"imageAlt" dc:"图片替代文本"`
	Sort     int    `json:"sort"     dc:"排序"`
	Status   int    `json:"status"   dc:"状态"`
}

// NavMenuEditInp 修改/新增导航菜单
type NavMenuEditInp struct {
	entity.WebNavMenu
}

func (in *NavMenuEditInp) Filter(ctx context.Context) (err error) {
	// 验证导航名称
	if err := g.Validator().Rules("required").Data(in.Name).Messages("导航名称不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	// 验证链接地址
	if err := g.Validator().Rules("required").Data(in.Url).Messages("链接地址不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	// 验证排序
	if err := g.Validator().Rules("required").Data(in.Sort).Messages("排序不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	// 验证状态
	if err := g.Validator().Rules("required").Data(in.Status).Messages("状态不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	if err := g.Validator().Rules("in:1,2").Data(in.Status).Messages("状态值不正确").Run(ctx); err != nil {
		return err.Current()
	}
	return
}

type NavMenuEditModel struct{}

// NavMenuDeleteInp 删除导航菜单
type NavMenuDeleteInp struct {
	Id interface{} `json:"id" v:"required#导航ID不能为空" dc:"导航ID"`
}

func (in *NavMenuDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type NavMenuDeleteModel struct{}

// NavMenuViewInp 获取指定导航菜单信息
type NavMenuViewInp struct {
	Id int64 `json:"id" v:"required#导航ID不能为空" dc:"导航ID"`
}

func (in *NavMenuViewInp) Filter(ctx context.Context) (err error) {
	return
}

type NavMenuViewModel struct {
	entity.WebNavMenu
}

// NavMenuListInp 获取导航菜单列表
type NavMenuListInp struct {
	form.PageReq
	Id        int64         `json:"id"        dc:"导航ID"`
	Pid       int64         `json:"pid"       dc:"上级ID"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
}

func (in *NavMenuListInp) Filter(ctx context.Context) (err error) {
	return
}

type NavMenuListModel struct {
	Id        int64       `json:"id"        dc:"导航ID"`
	Pid       int64       `json:"pid"       dc:"上级ID"`
	Name      string      `json:"name"      dc:"导航名称"`
	Url       string      `json:"url"       dc:"链接地址"`
	Image     string      `json:"image"     dc:"图片"`
	ImageAlt  string      `json:"imageAlt"  dc:"图片替代文本"`
	Sort      int         `json:"sort"      dc:"排序"`
	Status    int         `json:"status"    dc:"状态"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" dc:"更新时间"`
}

// NavMenuExportModel 导出导航菜单
type NavMenuExportModel struct {
	Id        int64       `json:"id"        dc:"导航ID"`
	Pid       int64       `json:"pid"       dc:"上级ID"`
	Name      string      `json:"name"      dc:"导航名称"`
	ImageAlt  string      `json:"imageAlt"  dc:"图片替代文本"`
	Sort      int         `json:"sort"      dc:"排序"`
	Status    int         `json:"status"    dc:"状态"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" dc:"更新时间"`
}

// NavMenuMaxSortInp 获取导航菜单最大排序
type NavMenuMaxSortInp struct{}

func (in *NavMenuMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type NavMenuMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// NavMenuStatusInp 更新导航菜单状态
type NavMenuStatusInp struct {
	Id     int64 `json:"id" v:"required#导航ID不能为空" dc:"导航ID"`
	Status int   `json:"status" dc:"状态"`
}

func (in *NavMenuStatusInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		err = gerror.New("导航ID不能为空")
		return
	}

	if in.Status <= 0 {
		err = gerror.New("状态不能为空")
		return
	}

	if !validate.InSlice(consts.StatusSlice, in.Status) {
		err = gerror.New("状态不正确")
		return
	}
	return
}

type NavMenuStatusModel struct{}

// NavMenuTreeOption 关系树选项
type NavMenuTreeOption struct {
	Id   int64  `json:"id"   dc:"导航ID"`
	Pid  int64  `json:"pid"  dc:"上级ID"`
	Name string `json:"name" dc:"导航名称"`

	Children []tree.Node `json:"children"  dc:"子节点"`
}

// ID 获取节点ID
func (t *NavMenuTreeOption) ID() int64 {
	return t.Id
}

// PID 获取父级节点ID
func (t *NavMenuTreeOption) PID() int64 {
	return t.Pid
}

// SetChildren 设置子节点数据
func (t *NavMenuTreeOption) SetChildren(children []tree.Node) {
	t.Children = children
}