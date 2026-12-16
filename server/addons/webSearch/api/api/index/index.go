package index

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type TestReq struct {
	g.Meta `path:"/index/test" method:"get" tags:"搜索引擎" summary:"测试插件公开 API"`
	sysin.IndexTestInp
}

type TestRes struct {
	*sysin.IndexTestModel
}
