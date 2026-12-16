package api

import (
	"context"
	api "hotgo/addons/webSearch/api/api/index"
	"hotgo/addons/webSearch/service"
)

func (c *cIndex) AdInfo(ctx context.Context, req *api.AdInfoReq) (*api.AdInfoRes, error) {
	data, err := service.SysAds().Info(ctx)
	if err != nil {
		return nil, err
	}
	return &api.AdInfoRes{AdInfo: data}, nil
}

func (c *cIndex) AdApply(ctx context.Context, req *api.AdApplyReq) (*api.AdApplyRes, error) {
	data, err := service.SysAds().Apply(ctx, &req.AdApplication)
	if err != nil {
		return nil, err
	}
	return &api.AdApplyRes{AdReceipt: data}, nil
}

func (c *cIndex) AdEvent(ctx context.Context, req *api.AdEventReq) (*api.AdEventRes, error) {
	err := service.SysAds().Event(ctx, &req.AdEvent)
	if err != nil {
		return nil, err
	}
	return &api.AdEventRes{}, nil
}
