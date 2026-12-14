// Package addons
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package addons

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
)

type SettingsReq struct {
	g.Meta `path:"/addons/settings" method:"get" tags:"插件管理" summary:"查看插件配置"`
	sysin.AddonsSettingsInp
}

type SettingsRes struct {
	*sysin.AddonsSettingsModel
}

type SaveSettingsReq struct {
	g.Meta `path:"/addons/saveSettings" method:"post" tags:"插件管理" summary:"保存插件配置"`
	sysin.AddonsSaveSettingsInp
}

type SaveSettingsRes struct{}

// ListReq 查询列表
type ListReq struct {
	g.Meta `path:"/addons/list" method:"get" tags:"插件管理" summary:"获取插件列表"`
	sysin.AddonsListInp
}

type ListRes struct {
	Permissions []string                 `json:"permissions"`
	List        []*sysin.AddonsListModel `json:"list"   dc:"数据列表"`
	form.PageRes
}

// BuildReq 提交生成
type BuildReq struct {
	g.Meta `path:"/addons/build" method:"post" tags:"插件管理" summary:"提交生成"`
	sysin.AddonsBuildInp
}

type BuildRes struct {
}

// InstallReq 安装模块
type InstallReq struct {
	g.Meta `path:"/addons/install" method:"post" tags:"插件管理" summary:"安装模块"`
	sysin.AddonsInstallInp
}

type InstallRes struct {
}

// UpgradeReq 更新模块
type UpgradeReq struct {
	g.Meta `path:"/addons/upgrade" method:"post" tags:"插件管理" summary:"更新模块"`
	sysin.AddonsUpgradeInp
}

type UpgradeRes struct {
}

// UnInstallReq 仅停用插件，保留数据
type UnInstallReq struct {
	g.Meta `path:"/addons/uninstall" method:"post" tags:"插件管理" summary:"仅停用插件，保留数据"`
	sysin.AddonsUnInstallInp
}

type UnInstallRes struct {
}

type PurgeReq struct {
	g.Meta `path:"/addons/purge" method:"post" tags:"插件管理" summary:"预览或卸载插件，删除源码及配置，清理菜单和角色授权，保留业务表"`
	sysin.AddonsRemovalInp
}

type PurgeRes struct {
	*sysin.AddonsRemovalModel
}

type DeleteReq struct {
	g.Meta `path:"/addons/delete" method:"post" tags:"插件管理" summary:"预览或删除已卸载插件源码，保留业务表"`
	sysin.AddonsRemovalInp
}

type DeleteRes struct {
	*sysin.AddonsRemovalModel
}

type UploadZipReq struct {
	g.Meta `path:"/addons/uploadZip" method:"post" tags:"插件管理" summary:"上传源码 ZIP，识别已编译插件或导入新插件" mime:"multipart/form-data"`
	File   *ghttp.UploadFile `json:"file" type:"file" dc:"插件源码 ZIP"`
}
type UploadZipRes struct {
	*sysin.AddonsUploadModel
}

type PackSourceReq struct {
	g.Meta `path:"/addons/packSource" method:"post" tags:"插件管理" summary:"打包插件源码"`
	Name   string `json:"name" v:"required"`
}
type PackSourceRes struct{}
