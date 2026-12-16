// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sysin

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gregex"
	"hotgo/internal/library/addons"
	"hotgo/internal/model/input/form"
)

// AddonsListInp 获取列表
type AddonsListInp struct {
	form.PageReq
	Name   string `json:"name"           dc:"插件名称"`
	Group  int    `json:"group"          dc:"分组"`
	Status int    `json:"status"         dc:"安装状态"`
}

type AddonsListModel struct {
	PendingBuild bool   `json:"pendingBuild,omitempty"`
	HasSettings  bool   `json:"hasSettings"`
	CanUpgrade   bool   `json:"canUpgrade"`
	SourceScope  string `json:"sourceScope"`
	addons.Skeleton
	GroupName      string `json:"groupName"        dc:"分组名称"`
	InstallVersion string `json:"installVersion"   dc:"安装版本"`
	InstallStatus  int    `json:"installStatus"    dc:"安装状态"`
}

// AddonsBuildInp 提交生成
type AddonsBuildInp struct {
	addons.Skeleton
	Extend []string `json:"extend" dc:"扩展功能"`
}

func (in *AddonsBuildInp) Filter(ctx context.Context) (err error) {
	if in.Name == "" {
		err = gerror.New("插件名称不能为空")
		return
	}

	if !gregex.IsMatchString(`^[a-zA-Z]{1}\w{1,23}$`, in.Name) {
		err = gerror.New("插件名称格式不正确，字母开头，只能包含字母、数字和下划线，长度在2~24之间")
		return
	}
	return
}

// AddonsInstallInp 安装模块
type AddonsInstallInp struct {
	Name string `json:"name" v:"required#插件名称不能为空"`
}

// AddonsUpgradeInp 更新模块
type AddonsUpgradeInp struct {
	addons.Skeleton
}

// AddonsUnInstallInp 仅停用插件，保留数据
type AddonsUnInstallInp struct {
	addons.Skeleton
}

type AddonsRemovalInp struct {
	Name      string `json:"name" v:"required#插件名称不能为空"`
	Digest    string `json:"digest" dc:"留空预览，执行时提交预览摘要"`
	Confirmed bool   `json:"confirmed" dc:"已确认执行预览中的操作"`
}

type AddonsRemovalItem struct {
	Path string `json:"path"`
}

type AddonsRemovalModel struct {
	Digest string              `json:"digest"`
	Items  []string            `json:"items"`
	Files  []AddonsRemovalItem `json:"files,omitempty"`
}

type AddonsUploadModel struct {
	PendingBuild bool   `json:"pendingBuild,omitempty"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Scope        string `json:"scope"`
}
