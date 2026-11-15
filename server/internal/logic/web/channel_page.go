package web

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/webin"
)

func (s *sWebChannel) PageView(ctx context.Context, in *webin.ChannelPageViewInp) (*webin.ChannelPageViewModel, error) {
	var channel *entity.WebChannel
	if err := s.Model(ctx).WherePri(in.Id).Scan(&channel); err != nil {
		return nil, gerror.Wrap(err, "获取单页频道失败")
	}
	if channel == nil || channel.Type != consts.WebChannelTypePage {
		return nil, gerror.New("频道不存在或不是单页频道")
	}
	res := new(webin.ChannelPageViewModel)
	if err := dao.WebChannel.Ctx(ctx).Fields(dao.WebChannel.Columns().Content).WherePri(in.Id).Scan(res); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "读取单页内容失败")
	}
	return res, nil
}

func (s *sWebChannel) PageEdit(ctx context.Context, in *webin.ChannelPageEditInp) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var channel *entity.WebChannel
		if err := s.Model(ctx).WherePri(in.Id).LockUpdate().Scan(&channel); err != nil {
			return gerror.Wrap(err, "获取单页频道失败")
		}
		if channel == nil || channel.Type != consts.WebChannelTypePage {
			return gerror.New("频道不存在或不是单页频道")
		}
		cols := dao.WebChannel.Columns()
		_, err := dao.WebChannel.Ctx(ctx).WherePri(in.Id).Data(g.Map{cols.Content: in.Content}).Update()
		if err != nil {
			return gerror.Wrap(err, "保存单页内容失败")
		}
		return nil
	})
}
