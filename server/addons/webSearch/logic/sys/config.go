package sys

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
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
	if in == nil {
		return gerror.New("插件配置不能为空")
	}
	for _, field := range []termField{hotTermsField, blockedTermsField} {
		value, ok := in.Values[field.key]
		if !ok {
			continue
		}
		terms, err := field.parse(value, true)
		if err != nil {
			return err
		}
		in.Values[field.key] = strings.Join(terms, "\n")
	}
	in.Name = global.GetSkeleton().Name
	return iservice.SysAddonsConfig().SaveSettings(ctx, in)
}
