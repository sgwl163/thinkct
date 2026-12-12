// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/api/admin/addons"
	"hotgo/internal/consts"
	"hotgo/internal/service"
)

var (
	Addons = cAddons{}
)

type cAddons struct{}

// List 查看列表
func (c *cAddons) List(ctx context.Context, req *addons.ListReq) (res *addons.ListRes, err error) {
	list, totalCount, err := service.SysAddons().List(ctx, &req.AddonsListInp)
	if err != nil {
		return
	}

	res = new(addons.ListRes)
	res.List = list
	res.Permissions = service.SysAddons().ActionPermissions(ctx)
	res.MaintenanceEnabled = service.SysAddons().MaintenanceEnabled(ctx)
	res.PageRes.Pack(req, totalCount)
	return
}

// Build 生成预览
func (c *cAddons) Build(ctx context.Context, req *addons.BuildReq) (res *addons.BuildRes, err error) {
	err = service.SysAddons().Build(ctx, &req.AddonsBuildInp)
	return
}

// Install 安装模块
func (c *cAddons) Install(ctx context.Context, req *addons.InstallReq) (res *addons.InstallRes, err error) {
	if err = service.SysAddons().Install(ctx, &req.AddonsInstallInp); err != nil {
		return
	}
	return
}

// Upgrade 更新模块
func (c *cAddons) Upgrade(ctx context.Context, req *addons.UpgradeReq) (res *addons.UpgradeRes, err error) {
	if err = service.SysAddons().Upgrade(ctx, &req.AddonsUpgradeInp); err != nil {
		return
	}
	return
}

// UnInstall 仅停用插件，保留数据
func (c *cAddons) UnInstall(ctx context.Context, req *addons.UnInstallReq) (res *addons.UnInstallRes, err error) {
	if err = service.SysAddons().UnInstall(ctx, &req.AddonsUnInstallInp); err != nil {
		return
	}
	return
}

func (c *cAddons) Inventory(ctx context.Context, req *addons.InventoryReq) (*addons.InventoryRes, error) {
	data, err := service.SysAddons().Inventory(ctx, &req.AddonsInventoryInp)
	if err != nil {
		return nil, err
	}
	return &addons.InventoryRes{AddonsInventoryModel: data}, nil
}

func (c *cAddons) SubmitJob(ctx context.Context, req *addons.SubmitJobReq) (*addons.SubmitJobRes, error) {
	data, err := service.SysAddons().SubmitJob(ctx, &req.AddonsSubmitJobInp)
	if err != nil {
		return nil, err
	}
	return &addons.SubmitJobRes{AddonsJobModel: data}, nil
}

func (c *cAddons) JobStatus(ctx context.Context, req *addons.JobStatusReq) (*addons.JobStatusRes, error) {
	data, err := service.SysAddons().JobStatus(ctx, &req.AddonsJobStatusInp)
	if err != nil {
		return nil, err
	}
	return &addons.JobStatusRes{AddonsJobModel: data}, nil
}

func (c *cAddons) UploadZip(ctx context.Context, _ *addons.UploadZipReq) (*addons.UploadZipRes, error) {
	files := g.RequestFromCtx(ctx).GetUploadFiles("file")
	if len(files) != 1 {
		return nil, gerror.New("请选择一个插件 ZIP 文件")
	}
	file, err := files[0].Open()
	if err != nil {
		return nil, gerror.Wrap(err, "无法读取上传文件")
	}
	defer file.Close()
	data, err := service.SysAddons().UploadZip(ctx, file, files[0].Size)
	if err != nil {
		return nil, err
	}
	return &addons.UploadZipRes{AddonsJobModel: data}, nil
}

func (c *cAddons) ConfirmJob(ctx context.Context, req *addons.ConfirmJobReq) (*addons.ConfirmJobRes, error) {
	data, err := service.SysAddons().ConfirmJob(ctx, &req.AddonsJobStatusInp)
	if err != nil {
		return nil, err
	}
	return &addons.ConfirmJobRes{AddonsJobModel: data}, nil
}

func (c *cAddons) DownloadZip(ctx context.Context, req *addons.DownloadZipReq) (*addons.DownloadZipRes, error) {
	file, err := service.SysAddons().DownloadZip(ctx, &req.AddonsJobStatusInp)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	r := g.RequestFromCtx(ctx)
	name := req.ID + ".zip"
	r.Response.Header().Set("Content-Type", consts.HTTPContentTypeOctetStream)
	r.Response.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	r.Response.Header().Set("Cache-Control", "no-store")
	r.Response.Header().Set("X-Content-Type-Options", "nosniff")
	r.Response.ServeContent(name, time.Time{}, file)
	return nil, nil
}
