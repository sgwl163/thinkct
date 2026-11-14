// Package web
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package web

import (
	"context"
	"fmt"
	"hotgo/internal/dao"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/webin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/gconv"
)

type sWebWebCarousel struct{}

func NewWebWebCarousel() *sWebWebCarousel {
	return &sWebWebCarousel{}
}

func init() {
	service.RegisterWebWebCarousel(NewWebWebCarousel())
}

// Model 站点轮播ORM模型
func (s *sWebWebCarousel) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.WebCarousel.Ctx(ctx), option...)
}

// List 获取站点轮播列表
func (s *sWebWebCarousel) List(ctx context.Context, in *webin.WebCarouselListInp) (list []*webin.WebCarouselListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(webin.WebCarouselListModel{})

	// 查询轮播ID
	if in.Id > 0 {
		mod = mod.Where(dao.WebCarousel.Columns().Id, in.Id)
	}

	// 查询状态
	if in.Status > 0 {
		mod = mod.Where(dao.WebCarousel.Columns().Status, in.Status)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.WebCarousel.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderAsc(dao.WebCarousel.Columns().Sort).OrderDesc(dao.WebCarousel.Columns().Id)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取站点轮播列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出站点轮播
func (s *sWebWebCarousel) Export(ctx context.Context, in *webin.WebCarouselListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(webin.WebCarouselExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出站点轮播-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []webin.WebCarouselExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增站点轮播
func (s *sWebWebCarousel) Edit(ctx context.Context, in *webin.WebCarouselEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			if _, err = s.Model(ctx).
				Fields(webin.WebCarouselUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改站点轮播失败，请稍后重试！")
			}
			return
		}

		// 新增
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(webin.WebCarouselInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增站点轮播失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除站点轮播
func (s *sWebWebCarousel) Delete(ctx context.Context, in *webin.WebCarouselDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Unscoped().Delete(); err != nil {
		err = gerror.Wrap(err, "删除站点轮播失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取站点轮播最大排序
func (s *sWebWebCarousel) MaxSort(ctx context.Context, in *webin.WebCarouselMaxSortInp) (res *webin.WebCarouselMaxSortModel, err error) {
	if err = dao.WebCarousel.Ctx(ctx).Fields(dao.WebCarousel.Columns().Sort).OrderDesc(dao.WebCarousel.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取站点轮播最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(webin.WebCarouselMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取站点轮播指定信息
func (s *sWebWebCarousel) View(ctx context.Context, in *webin.WebCarouselViewInp) (res *webin.WebCarouselViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取站点轮播信息，请稍后重试！")
		return
	}
	return
}

// Status 更新站点轮播状态
func (s *sWebWebCarousel) Status(ctx context.Context, in *webin.WebCarouselStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.WebCarousel.Columns().Status: in.Status,
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新站点轮播状态失败，请稍后重试！")
		return
	}
	return
}