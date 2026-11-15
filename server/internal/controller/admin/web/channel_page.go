package web

import (
	"context"
	"hotgo/api/admin/web/channel"
	"hotgo/internal/service"
)

func (c *cChannel) PageView(ctx context.Context, req *channel.PageViewReq) (res *channel.PageViewRes, err error) {
	data, err := service.WebChannel().PageView(ctx, &req.ChannelPageViewInp)
	if err != nil {
		return nil, err
	}
	return &channel.PageViewRes{ChannelPageViewModel: data}, nil
}

func (c *cChannel) PageEdit(ctx context.Context, req *channel.PageEditReq) (res *channel.PageEditRes, err error) {
	err = service.WebChannel().PageEdit(ctx, &req.ChannelPageEditInp)
	return
}
