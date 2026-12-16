package sys

import (
	"context"
	"strings"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/utility/addonsettings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// 配置表唯一索引为 (addon_name,key)，仅隔离 group 仍可能与旧页面冲突。
const settingsGroup = "__manifest_settings"
const settingsPrefix = "__manifest."

func settingsManifest(name string) (addons.Manifest, error) {
	m, ok := addons.Inventory(name)
	if !ok || m.Settings.CountFields() == 0 || m.Validate(name) != nil {
		return addons.Manifest{}, gerror.New("插件未声明有效的通用配置")
	}
	return m, nil
}

func settingsRows(ctx context.Context, m addons.Manifest, lock bool) (map[string]*entity.SysAddonsConfig, error) {
	query := dao.SysAddonsInstall.Ctx(ctx).Where(dao.SysAddonsInstall.Columns().Name, m.Name)
	if lock {
		query = query.LockUpdate()
	}
	var installs []*entity.SysAddonsInstall
	if err := query.Scan(&installs); err != nil {
		return nil, gerror.Wrap(err, "查询插件安装信息失败")
	}
	if len(installs) != 1 || installs[0].Name != m.Name || installs[0].Version != m.Version || installs[0].Status != consts.AddonsInstallStatusOk {
		return nil, gerror.New("请先安装、启用或更新插件")
	}
	cols := dao.SysAddonsConfig.Columns()
	var rows []*entity.SysAddonsConfig
	if err := dao.SysAddonsConfig.Ctx(ctx).Where(cols.AddonName, m.Name).Where(cols.Group, settingsGroup).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取插件配置失败")
	}
	byKey := make(map[string]*entity.SysAddonsConfig, len(rows))
	for _, r := range rows {
		if r.AddonName != m.Name || r.Group != settingsGroup || !strings.HasPrefix(r.Key, settingsPrefix) {
			continue
		}
		key := strings.TrimPrefix(r.Key, settingsPrefix)
		if byKey[key] != nil {
			return nil, gerror.New("插件配置记录重复")
		}
		byKey[key] = r
	}
	return byKey, nil
}

func (s *sSysAddonsConfig) Settings(ctx context.Context, in *sysin.AddonsSettingsInp) (*sysin.AddonsSettingsModel, error) {
	m, err := settingsManifest(in.Name)
	if err != nil {
		return nil, err
	}
	rows, err := settingsRows(ctx, m, false)
	if err != nil {
		return nil, err
	}
	stored := make(map[string]string, len(rows))
	for _, f := range m.Settings.Flatten() {
		if row := rows[f.Key]; row != nil && row.Type == f.StorageType() {
			stored[f.Key] = row.Value
		}
	}
	return &sysin.AddonsSettingsModel{Name: m.Name, Groups: m.Settings, Fields: m.Settings.LegacyFields(), Values: m.Settings.Values(stored)}, nil
}

// GetSettings 插件运行时读取清单声明的有效配置，未设置时使用默认值。
func (s *sSysAddonsConfig) GetSettings(ctx context.Context, name string) (map[string]any, error) {
	model, err := s.Settings(ctx, &sysin.AddonsSettingsInp{Name: name})
	if err != nil {
		return nil, err
	}
	return model.Values, nil
}

func (s *sSysAddonsConfig) SaveSettings(ctx context.Context, in *sysin.AddonsSaveSettingsInp) error {
	m, err := settingsManifest(in.Name)
	if err != nil {
		return err
	}
	if err = m.Settings.Filter(in.Values); err != nil {
		return err
	}
	return dao.SysAddonsConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		rows, err := settingsRows(ctx, m, true)
		if err != nil {
			return err
		}
		cols := dao.SysAddonsConfig.Columns()
		for _, f := range m.Settings.Flatten() {
			data := g.Map{cols.Name: f.Label, cols.Tip: f.Help, cols.Type: f.StorageType(), cols.Value: addonsettings.Encode(in.Values[f.Key]), cols.DefaultValue: addonsettings.Encode(f.Default)}
			model := dao.SysAddonsConfig.Ctx(ctx)
			if row := rows[f.Key]; row != nil {
				_, err = model.Where(cols.Id, row.Id).Data(data).Update()
			} else {
				data[cols.AddonName] = m.Name
				data[cols.Group] = settingsGroup
				data[cols.Key] = settingsPrefix + f.Key
				_, err = model.Data(data).Insert()
			}
			if err != nil {
				return gerror.Wrap(err, "保存插件配置失败")
			}
		}
		return nil
	})
}
