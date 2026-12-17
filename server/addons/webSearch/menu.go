package webSearch

import "hotgo/internal/library/addons"

func init() {
	addons.RegisterMenu("webSearch", addons.MenuDeclaration{
		RootTitle: "搜索引擎",
		Pages: []addons.MenuPage{
			{Name: "home", Title: "插件首页", LegacyComponents: []string{"/addons/webSearch/home/index"}, Operations: []string{"list"}},
			{Name: "config", Title: "插件配置", LegacyComponents: []string{"/addons/webSearch/config/index"}, Operations: []string{"list", "update"}},
			{Name: "site", Title: "搜索站点", LegacyComponents: []string{"/addons/webSearch/site/index"}, Operations: []string{"list", "edit", "delete", "crawl", "access-check", "cleanup-preview", "cleanup-apply", "preview"}},
			{Name: "document", Title: "已收录内容", Operations: []string{"list", "view", "edit", "delete", "status"}},
			{Name: "job", Title: "抓取任务", LegacyComponents: []string{"/addons/webSearch/job/index"}, Operations: []string{"list", "retry", "urls", "failed-urls", "retry-url", "stats", "image-stats", "url-detail"}},
			{Name: "quality", Title: "搜索质量", LegacyComponents: []string{"/addons/webSearch/quality/index"}, Operations: []string{"list"}},
			{Name: "extension", Title: "扩展管理", Operations: []string{"list", "view", "edit", "delete", "status", "preview"}},
			{Name: "official", Title: "官网认证", Operations: []string{"list", "view", "submit", "approve", "reject", "revoke", "renew"}},
			{Name: "ads/overview", Title: "广告推广概览", Operations: []string{"list"}},
			{Name: "ads/applications", Title: "推广申请", Operations: []string{"list", "view", "contact", "claim", "follow", "close", "clear", "convert"}},
			{Name: "ads/advertisers", Title: "广告主管理", Operations: []string{"list", "view", "edit", "status"}},
			{Name: "ads/campaigns", Title: "推广计划", Operations: []string{"list", "view", "edit", "copy", "preview", "submit", "approve", "reject", "pause", "resume", "archive", "explain"}},
			{Name: "ads/keywords", Title: "推广关键词", Operations: []string{"list", "edit", "delete"}},
			{Name: "ads/reports", Title: "推广报表", Operations: []string{"list"}},
			{Name: "ads/settings", Title: "推广设置", Operations: []string{"list", "update"}},
		},
	})
}
