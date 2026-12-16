package config

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/utility/addonsettings"
)

type ListReq struct {
	g.Meta `path:"/config/list" method:"get" tags:"插件配置" summary:"读取插件配置"`
}

type ListRes struct {
	Groups addonsettings.Settings      `json:"groups"`
	Fields []addonsettings.LegacyField `json:"fields"`
	Values map[string]any              `json:"values"`
}

type UpdateReq struct {
	g.Meta `path:"/config/update" method:"post" tags:"插件配置" summary:"保存插件配置"`
	Values map[string]any `json:"values" v:"required#插件配置不能为空"`
}

type UpdateRes struct{}
