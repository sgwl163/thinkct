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

// ListReq 查询列表
type ListReq struct {
	g.Meta `path:"/addons/list" method:"get" tags:"插件管理" summary:"获取插件列表"`
	sysin.AddonsListInp
}

type ListRes struct {
	Permissions        []string                 `json:"permissions"`
	MaintenanceEnabled bool                     `json:"maintenanceEnabled"`
	List               []*sysin.AddonsListModel `json:"list"   dc:"数据列表"`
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

type InventoryReq struct {
	g.Meta `path:"/addons/inventory" method:"get" tags:"插件管理" summary:"查看插件维护清单"`
	sysin.AddonsInventoryInp
}
type InventoryRes struct {
	*sysin.AddonsInventoryModel
}

type SubmitJobReq struct {
	g.Meta `path:"/addons/submitJob" method:"post" tags:"插件管理" summary:"提交离线维护任务"`
	sysin.AddonsSubmitJobInp
}
type SubmitJobRes struct {
	*sysin.AddonsJobModel
}

type JobStatusReq struct {
	g.Meta `path:"/addons/jobStatus" method:"get" tags:"插件管理" summary:"查询离线维护任务"`
	sysin.AddonsJobStatusInp
}
type JobStatusRes struct {
	*sysin.AddonsJobModel
}

type UploadZipReq struct {
	g.Meta `path:"/addons/uploadZip" method:"post" tags:"插件管理" summary:"上传插件 ZIP" mime:"multipart/form-data"`
	File   *ghttp.UploadFile `json:"file" type:"file" dc:"插件 ZIP"`
}
type UploadZipRes struct {
	*sysin.AddonsJobModel
}

type ConfirmJobReq struct {
	g.Meta `path:"/addons/confirmJob" method:"post" tags:"插件管理" summary:"确认维护任务预览"`
	sysin.AddonsJobStatusInp
}
type ConfirmJobRes struct {
	*sysin.AddonsJobModel
}

type DownloadZipReq struct {
	g.Meta `path:"/addons/downloadZip" method:"get" tags:"插件管理" summary:"下载维护任务 ZIP"`
	sysin.AddonsJobStatusInp
}
type DownloadZipRes struct {
	g.Meta `mime:"application/octet-stream"`
}
