package home

import "github.com/gogf/gf/v2/frame/g"

type ListReq struct {
	g.Meta `path:"/home/list" method:"get" tags:"插件首页" summary:"获取插件基础信息"`
}

type ListRes struct {
	Name              string `json:"name" dc:"插件名称"`
	Label             string `json:"label" dc:"插件标题"`
	Version           string `json:"version" dc:"插件版本"`
	Author            string `json:"author" dc:"插件作者"`
	Brief             string `json:"brief" dc:"插件简介"`
	DisplayTitle      string `json:"displayTitle" dc:"首页展示标题"`
	WelcomeMessage    string `json:"welcomeMessage" dc:"首页欢迎语"`
	ShowWelcome       bool   `json:"showWelcome" dc:"是否显示欢迎语"`
	ShowPluginInfo    bool   `json:"showPluginInfo" dc:"是否显示插件信息"`
	ShowRefreshButton bool   `json:"showRefreshButton" dc:"是否显示刷新按钮"`
	WelcomeType       string `json:"welcomeType" dc:"欢迎提示类型"`
	RefreshButtonText string `json:"refreshButtonText" dc:"刷新按钮文字"`
	FooterText        string `json:"footerText" dc:"页脚说明"`
}
