package index

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type SearchReq struct {
	g.Meta `path:"/search" method:"post" tags:"网页搜索" summary:"搜索已收录网页"`
	sysin.SearchInp
}

type SearchRes struct{ *sysin.SearchModel }

type ClickReq struct {
	g.Meta `path:"/click" method:"post" tags:"网页搜索" summary:"记录搜索结果点击"`
	sysin.ClickInp
}
type ClickRes struct{}
