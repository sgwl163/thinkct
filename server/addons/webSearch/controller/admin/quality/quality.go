package quality

import (
	"context"
	"hotgo/addons/webSearch/api/admin/quality"
	"hotgo/addons/webSearch/service"
)

var Quality = cQuality{}

type cQuality struct{}

func (c *cQuality) List(ctx context.Context, req *quality.ListReq) (*quality.ListRes, error) {
	result, err := service.SysSearch().Quality(ctx, req.Days)
	if err != nil {
		return nil, err
	}
	return &quality.ListRes{QualityModel: result}, nil
}
