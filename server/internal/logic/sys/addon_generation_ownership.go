package sys

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/model/entity"
)

// addonGenerationOwners resolves configuration ownership without treating GenCodesId itself as an addon marker.
func addonGenerationOwners(ctx context.Context, menus []*entity.AdminMenu) (map[int64]string, map[int64]struct{}, error) {
	ids := make([]int64, 0)
	seen := make(map[int64]struct{})
	for _, menu := range menus {
		if menu.GenCodesId <= 0 {
			continue
		}
		if _, ok := seen[menu.GenCodesId]; !ok {
			seen[menu.GenCodesId] = struct{}{}
			ids = append(ids, menu.GenCodesId)
		}
	}
	addonByMenu, ordinary := make(map[int64]string), make(map[int64]struct{})
	if len(ids) == 0 {
		return addonByMenu, ordinary, nil
	}
	var records []*entity.SysGenCodes
	if err := dao.SysGenCodes.Ctx(ctx).Fields(dao.SysGenCodes.Columns().Id, dao.SysGenCodes.Columns().AddonName).WhereIn(dao.SysGenCodes.Columns().Id, ids).Scan(&records); err != nil {
		return nil, nil, err
	}
	configs := make(map[int64]string, len(records))
	for _, record := range records {
		configs[record.Id] = strings.ToLower(strings.TrimSpace(record.AddonName))
	}
	for _, menu := range menus {
		if menu.GenCodesId <= 0 {
			continue
		}
		addon, exists := configs[menu.GenCodesId]
		if !exists {
			continue
		}
		if addon == "" {
			ordinary[menu.Id] = struct{}{}
		} else {
			addonByMenu[menu.Id] = addon
		}
	}
	return addonByMenu, ordinary, nil
}

// uniqueAddonGenerationID returns an ID only when the module has one explicit plugin CRUD config.
func uniqueAddonGenerationID(addon, module string, records []*entity.SysGenCodes) (int64, error) {
	var id int64
	for _, record := range records {
		if !strings.EqualFold(strings.TrimSpace(record.AddonName), addon) ||
			!strings.EqualFold(gstr.LcFirst(record.VarName), module) ||
			(record.GenType != consts.GenCodesTypeCurd && record.GenType != consts.GenCodesTypeTree) {
			continue
		}
		if id != 0 && id != record.Id {
			return 0, gerror.Newf("插件 %s 的模块 %s 匹配到多个生成配置，不能自动设置菜单归属", addon, module)
		}
		id = record.Id
	}
	return id, nil
}
