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
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/hgorm"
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

	"hotgo/utility/tree"
)

type sWebNavMenu struct{}

func NewWebNavMenu() *sWebNavMenu {
	return &sWebNavMenu{}
}

func init() {
	service.RegisterWebNavMenu(NewWebNavMenu())
}

// Model 导航菜单ORM模型
func (s *sWebNavMenu) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.WebNavMenu.Ctx(ctx), option...)
}

// List 获取导航菜单列表
func (s *sWebNavMenu) List(ctx context.Context, in *webin.NavMenuListInp) (list []*webin.NavMenuListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(webin.NavMenuListModel{})

	// 查询导航ID
	if in.Id > 0 {
		mod = mod.Where(dao.WebNavMenu.Columns().Id, in.Id)
	}

	// 查询上级ID
	if in.Pid > 0 {
		mod = mod.Where(dao.WebNavMenu.Columns().Pid, in.Pid)
	}

	// 查询状态
	if in.Status > 0 {
		mod = mod.Where(dao.WebNavMenu.Columns().Status, in.Status)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.WebNavMenu.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 树形列表判断是否需要分页
	if in.Pagination {
		mod = mod.Page(in.Page, in.PerPage)
	}

	// 排序
	mod = mod.OrderAsc(dao.WebNavMenu.Columns().Sort).OrderDesc(dao.WebNavMenu.Columns().Id)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取导航菜单列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出导航菜单
func (s *sWebNavMenu) Export(ctx context.Context, in *webin.NavMenuListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(webin.NavMenuExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出导航菜单-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []webin.NavMenuExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增导航菜单
func (s *sWebNavMenu) Edit(ctx context.Context, in *webin.NavMenuEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		in.Pid, in.Level, in.Tree, err = hgorm.AutoUpdateTree(ctx, &dao.WebNavMenu, in.Id, in.Pid)
		if err != nil {
			return err
		}
		// 修改
		if in.Id > 0 {
			if _, err = s.Model(ctx).
				Fields(webin.NavMenuUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改导航菜单失败，请稍后重试！")
			}
			return
		}

		// 新增
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(webin.NavMenuInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增导航菜单失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除导航菜单
func (s *sWebNavMenu) Delete(ctx context.Context, in *webin.NavMenuDeleteInp) (err error) {
	count, err := dao.WebNavMenu.Ctx(ctx).Where(dao.WebNavMenu.Columns().Pid, in.Id).Count()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}
	if count > 0 {
		return gerror.New("请先删除该导航菜单下的所有下级！")
	}

	if _, err = s.Model(ctx).WherePri(in.Id).Unscoped().Delete(); err != nil {
		err = gerror.Wrap(err, "删除导航菜单失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取导航菜单最大排序
func (s *sWebNavMenu) MaxSort(ctx context.Context, in *webin.NavMenuMaxSortInp) (res *webin.NavMenuMaxSortModel, err error) {
	if err = dao.WebNavMenu.Ctx(ctx).Fields(dao.WebNavMenu.Columns().Sort).OrderDesc(dao.WebNavMenu.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取导航菜单最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(webin.NavMenuMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取导航菜单指定信息
func (s *sWebNavMenu) View(ctx context.Context, in *webin.NavMenuViewInp) (res *webin.NavMenuViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取导航菜单信息，请稍后重试！")
		return
	}
	return
}

// Status 更新导航菜单状态
func (s *sWebNavMenu) Status(ctx context.Context, in *webin.NavMenuStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.WebNavMenu.Columns().Status: in.Status,
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新导航菜单状态失败，请稍后重试！")
		return
	}
	return
}

// TreeOption 获取导航菜单关系树选项
func (s *sWebNavMenu) TreeOption(ctx context.Context) (nodes []tree.Node, err error) {
	var models []*webin.NavMenuTreeOption
	if err = s.Model(ctx).Fields(webin.NavMenuTreeOption{}).OrderAsc(dao.WebNavMenu.Columns().Pid).OrderAsc(dao.WebNavMenu.Columns().Sort).OrderDesc(dao.WebNavMenu.Columns().Id).Scan(&models); err != nil {
		err = gerror.Wrap(err, "获取导航菜单关系树选项失败！")
		return
	}
	nodes = make([]tree.Node, len(models))
	for i, v := range models {
		nodes[i] = v
	}
	return tree.ListToTree(0, nodes)
}