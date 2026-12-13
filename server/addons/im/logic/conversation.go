// Package im
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 2.18.9
package im

import (
	"context"
	"fmt"
	"hotgo/addons/im/dao"
	"hotgo/addons/im/model/input/imin"
	"hotgo/addons/im/service"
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

type sImConversation struct{}

func NewImConversation() *sImConversation {
	return &sImConversation{}
}

func init() {
	service.RegisterImConversation(NewImConversation())
}

// Model 会话列表管理ORM模型
func (s *sImConversation) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.ImConversation.Ctx(ctx), option...)
}

// List 获取会话列表管理列表
func (s *sImConversation) List(ctx context.Context, in *imin.ConversationListInp) (list []*imin.ConversationListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(imin.ConversationListModel{})

	// 查询会话ID
	if in.Id > 0 {
		mod = mod.Where(dao.ImConversation.Columns().Id, in.Id)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.ImConversation.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderDesc(dao.ImConversation.Columns().Id)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取会话列表管理列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出会话列表管理
func (s *sImConversation) Export(ctx context.Context, in *imin.ConversationListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(imin.ConversationExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出会话列表管理-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []imin.ConversationExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增会话列表管理
func (s *sImConversation) Edit(ctx context.Context, in *imin.ConversationEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			if _, err = s.Model(ctx).
				Fields(imin.ConversationUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改会话列表管理失败，请稍后重试！")
			}
			return
		}

		// 新增
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(imin.ConversationInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增会话列表管理失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除会话列表管理
func (s *sImConversation) Delete(ctx context.Context, in *imin.ConversationDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Unscoped().Delete(); err != nil {
		err = gerror.Wrap(err, "删除会话列表管理失败，请稍后重试！")
		return
	}
	return
}

// View 获取会话列表管理指定信息
func (s *sImConversation) View(ctx context.Context, in *imin.ConversationViewInp) (res *imin.ConversationViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取会话列表管理信息，请稍后重试！")
		return
	}
	return
}
