package webin

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/microcosm-cc/bluemonday"
)

var channelPageHTMLPolicy = bluemonday.UGCPolicy()

type ChannelPageViewInp struct {
	Id int `json:"id" v:"required|min:1#频道ID不能为空|频道ID不正确" dc:"频道ID"`
}

func (in *ChannelPageViewInp) Filter(ctx context.Context) error {
	if in.Id <= 0 {
		return gerror.New("频道ID不正确")
	}
	return nil
}

type ChannelPageViewModel struct {
	Content string `json:"content" dc:"单页富文本内容"`
}

type ChannelPageEditInp struct {
	Id      int    `json:"id" v:"required|min:1#频道ID不能为空|频道ID不正确" dc:"频道ID"`
	Content string `json:"content" dc:"单页富文本内容，允许清空"`
}

func (in *ChannelPageEditInp) Filter(ctx context.Context) error {
	if in.Id <= 0 {
		return gerror.New("频道ID不正确")
	}
	in.Content = channelPageHTMLPolicy.Sanitize(in.Content)
	return nil
}
