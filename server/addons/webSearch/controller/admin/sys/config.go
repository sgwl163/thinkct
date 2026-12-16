package sys

import (
	"context"

	"hotgo/addons/webSearch/api/admin/config"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
)

var Config = cConfig{}

type cConfig struct{}

func (c *cConfig) List(ctx context.Context, _ *config.ListReq) (*config.ListRes, error) {
	data, err := service.SysConfig().Settings(ctx)
	if err != nil {
		return nil, err
	}
	return &config.ListRes{Groups: data.Groups, Fields: data.Fields, Values: data.Values}, nil
}

func (c *cConfig) Update(ctx context.Context, req *config.UpdateReq) (*config.UpdateRes, error) {
	if err := service.SysConfig().SaveSettings(ctx, &sysin.AddonsSaveSettingsInp{Values: req.Values}); err != nil {
		return nil, err
	}
	return &config.UpdateRes{}, nil
}
