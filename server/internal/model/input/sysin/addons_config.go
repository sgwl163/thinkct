// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/utility/addonsettings"
)

type AddonsSettingsInp struct {
	Name string `json:"name" v:"required#插件名称不能为空"`
}

type AddonsSaveSettingsInp struct {
	AddonsSettingsInp
	Values map[string]any `json:"values" v:"required#插件配置不能为空"`
}

type AddonsSettingsModel struct {
	Name   string                      `json:"name"`
	Groups addonsettings.Settings      `json:"groups"`
	Fields []addonsettings.LegacyField `json:"fields"`
	Values map[string]any              `json:"values"`
}

// UpdateAddonsConfigInp 更新指定插件的配置
type UpdateAddonsConfigInp struct {
	AddonName string `json:"addonName"`
	Group     string `json:"group"`
	List      g.Map  `json:"list"`
}

// GetAddonsConfigInp 获取指定插件的配置
type GetAddonsConfigInp struct {
	AddonName string `json:"addonName"`
	Group     string `json:"group"`
}
type GetAddonsConfigModel struct {
	List g.Map `json:"list"`
}
