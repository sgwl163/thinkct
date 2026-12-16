package sys

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"hotgo/addons/webSearch/api/admin/home"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

var Home = cHome{}

type cHome struct{}

func (c *cHome) List(ctx context.Context, _ *home.ListReq) (*home.ListRes, error) {
	module, ok := addons.LookupModule("webSearch")
	if !ok {
		return nil, gerror.New("插件模块未注册")
	}
	skeleton := module.GetSkeleton()
	settings, err := service.SysAddonsConfig().GetSettings(ctx, "webSearch")
	if err != nil {
		return nil, err
	}
	return &home.ListRes{
		Name: skeleton.Name, Label: skeleton.Label, Version: skeleton.Version, Author: skeleton.Author, Brief: skeleton.Brief,
		DisplayTitle:      settingString(settings, "displayTitle", "插件首页"),
		WelcomeMessage:    settingString(settings, "welcomeMessage", "欢迎使用本插件"),
		ShowWelcome:       settingBool(settings, "showWelcome", true),
		ShowPluginInfo:    settingBool(settings, "showPluginInfo", true),
		ShowRefreshButton: settingBool(settings, "showRefreshButton", true),
		WelcomeType:       settingChoice(settings, "welcomeType", "info", map[string]bool{"info": true, "success": true, "warning": true}),
		RefreshButtonText: settingString(settings, "refreshButtonText", "刷新信息"),
		FooterText:        settingString(settings, "footerText", ""),
	}, nil
}

func settingString(values map[string]any, key, fallback string) string {
	value, ok := values[key].(string)
	if !ok || value == "" {
		return fallback
	}
	return value
}
func settingBool(values map[string]any, key string, fallback bool) bool {
	value, ok := values[key].(bool)
	if !ok {
		return fallback
	}
	return value
}
func settingChoice(values map[string]any, key, fallback string, allowed map[string]bool) string {
	value := settingString(values, key, fallback)
	if !allowed[value] {
		return fallback
	}
	return value
}
