package webSearch

import "hotgo/internal/library/addons"

func init() {
	addons.RegisterMenu("webSearch", addons.MenuDeclaration{
		RootTitle: "webSearch",
		Pages: []addons.MenuPage{
			{Name: "home", Title: "插件首页", LegacyComponents: []string{"/addons/webSearch/home/index"}, Operations: []string{"list"}},
			{Name: "config", Title: "插件配置", LegacyComponents: []string{"/addons/webSearch/config/index"}, Operations: []string{"list", "update"}},
			{Name: "site", Title: "搜索站点", LegacyComponents: []string{"/addons/webSearch/site/index"}, Operations: []string{"list", "edit", "delete", "crawl", "access-check", "cleanup-preview", "cleanup-apply", "preview"}},
			{Name: "job", Title: "抓取任务", LegacyComponents: []string{"/addons/webSearch/job/index"}, Operations: []string{"list", "retry", "urls", "failed-urls", "retry-url", "stats", "url-detail"}},
			{Name: "quality", Title: "搜索质量", LegacyComponents: []string{"/addons/webSearch/quality/index"}, Operations: []string{"list"}},
		},
	})
}
