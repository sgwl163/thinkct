package home

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/api/home/index"
	"hotgo/internal/model"
	"hotgo/internal/service"
)

var Index = cIndex{}

type cIndex struct{}

func (c *cIndex) Index(ctx context.Context, _ *index.IndexReq) (*index.IndexRes, error) {
	service.View().RenderTpl(ctx, "home/index.html", model.View{Data: g.Map{
		"name":  "webSearch",
		"label": "搜索引擎",
	}})
	return nil, nil
}
