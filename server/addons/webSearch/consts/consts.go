// Package consts
// 插件专属常量统一放在此目录。
package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

const (
	SiteCrawlSingle = "single"
	SiteCrawlLinks  = "links"
)

var SiteCrawlModeOptions = []*model.Option{
	dict.GenInfoOption(SiteCrawlSingle, "仅收录起始页面"),
	dict.GenInfoOption(SiteCrawlLinks, "跟随页面链接"),
}

func init() {
	dict.RegisterEnums("WebSearchSiteCrawlMode", "搜索站点收录方式", SiteCrawlModeOptions)
}
