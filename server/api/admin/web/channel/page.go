package channel

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/webin"
)

type PageViewReq struct {
	g.Meta `path:"/channel/pageView" method:"get" tags:"栏目管理" summary:"获取单页内容"`
	webin.ChannelPageViewInp
}
type PageViewRes struct{ *webin.ChannelPageViewModel }

type PageEditReq struct {
	g.Meta `path:"/channel/pageEdit" method:"post" tags:"栏目管理" summary:"保存单页内容"`
	webin.ChannelPageEditInp
}
type PageEditRes struct{}
