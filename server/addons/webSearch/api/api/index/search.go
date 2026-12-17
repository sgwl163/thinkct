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

type ImagesReq struct {
	g.Meta `path:"/images" method:"post" tags:"网页搜索" summary:"按关键词搜索已收录图片"`
	sysin.SearchInp
}

type ImagesRes struct{ *sysin.ImageSearchModel }

type GetHotTermsReq struct {
	g.Meta `path:"/hot-terms" method:"get" tags:"网页搜索" summary:"获取公开热搜词"`
}
type GetHotTermsRes struct {
	HotTerms []string `json:"hotTerms"`
}

type ClickReq struct {
	g.Meta `path:"/click" method:"post" tags:"网页搜索" summary:"记录搜索结果点击"`
	sysin.ClickInp
}
type ClickRes struct{}
