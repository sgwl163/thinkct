// Package forum
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package sys

import (
	"context"
	"fmt"
	"hotgo/addons/forum/dao"
	"hotgo/addons/forum/model/input/forumin"
	"hotgo/addons/forum/service"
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

type sForumComment struct{}

func NewForumComment() *sForumComment {
	return &sForumComment{}
}

func init() {
	service.RegisterForumComment(NewForumComment())
}

// Model 评论管理ORM模型
func (s *sForumComment) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.ForumComment.Ctx(ctx), option...)
}

// List 获取评论管理列表
func (s *sForumComment) List(ctx context.Context, in *forumin.CommentListInp) (list []*forumin.CommentListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(forumin.CommentListModel{})

	// 查询评论ID
	if in.Id > 0 {
		mod = mod.Where(dao.ForumComment.Columns().Id, in.Id)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.ForumComment.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderDesc(dao.ForumComment.Columns().Id)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取评论管理列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出评论管理
func (s *sForumComment) Export(ctx context.Context, in *forumin.CommentListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(forumin.CommentExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出评论管理-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []forumin.CommentExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增评论管理
func (s *sForumComment) Edit(ctx context.Context, in *forumin.CommentEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			if _, err = s.Model(ctx).
				Fields(forumin.CommentUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改评论管理失败，请稍后重试！")
			}
			return
		}

		// 新增
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(forumin.CommentInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增评论管理失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除评论管理
func (s *sForumComment) Delete(ctx context.Context, in *forumin.CommentDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Unscoped().Delete(); err != nil {
		err = gerror.Wrap(err, "删除评论管理失败，请稍后重试！")
		return
	}
	return
}

// View 获取评论管理指定信息
func (s *sForumComment) View(ctx context.Context, in *forumin.CommentViewInp) (res *forumin.CommentViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取评论管理信息，请稍后重试！")
		return
	}
	return
}
