// Package openai
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package openai

import (
	"context"
	"fmt"
	"hotgo/addons/openai/dao"
	"hotgo/addons/openai/model/input/openaiin"
	"hotgo/addons/openai/service"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/input/form"
	"hotgo/utility/convert"
	"hotgo/utility/excel"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/gconv"
)

type sOpenaiApp struct{}

func NewOpenaiApp() *sOpenaiApp {
	return &sOpenaiApp{}
}

func init() {
	service.RegisterOpenaiApp(NewOpenaiApp())
}

// Model AI应用ORM模型
func (s *sOpenaiApp) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.OpenaiApp.Ctx(ctx), option...)
}

// List 获取AI应用列表
func (s *sOpenaiApp) List(ctx context.Context, in *openaiin.AppListInp) (list []*openaiin.AppListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(openaiin.AppListModel{})

	// 查询应用ID
	if in.Id > 0 {
		mod = mod.Where(dao.OpenaiApp.Columns().Id, in.Id)
	}

	// 查询状态(1:启用, 2:禁用)
	if in.Status > 0 {
		mod = mod.Where(dao.OpenaiApp.Columns().Status, in.Status)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.OpenaiApp.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderAsc(dao.OpenaiApp.Columns().Sort).OrderDesc(dao.OpenaiApp.Columns().Id)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取AI应用列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出AI应用
func (s *sOpenaiApp) Export(ctx context.Context, in *openaiin.AppListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(openaiin.AppExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出AI应用-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []openaiin.AppExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增AI应用
func (s *sOpenaiApp) Edit(ctx context.Context, in *openaiin.AppEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			if _, err = s.Model(ctx).
				Fields(openaiin.AppUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改AI应用失败，请稍后重试！")
			}
			return
		}

		// 新增
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(openaiin.AppInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增AI应用失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除AI应用
func (s *sOpenaiApp) Delete(ctx context.Context, in *openaiin.AppDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Unscoped().Delete(); err != nil {
		err = gerror.Wrap(err, "删除AI应用失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取AI应用最大排序
func (s *sOpenaiApp) MaxSort(ctx context.Context, in *openaiin.AppMaxSortInp) (res *openaiin.AppMaxSortModel, err error) {
	if err = dao.OpenaiApp.Ctx(ctx).Fields(dao.OpenaiApp.Columns().Sort).OrderDesc(dao.OpenaiApp.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取AI应用最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(openaiin.AppMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取AI应用指定信息
func (s *sOpenaiApp) View(ctx context.Context, in *openaiin.AppViewInp) (res *openaiin.AppViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取AI应用信息，请稍后重试！")
		return
	}
	return
}

// Status 更新AI应用状态
func (s *sOpenaiApp) Status(ctx context.Context, in *openaiin.AppStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.OpenaiApp.Columns().Status: in.Status,
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新AI应用状态失败，请稍后重试！")
		return
	}
	return
}
