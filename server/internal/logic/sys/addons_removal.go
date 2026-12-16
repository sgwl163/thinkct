package sys

import (
	"context"
	"errors"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/dao"
	"hotgo/internal/library/addontransfer"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model/input/sysin"
)

func (s *sSysAddons) Purge(ctx context.Context, in *sysin.AddonsRemovalInp) (*sysin.AddonsRemovalModel, error) {
	return removeAddon(ctx, in, true)
}
func (s *sSysAddons) Delete(ctx context.Context, in *sysin.AddonsRemovalInp) (*sysin.AddonsRemovalModel, error) {
	return removeAddon(ctx, in, true)
}
func removeAddon(ctx context.Context, in *sysin.AddonsRemovalInp, files bool) (*sysin.AddonsRemovalModel, error) {
	if contexts.GetUserId(ctx) <= 0 || in == nil || (in.Digest != "") != in.Confirmed {
		return nil, errors.New("请登录并核对操作范围后确认")
	}
	lock, err := lockGenerationRecord(0)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	cfg := g.DB().GetConfig()
	if cfg.Type != "mysql" || dao.SysAddonsInstall.Table() != "hg_sys_addons_install" {
		return nil, errors.New("自动清理要求 MySQL 8 和 hg_ 表前缀")
	}
	db, err := g.DB().Master()
	if err != nil {
		return nil, err
	}
	p, err := addontransfer.Remove(ctx, db, in.Name, in.Digest, files)
	if err != nil {
		return nil, err
	}
	if in.Confirmed {
		if err = casbin.Refresh(ctx); err != nil {
			return nil, errors.New("插件已卸载，权限刷新失败，请重启服务")
		}
	}
	notice := "按清单清理源码、配置、菜单及关联角色授权，保留业务表和业务数据"
	fileItems := make([]sysin.AddonsRemovalItem, 0, len(p.Files))
	for _, item := range p.Files {
		fileItems = append(fileItems, sysin.AddonsRemovalItem{Path: item.Path})
	}
	return &sysin.AddonsRemovalModel{Items: append([]string{notice}, p.Items...), Files: fileItems, Digest: p.Digest}, nil
}
