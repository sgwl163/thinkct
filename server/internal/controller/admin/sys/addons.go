// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/api/admin/addons"
	"hotgo/internal/service"
)

var (
	Addons = cAddons{}
)

type cAddons struct{}

func (c *cAddons) Settings(ctx context.Context, req *addons.SettingsReq) (*addons.SettingsRes, error) {
	model, err := service.SysAddonsConfig().Settings(ctx, &req.AddonsSettingsInp)
	if err != nil {
		return nil, err
	}
	return &addons.SettingsRes{AddonsSettingsModel: model}, nil
}

func (c *cAddons) SaveSettings(ctx context.Context, req *addons.SaveSettingsReq) (*addons.SaveSettingsRes, error) {
	return &addons.SaveSettingsRes{}, service.SysAddonsConfig().SaveSettings(ctx, &req.AddonsSaveSettingsInp)
}

// List 查看列表
func (c *cAddons) List(ctx context.Context, req *addons.ListReq) (res *addons.ListRes, err error) {
	list, totalCount, err := service.SysAddons().List(ctx, &req.AddonsListInp)
	if err != nil {
		return
	}

	res = new(addons.ListRes)
	res.List = list
	res.Permissions = service.SysAddons().ActionPermissions(ctx)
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

func (c *cAddons) Purge(ctx context.Context, req *addons.PurgeReq) (*addons.PurgeRes, error) {
	data, err := service.SysAddons().Purge(ctx, &req.AddonsRemovalInp)
	if err != nil {
		return nil, err
	}
	return &addons.PurgeRes{AddonsRemovalModel: data}, nil
}

func (c *cAddons) Delete(ctx context.Context, req *addons.DeleteReq) (*addons.DeleteRes, error) {
	data, err := service.SysAddons().Delete(ctx, &req.AddonsRemovalInp)
	if err != nil {
		return nil, err
	}
	return &addons.DeleteRes{AddonsRemovalModel: data}, nil
}

func (c *cAddons) UploadZip(ctx context.Context, _ *addons.UploadZipReq) (*addons.UploadZipRes, error) {
	files := g.RequestFromCtx(ctx).GetUploadFiles("file")
	if len(files) != 1 {
		return nil, gerror.New("请选择一个插件源码 ZIP 文件")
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
	return &addons.UploadZipRes{AddonsUploadModel: data}, nil
}

func (c *cAddons) PackSource(ctx context.Context, in *addons.PackSourceReq) (*addons.PackSourceRes, error) {
	data, err := service.SysAddons().PackSource(ctx, in.Name)
	if err != nil {
		return nil, err
	}
	r := g.RequestFromCtx(ctx).Response
	r.Header().Set("Content-Disposition", `attachment; filename="`+in.Name+`-source.zip"`)
	r.Header().Set("Content-Type", "application/zip")
	r.Header().Set("Cache-Control", "no-store")
	r.Header().Set("X-Content-Type-Options", "nosniff")
	r.SetBuffer(data)
	return nil, nil
}
