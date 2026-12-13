// Package addons
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package addons

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/dao"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// InstallRecord 安装记录
type InstallRecord struct {
	Id        int64       `json:"id"        description:"安装ID"`
	Version   string      `json:"version"   description:"安装版本"`
	Status    int         `json:"status"    description:"安装状态"`
	CreatedAt *gtime.Time `json:"createdAt" description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" description:"更新时间"`
}

func GetModel(ctx context.Context) *gdb.Model {
	return dao.SysAddonsInstall.Ctx(ctx)
}

func ScanInstall(m Module) (record *InstallRecord, err error) {
	err = GetModel(m.Ctx()).Where(dao.SysAddonsInstall.Columns().Name, m.GetSkeleton().Name).Scan(&record)
	return
}

// IsInstall 模块是否已安装
func IsInstall(m Module) bool {
	record, err := ScanInstall(m)
	if err != nil {
		g.Log().Debugf(m.Ctx(), "addons.IsInstall err:%+v", err)
		return false
	}
	if record == nil {
		return false
	}
	return record.Status == consts.AddonsInstallStatusOk && record.Version == m.GetSkeleton().Version
}

// EnsureSchema 在事务外执行，插件的结构迁移必须可重复运行。
func EnsureSchema(ctx context.Context, m Module) error {
	if err := CreateMissingTables(ctx, m); err != nil {
		return err
	}
	return ValidateSchema(ctx, m)
}

// CreateMissingTables 只补缺表，旧表的字段和索引由增量步骤处理。
func CreateMissingTables(ctx context.Context, m Module) error {
	if schema, ok := m.(interface{ EnsureSchema(context.Context) error }); ok {
		return schema.EnsureSchema(ctx)
	}
	return nil
}

// ValidateSchema 可选。结构不完整时保留旧版本，允许修复后重试。
func ValidateSchema(ctx context.Context, m Module) error {
	if schema, ok := m.(interface{ ValidateSchema(context.Context) error }); ok {
		return schema.ValidateSchema(ctx)
	}
	return nil
}

func prepareChange(m Module, record *InstallRecord, upgrade bool) error {
	if record != nil && record.Status >= consts.AddonsInstallStatusPartial {
		return gerror.New("插件操作未完成或已删除，不能安装或升级")
	}
	if record != nil && record.Status == consts.AddonsInstallStatusUn && record.Version != m.GetSkeleton().Version {
		return gerror.New("请先升级至当前版本再启用")
	}
	if record != nil && record.Status == consts.AddonsInstallStatusPurged && record.Version != m.GetSkeleton().Version {
		return gerror.New("跨版本重装需要通过插件管理执行增量升级")
	}
	installed := record != nil && record.Status == consts.AddonsInstallStatusOk
	if upgrade && installed && record.Version != m.GetSkeleton().Version {
		return gerror.New("请通过插件管理执行版本升级")
	}
	if upgrade && !installed {
		return gerror.New("插件未安装，请安装后操作！")
	}
	if !upgrade && installed {
		return gerror.New("插件已安装，无需重复操作！")
	}
	return EnsureSchema(m.Ctx(), m)
}

// Install 安装模块
func Install(m Module) (err error) {
	record, err := ScanInstall(m)
	if err != nil {
		return err
	}
	if err = prepareChange(m, record, false); err != nil {
		return err
	}
	data := g.Map{
		dao.SysAddonsInstall.Columns().Name:    m.GetSkeleton().Name,
		dao.SysAddonsInstall.Columns().Version: m.GetSkeleton().Version,
		dao.SysAddonsInstall.Columns().Status:  consts.AddonsInstallStatusOk,
	}
	return g.DB().Transaction(m.Ctx(), func(ctx context.Context, tx gdb.TX) error {
		if record != nil {
			if _, err = GetModel(ctx).WherePri(record.Id).Data(data).Update(); err != nil {
				return err
			}
		} else if _, err = GetModel(ctx).Data(data).OmitEmptyData().Insert(); err != nil {
			return err
		}
		return m.Install(ctx)
	})
}

// Upgrade 更新模块
func Upgrade(m Module) (err error) {
	record, err := ScanInstall(m)
	if err != nil {
		return
	}

	if err = prepareChange(m, record, true); err != nil {
		return err
	}
	data := g.Map{
		dao.SysAddonsInstall.Columns().Version: m.GetSkeleton().Version,
	}
	return g.DB().Transaction(m.Ctx(), func(ctx context.Context, tx gdb.TX) error {
		if _, err = GetModel(ctx).Where(dao.SysAddonsInstall.Columns().Id, record.Id).Data(data).Update(); err != nil {
			return err
		}
		return m.Upgrade(ctx)
	})
}

// UnInstall 兼容原接口，仅停用，保留安装版本及业务数据。
func UnInstall(m Module) (err error) {
	record, err := ScanInstall(m)
	if err != nil {
		return
	}

	if record == nil || record.Status != consts.AddonsInstallStatusOk {
		return gerror.New("插件未安装，请安装后操作！")
	}

	data := g.Map{

		dao.SysAddonsInstall.Columns().Status: consts.AddonsInstallStatusUn,
	}
	return g.DB().Transaction(m.Ctx(), func(ctx context.Context, tx gdb.TX) error {
		if _, err = GetModel(ctx).Where(dao.SysAddonsInstall.Columns().Id, record.Id).Data(data).Update(); err != nil {
			return err
		}
		return m.UnInstall(ctx)
	})
}
