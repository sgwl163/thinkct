package sys

import (
	"context"
	"hotgo/addons/webSearch/global"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
	iservice "hotgo/internal/service"
)

type sSysConfig struct{}

func init() { service.RegisterSysConfig(&sSysConfig{}) }

func (s *sSysConfig) Settings(ctx context.Context) (*sysin.AddonsSettingsModel, error) {
	return iservice.SysAddonsConfig().Settings(ctx, &sysin.AddonsSettingsInp{Name: global.GetSkeleton().Name})
}

func (s *sSysConfig) SaveSettings(ctx context.Context, in *sysin.AddonsSaveSettingsInp) error {
	in.Name = global.GetSkeleton().Name
	return iservice.SysAddonsConfig().SaveSettings(ctx, in)
}
