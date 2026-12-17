package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

const (
	ExtensionAll      = "all"
	ExtensionDesktop  = "desktop"
	ExtensionMobile   = "mobile"
	ExtensionExact    = "exact"
	ExtensionContains = "contains"
	ExtensionRegex    = "regex"
	ExtensionLimit    = 200
)

var ExtensionAudienceOptions = []*model.Option{
	dict.GenPrimaryOption(ExtensionAll, "全部终端"),
	dict.GenInfoOption(ExtensionDesktop, "电脑端"),
	dict.GenInfoOption(ExtensionMobile, "移动端"),
}

var ExtensionMatchModeOptions = []*model.Option{
	dict.GenInfoOption(ExtensionExact, "精确匹配"),
	dict.GenInfoOption(ExtensionContains, "包含匹配"),
	dict.GenInfoOption(ExtensionRegex, "正则匹配"),
}

func init() {
	dict.RegisterEnums("WebSearchExtensionAudience", "搜索扩展展示终端", ExtensionAudienceOptions)
	dict.RegisterEnums("WebSearchExtensionMatchMode", "搜索扩展匹配模式", ExtensionMatchModeOptions)
}
