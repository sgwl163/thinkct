package admin

import (
	"context"

	"hotgo/addons/webSearch/api/admin/index"
	"hotgo/addons/webSearch/service"
)

var Index = cIndex{}

type cIndex struct{}

func (c *cIndex) Test(ctx context.Context, req *index.TestReq) (*index.TestRes, error) {
	data, err := service.SysIndex().Test(ctx, &req.IndexTestInp)
	if err != nil {
		return nil, err
	}
	return &index.TestRes{IndexTestModel: data}, nil
}
