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
)

// WebCarouselUpdateFields 修改站点轮播字段过滤
type WebCarouselUpdateFields struct {
	Title       string `json:"title"       dc:"标题"`
	Description string `json:"description" dc:"描述"`
	CtaText     string `json:"ctaText"     dc:"按钮文字"`
	CtaLink     string `json:"ctaLink"     dc:"按钮链接"`
	Color       string `json:"color"       dc:"配色主题"`
	Image       string `json:"image"       dc:"图片"`
	Alt         string `json:"alt"         dc:"图片替代文本"`
	AspectRatio string `json:"aspectRatio" dc:"图片宽高比"`
	ShowTitle   int    `json:"showTitle"   dc:"是否显示标题内容"`
	Sort        int    `json:"sort"        dc:"排序"`
	Status      int    `json:"status"      dc:"状态"`
}

// WebCarouselInsertFields 新增站点轮播字段过滤
type WebCarouselInsertFields struct {
	Title       string `json:"title"       dc:"标题"`
	Description string `json:"description" dc:"描述"`
	CtaText     string `json:"ctaText"     dc:"按钮文字"`
	CtaLink     string `json:"ctaLink"     dc:"按钮链接"`
	Color       string `json:"color"       dc:"配色主题"`
	Image       string `json:"image"       dc:"图片"`
	Alt         string `json:"alt"         dc:"图片替代文本"`
	AspectRatio string `json:"aspectRatio" dc:"图片宽高比"`
	ShowTitle   int    `json:"showTitle"   dc:"是否显示标题内容"`
	Sort        int    `json:"sort"        dc:"排序"`
	Status      int    `json:"status"      dc:"状态"`
}

// WebCarouselEditInp 修改/新增站点轮播
type WebCarouselEditInp struct {
	entity.WebCarousel
	ShowTitle int `json:"showTitle" orm:"show_title" d:"1" v:"in:0,1#标题显示开关值不正确" dc:"是否显示标题内容"`
}

func (in *WebCarouselEditInp) Filter(ctx context.Context) (err error) {
	// 验证标题
	if err := g.Validator().Rules("required").Data(in.Title).Messages("标题不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	// 验证图片
	if err := g.Validator().Rules("required").Data(in.Image).Messages("图片不能为空").Run(ctx); err != nil {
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

type WebCarouselEditModel struct{}

// WebCarouselDeleteInp 删除站点轮播
type WebCarouselDeleteInp struct {
	Id interface{} `json:"id" v:"required#轮播ID不能为空" dc:"轮播ID"`
}

func (in *WebCarouselDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type WebCarouselDeleteModel struct{}

// WebCarouselViewInp 获取指定站点轮播信息
type WebCarouselViewInp struct {
	Id int64 `json:"id" v:"required#轮播ID不能为空" dc:"轮播ID"`
}

func (in *WebCarouselViewInp) Filter(ctx context.Context) (err error) {
	return
}

type WebCarouselViewModel struct {
	entity.WebCarousel
	ShowTitle int `json:"showTitle" orm:"show_title" dc:"是否显示标题内容"`
}

// WebCarouselListInp 获取站点轮播列表
type WebCarouselListInp struct {
	form.PageReq
	Id        int64         `json:"id"        dc:"轮播ID"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
}

func (in *WebCarouselListInp) Filter(ctx context.Context) (err error) {
	return
}

type WebCarouselListModel struct {
	Id          int64       `json:"id"          dc:"轮播ID"`
	Image       string      `json:"image"       dc:"图片"`
	Title       string      `json:"title"       dc:"标题"`
	CtaText     string      `json:"ctaText"     dc:"按钮文字"`
	Color       string      `json:"color"       dc:"配色主题"`
	Alt         string      `json:"alt"         dc:"图片替代文本"`
	AspectRatio string      `json:"aspectRatio" dc:"图片宽高比"`
	ShowTitle   int         `json:"showTitle"   dc:"是否显示标题内容"`
	Sort        int         `json:"sort"        dc:"排序"`
	Status      int         `json:"status"      dc:"状态"`
	CreatedAt   *gtime.Time `json:"createdAt"   dc:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   dc:"更新时间"`
}

// WebCarouselExportModel 导出站点轮播
type WebCarouselExportModel struct {
	Id          int64       `json:"id"          dc:"轮播ID"`
	Title       string      `json:"title"       dc:"标题"`
	CtaText     string      `json:"ctaText"     dc:"按钮文字"`
	Color       string      `json:"color"       dc:"配色主题"`
	Alt         string      `json:"alt"         dc:"图片替代文本"`
	AspectRatio string      `json:"aspectRatio" dc:"图片宽高比"`
	ShowTitle   int         `json:"showTitle"   dc:"是否显示标题内容"`
	Sort        int         `json:"sort"        dc:"排序"`
	Status      int         `json:"status"      dc:"状态"`
	CreatedAt   *gtime.Time `json:"createdAt"   dc:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   dc:"更新时间"`
}

// WebCarouselMaxSortInp 获取站点轮播最大排序
type WebCarouselMaxSortInp struct{}

func (in *WebCarouselMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type WebCarouselMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// WebCarouselStatusInp 更新站点轮播状态
type WebCarouselStatusInp struct {
	Id     int64 `json:"id" v:"required#轮播ID不能为空" dc:"轮播ID"`
	Status int   `json:"status" dc:"状态"`
}

func (in *WebCarouselStatusInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		err = gerror.New("轮播ID不能为空")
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

type WebCarouselStatusModel struct{}
