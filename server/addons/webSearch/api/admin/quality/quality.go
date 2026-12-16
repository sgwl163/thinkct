package quality

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type ListReq struct {
	g.Meta `path:"/quality/list" method:"get" tags:"搜索质量" summary:"汇总搜索及点击情况"`
	Days   int `json:"days" d:"7"`
}
type ListRes struct{ *sysin.QualityModel }
