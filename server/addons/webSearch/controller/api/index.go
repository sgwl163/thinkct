package api

import (
	"context"

	"hotgo/addons/webSearch/api/api/index"
	"hotgo/addons/webSearch/service"
)

var Index = cIndex{}

type cIndex struct{}

var _ interface {
	Search(context.Context, *index.SearchReq) (*index.SearchRes, error)
	Images(context.Context, *index.ImagesReq) (*index.ImagesRes, error)
} = (*cIndex)(nil)

func (c *cIndex) Test(ctx context.Context, req *index.TestReq) (*index.TestRes, error) {
	data, err := service.SysIndex().Test(ctx, &req.IndexTestInp)
	if err != nil {
		return nil, err
	}
	return &index.TestRes{IndexTestModel: data}, nil
}
