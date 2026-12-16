package api

import (
	"context"

	"hotgo/addons/webSearch/api/api/index"
	"hotgo/addons/webSearch/service"
)

func (c *cIndex) Search(ctx context.Context, req *index.SearchReq) (*index.SearchRes, error) {
	data, err := service.SysSearch().PublicSearch(ctx, &req.SearchInp)
	if err != nil {
		return nil, err
	}
	return &index.SearchRes{SearchModel: data}, nil
}

func (c *cIndex) Click(ctx context.Context, req *index.ClickReq) (*index.ClickRes, error) {
	if err := service.SysSearch().Click(ctx, &req.ClickInp); err != nil {
		return nil, err
	}
	return &index.ClickRes{}, nil
}
