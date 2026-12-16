package index

import "github.com/gogf/gf/v2/frame/g"

type IndexReq struct {
	g.Meta `path:"/index" method:"get" tags:"搜索引擎" summary:"插件 WebSocket 连接入口"`
}

type IndexRes struct{}
