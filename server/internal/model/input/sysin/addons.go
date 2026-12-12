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
	addons.Skeleton
	GroupName      string `json:"groupName"        dc:"分组名称"`
	InstallVersion string `json:"installVersion"   dc:"安装版本"`
	InstallStatus  int    `json:"installStatus"    dc:"安装状态"`
	CanSave        bool   `json:"canSave"          dc:"是否可以更新"`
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
	addons.Skeleton
}

// AddonsUpgradeInp 更新模块
type AddonsUpgradeInp struct {
	addons.Skeleton
}

// AddonsUnInstallInp 仅停用插件，保留数据
type AddonsUnInstallInp struct {
	addons.Skeleton
}

type AddonsInventoryInp struct {
	Name string `json:"name"`
}

func (in *AddonsInventoryInp) Filter(ctx context.Context) error {
	if !gregex.IsMatchString(`^[a-zA-Z]\w{1,23}$`, in.Name) {
		return gerror.New("插件名称格式不正确")
	}
	return nil
}

type AddonsInventoryModel struct {
	Name      string   `json:"name"`
	Version   string   `json:"version"`
	Namespace string   `json:"namespace"`
	Tables    []string `json:"tables"`
	Shared    []string `json:"shared"`
	Blocked   string   `json:"blocked"`
	Actions   []string `json:"actions"`
}

type AddonsSubmitJobInp struct {
	AddonsInventoryInp
	ConfirmName string `json:"confirmName"`
	Action      string `json:"action"`
	Version     string `json:"version"`
}

func (in *AddonsSubmitJobInp) Filter(ctx context.Context) error {
	if err := in.AddonsInventoryInp.Filter(ctx); err != nil {
		return err
	}
	if in.ConfirmName != in.Name {
		return gerror.New("请输入完整插件名确认操作")
	}
	if in.Version == "" {
		return gerror.New("插件版本不能为空")
	}
	switch in.Action {
	case "uninstall", "pack", "delete", "restore":
		return nil
	default:
		return gerror.New("不支持的离线维护操作")
	}
}

type AddonsJobStatusInp struct {
	ID string `json:"id"`
}

func (in *AddonsJobStatusInp) Filter(ctx context.Context) error {
	if !gregex.IsMatchString(`^[a-f0-9]{32}$`, in.ID) {
		return gerror.New("任务编号无效")
	}
	return nil
}

type AddonsJobModel struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Action   string `json:"action"`
	Version  string `json:"version"`
	Status   string `json:"status"`
	Actor    int64  `json:"actor,omitempty"`
	Digest   string `json:"digest,omitempty"`
	Summary  string `json:"summary,omitempty"`
	Phase    string `json:"phase,omitempty"`
	Message  string `json:"message,omitempty"`
	Download bool   `json:"download,omitempty"`
}
