package index

import "github.com/gogf/gf/v2/frame/g"

type IndexReq struct {
	g.Meta `path:"/index" method:"get" tags:"搜索引擎" summary:"插件前台首页"`
}

type IndexRes struct {
	g.Meta `mime:"text/html" type:"string" example:"<html/>"`
}
