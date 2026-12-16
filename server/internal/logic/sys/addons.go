// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"database/sql"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/addontransfer"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/dict"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

type sSysAddons struct{}

func NewSysAddons() *sSysAddons {
	return &sSysAddons{}
}

func init() {
	service.RegisterSysAddons(NewSysAddons())
}

// List 获取列表
func (s *sSysAddons) List(ctx context.Context, in *sysin.AddonsListInp) (list []*sysin.AddonsListModel, totalCount int, err error) {
	pending := addons.PendingSources()
	sks := append(pending, addons.GetSkeletons()...)
	if len(sks) == 0 {
		return
	}

	var records []*entity.SysAddonsInstall
	if err = dao.SysAddonsInstall.Ctx(ctx).Scan(&records); err != nil {
		return nil, 0, gerror.Wrap(err, "读取插件状态失败")
	}
	byName := make(map[string]*entity.SysAddonsInstall, len(records))
	for _, record := range records {
		if byName[record.Name] != nil {
			return nil, 0, gerror.New("插件安装记录重复，请核实")
		}
		byName[record.Name] = record
	}
	_, perPage, offset := form.CalPage(in.Page, in.PerPage)
	isMySQL := g.DB().GetConfig().Type == "mysql"
	for i, skeleton := range sks {
		status, version := consts.AddonsInstallStatusNo, "v0.0.0"
		pendingBuild := i < len(pending)
		if pendingBuild {
			status, version = 0, ""
		} else if install := byName[skeleton.Name]; install != nil {
			status, version = install.Status, install.Version
			if status == consts.AddonsInstallStatusDeleted {
				if rebuilt, ready := addons.RebuiltSource(skeleton.Name); rebuilt != nil {
					skeleton = rebuilt
					status, version = consts.AddonsInstallStatusNo, "v0.0.0"
					if !ready {
						pendingBuild, status, version = true, 0, ""
					}
				}
			}
		}
		if in.Group > 0 && skeleton.Group != in.Group {
			continue
		}
		if in.Name != "" && skeleton.Label != in.Name && skeleton.Name != in.Name {
			continue
		}
		if in.Status > 0 && status != in.Status {
			continue
		}
		totalCount++
		if totalCount <= offset || len(list) >= perPage {
			continue
		}

		// 只为当前页计算升级和配置入口。
		row := &sysin.AddonsListModel{PendingBuild: pendingBuild}
		row.Skeleton, row.InstallStatus, row.InstallVersion = *skeleton, status, version
		if isMySQL && (status == consts.AddonsInstallStatusOk || status == consts.AddonsInstallStatusUn || status == consts.AddonsInstallStatusUpgrading) {
			_, planErr := addons.UpgradePlan(skeleton.GetModule(), version)
			row.CanUpgrade = planErr == nil
		}
		if row.Skeleton.Logo == "" {
			row.Skeleton.Logo = consts.AddonsGroupIconMap[row.Skeleton.Group]
		}

		if !row.PendingBuild && row.InstallStatus != consts.AddonsInstallStatusDeletePartial && row.InstallStatus != consts.AddonsInstallStatusDeleted {
			if manifest, ok := addons.Inventory(skeleton.Name); ok {
				row.SourceScope = manifest.SourceScope(skeleton.Name)
				row.HasSettings = status == consts.AddonsInstallStatusOk && version == skeleton.Version && manifest.Settings.CountFields() > 0 && (row.SourceScope != "" || manifest.Validate(skeleton.Name) == nil)
			}
		}
		row.GroupName = dict.GetOptionLabel(consts.AddonsGroupOptions, row.Skeleton.Group)
		list = append(list, row)
	}

	return
}

// PackSource 打包插件源码，无需先安装插件。
func (s *sSysAddons) PackSource(ctx context.Context, name string) ([]byte, error) {
	if contexts.GetModule(ctx) != consts.AppAdmin || contexts.GetUserId(ctx) <= 0 {
		return nil, gerror.New("请先登录后台")
	}
	if !service.AdminRole().Verify(ctx, "/addons/packSource", "POST") {
		return nil, gerror.New("无权打包插件源码")
	}
	lock, err := lockGenerationRecord(0)
	if err != nil {
		return nil, err
	}
	defer lock.Close()

	cols := dao.SysAddonsInstall.Columns()
	var blocked []*entity.SysAddonsInstall
	err = dao.SysAddonsInstall.Ctx(ctx).Where(cols.Name, name).
		WhereIn(cols.Status, []int{consts.AddonsInstallStatusDeletePartial, consts.AddonsInstallStatusDeleted}).Scan(&blocked)
	if err != nil {
		return nil, gerror.Wrap(err, "读取插件状态失败")
	}
	if len(blocked) == 1 && blocked[0].Status == consts.AddonsInstallStatusDeleted && blocked[0].Name == name {
		if _, ready := addons.RebuiltSource(name); ready {
			return addons.PackSource(name)
		}
	}
	if len(blocked) > 0 {
		return nil, gerror.New("插件正在删除或已删除，无法打包源码")
	}
	return addons.PackSource(name)
}

// Build 提交生成
func (s *sSysAddons) Build(ctx context.Context, in *sysin.AddonsBuildInp) (err error) {
	lock, err := lockGenerationRecord(0)
	if err != nil {
		return err
	}
	defer lock.Close()

	config, err := service.SysConfig().GetLoadGenerate(ctx)
	if err != nil {
		return
	}

	if config == nil || config.Addon == nil {
		err = gerror.New("没有找到有效的生成或插件配置，请检查配置文件是否正常")
		return
	}

	option := new(addons.BuildOption)
	option.Config = config.Addon
	option.Skeleton = in.Skeleton
	option.Extend = in.Extend
	return addons.Build(ctx, option)
}

// Install 安装模块
func (s *sSysAddons) Install(ctx context.Context, in *sysin.AddonsInstallInp) (err error) {
	return s.changeWithMenus(ctx, in.Name, false)
}

// Upgrade 更新模块，同时为旧插件补齐缺失菜单。
func (s *sSysAddons) Upgrade(ctx context.Context, in *sysin.AddonsUpgradeInp) (err error) {
	return s.changeWithMenus(ctx, in.Name, true)
}

// 安装、升级、停用共用同一套操作锁。卸载和删除的预览确认由 Remove 处理。
func withAddon(ctx context.Context, name string, change func(*addonWithMenus, *sql.Conn) error) error {
	lock, err := lockGenerationRecord(0)
	if err != nil {
		return err
	}
	defer lock.Close()
	module, err := registeredAddon(name)
	if err != nil {
		return err
	}
	wrapped := &addonWithMenus{Module: module, ctx: ctx}
	if g.DB().GetConfig().Type != "mysql" {
		return change(wrapped, nil)
	}
	db, err := g.DB().Master()
	if err != nil {
		return err
	}
	conn, release, err := addontransfer.Lock(ctx, db)
	if err != nil {
		return err
	}
	defer release()
	return change(wrapped, conn)
}

func (s *sSysAddons) changeWithMenus(ctx context.Context, name string, upgrade bool) error {
	return withAddon(ctx, name, func(wrapped *addonWithMenus, conn *sql.Conn) error {
		var err error
		if conn != nil && dao.SysAddonsInstall.Table() == "hg_sys_addons_install" {
			if upgrade {
				canInstall := service.AdminRole().Verify(ctx, "/addons/install", "POST")
				wrapped.run, err = addontransfer.BeginUpgrade(ctx, conn, wrapped.Module, canInstall)
			} else {
				wrapped.fresh, wrapped.run, err = addontransfer.PrepareInstall(ctx, conn, name)
			}
			if err != nil {
				return err
			}
		}
		if wrapped.run != nil {
			err = wrapped.completeUpgrade(ctx)
		} else if upgrade {
			err = addons.Upgrade(wrapped)
		} else {
			err = addons.Install(wrapped)
		}
		if err != nil {
			return err
		}
		// 提交之后刷新权限，避免把最终回滚的菜单发布到权限缓存。
		if err = casbin.Refresh(ctx); err != nil {
			return gerror.Wrap(err, "插件及菜单已保存，但权限刷新失败，请重启服务后刷新页面")
		}
		return nil
	})
}

// UnInstall 保留原停用接口
func (s *sSysAddons) UnInstall(ctx context.Context, in *sysin.AddonsUnInstallInp) (err error) {
	err = withAddon(ctx, in.Name, func(m *addonWithMenus, _ *sql.Conn) error { return addons.UnInstall(m) })
	if err != nil {
		return err
	}
	if err = casbin.Refresh(ctx); err != nil {
		return gerror.Wrap(err, "插件已停用，但权限刷新失败，请刷新页面或重启服务")
	}
	return nil
}
