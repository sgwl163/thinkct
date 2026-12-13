package sys

import (
	"context"
	"hotgo/internal/library/contexts"
	"hotgo/internal/service"
)

// ActionPermissions 与 AdminAuth 使用同一角色校验，兼容未配置菜单按钮的超级管理员。
func (s *sSysAddons) ActionPermissions(ctx context.Context) []string {
	paths := []string{}
	if c := contexts.Get(ctx); c == nil || c.User == nil {
		return paths
	}
	for _, route := range []struct{ path, method string }{
		{"/addons/build", "POST"}, {"/addons/install", "POST"}, {"/addons/upgrade", "POST"}, {"/addons/uninstall", "POST"},
		{"/addons/purge", "POST"}, {"/addons/delete", "POST"},
		{"/addons/settings", "GET"}, {"/addons/saveSettings", "POST"},
		{"/addons/uploadZip", "POST"}, {"/addons/packSource", "POST"},
	} {
		if service.AdminRole().Verify(ctx, route.path, route.method) {
			paths = append(paths, route.path)
		}
	}
	return paths
}
