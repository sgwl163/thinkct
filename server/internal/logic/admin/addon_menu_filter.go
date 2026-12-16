package admin

import (
	"context"
	"strings"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
)

// disabledAddonNames returns normalized names for plugins that are installed but disabled.
func disabledAddonNames(ctx context.Context) (map[string]struct{}, error) {
	var installs []*entity.SysAddonsInstall
	if err := dao.SysAddonsInstall.Ctx(ctx).Scan(&installs); err != nil {
		return nil, err
	}
	disabled := make(map[string]struct{}, len(installs))
	for _, install := range installs {
		module, ok := addons.LookupModule(install.Name)
		if !ok || install.Status != consts.AddonsInstallStatusOk || install.Version != module.GetSkeleton().Version {
			disabled[strings.ToLower(install.Name)] = struct{}{}
		}
	}
	return disabled, nil
}

// addonOwnershipByGeneration resolves menu ownership through the generator configuration.
// A non-addon generator configuration is authoritative and prevents permission-prefix guesses.
func addonOwnershipByGeneration(ctx context.Context, menus []*entity.AdminMenu) (map[int64]string, map[int64]struct{}, error) {
	ids := make([]int64, 0)
	seen := make(map[int64]struct{})
	for _, menu := range menus {
		if menu.GenCodesId > 0 {
			if _, ok := seen[menu.GenCodesId]; !ok {
				ids = append(ids, menu.GenCodesId)
				seen[menu.GenCodesId] = struct{}{}
			}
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
			continue // Removed generator configuration is not authoritative evidence.
		}
		if addon == "" {
			ordinary[menu.Id] = struct{}{}
		} else {
			addonByMenu[menu.Id] = addon
		}
	}
	return addonByMenu, ordinary, nil
}

func addonMenuDisabled(menu *entity.AdminMenu, disabled map[string]struct{}, generatedAddon map[int64]string, ordinaryGenerated map[int64]struct{}) bool {
	if _, ordinary := ordinaryGenerated[menu.Id]; ordinary {
		return false
	}
	if addon, ok := generatedAddon[menu.Id]; ok {
		_, isDisabled := disabled[addon]
		return isDisabled
	}
	for addon := range disabled {
		if strings.EqualFold(menu.Name, consts.AddonsTag+addon) || hasAddonComponent(menu.Component, addon) || hasLegacyAddonComponent(menu.Component, addon) {
			return true
		}
		for _, permission := range strings.Split(menu.Permissions, ",") {
			if hasPermissionPrefix(permission, addon) {
				return true
			}
		}
	}
	return false
}

func hasPermissionPrefix(permission, addon string) bool {
	permission = strings.ToLower(strings.TrimSpace(permission))
	addon = strings.ToLower(addon)
	prefix := "/" + addon + "/"
	if !strings.HasPrefix(permission, prefix) {
		return false
	}
	declaration, ok := addons.GetMenu(addon)
	if !ok {
		return false
	}
	for _, page := range declaration.Pages {
		if strings.HasPrefix(permission, "/"+addon+"/"+strings.ToLower(page.Name)+"/") {
			return true
		}
	}
	return false
}

func hasAddonComponent(component, addon string) bool {
	component, addon = strings.ToLower(strings.TrimSpace(component)), strings.ToLower(addon)
	return strings.HasPrefix(component, "/addons/"+addon+"/")
}

func hasLegacyAddonComponent(component, addon string) bool {
	declaration, ok := addons.GetMenu(addon)
	if !ok {
		return false
	}
	for _, page := range declaration.Pages {
		for _, legacy := range page.LegacyComponents {
			if strings.EqualFold(strings.TrimSpace(component), strings.TrimSpace(legacy)) {
				return true
			}
		}
	}
	return false
}

func addonDisabledMenuIDs(menus []*entity.AdminMenu, disabled map[string]struct{}, generatedAddon map[int64]string, ordinaryGenerated map[int64]struct{}) map[int64]struct{} {
	byID := make(map[int64]*entity.AdminMenu, len(menus))
	for _, menu := range menus {
		byID[menu.Id] = menu
	}
	filtered := make(map[int64]struct{})
	for _, menu := range menus {
		seen := make(map[int64]struct{})
		for current := menu; current != nil; {
			if _, exists := seen[current.Id]; exists {
				break
			}
			seen[current.Id] = struct{}{}
			if addonMenuDisabled(current, disabled, generatedAddon, ordinaryGenerated) {
				filtered[menu.Id] = struct{}{}
				break
			}
			current = byID[current.Pid]
		}
	}
	return filtered
}

func loadDirectAddonDisabledMenuIDs(ctx context.Context, menus []*entity.AdminMenu) (map[int64]struct{}, error) {
	disabled, err := disabledAddonNames(ctx)
	if err != nil || len(disabled) == 0 {
		return nil, err
	}
	generatedAddon, ordinaryGenerated, err := addonOwnershipByGeneration(ctx, menus)
	if err != nil {
		return nil, err
	}
	ids := make(map[int64]struct{})
	for _, menu := range menus {
		if addonMenuDisabled(menu, disabled, generatedAddon, ordinaryGenerated) {
			ids[menu.Id] = struct{}{}
		}
	}
	return ids, nil
}

func loadAddonDisabledMenuIDs(ctx context.Context, menus []*entity.AdminMenu) (map[int64]struct{}, error) {
	disabled, err := disabledAddonNames(ctx)
	if err != nil || len(disabled) == 0 {
		return nil, err
	}
	var hierarchy []*entity.AdminMenu
	if err := dao.AdminMenu.Ctx(ctx).Fields(
		dao.AdminMenu.Columns().Id,
		dao.AdminMenu.Columns().Pid,
		dao.AdminMenu.Columns().Name,
		dao.AdminMenu.Columns().Component,
		dao.AdminMenu.Columns().Permissions,
		dao.AdminMenu.Columns().GenCodesId,
	).Scan(&hierarchy); err != nil {
		return nil, err
	}
	generatedAddon, ordinaryGenerated, err := addonOwnershipByGeneration(ctx, hierarchy)
	if err != nil {
		return nil, err
	}
	return addonDisabledMenuIDs(hierarchy, disabled, generatedAddon, ordinaryGenerated), nil
}

// filterDisabledAddonMenus removes disabled addon menu trees while retaining their records and role grants.
func filterDisabledAddonMenus(ctx context.Context, menus []*entity.AdminMenu) ([]*entity.AdminMenu, error) {
	filteredIDs, err := loadAddonDisabledMenuIDs(ctx, menus)
	if err != nil || len(filteredIDs) == 0 {
		return menus, err
	}
	filtered := make([]*entity.AdminMenu, 0, len(menus))
	for _, menu := range menus {
		if _, disabled := filteredIDs[menu.Id]; !disabled {
			filtered = append(filtered, menu)
		}
	}
	return filtered, nil
}

func filterDisabledAddonRouteMenus(ctx context.Context, menus []*adminin.MenuRouteSummary) ([]*adminin.MenuRouteSummary, error) {
	entities := make([]*entity.AdminMenu, 0, len(menus))
	for _, menu := range menus {
		entities = append(entities, &menu.AdminMenu)
	}
	filteredIDs, err := loadAddonDisabledMenuIDs(ctx, entities)
	if err != nil || len(filteredIDs) == 0 {
		return menus, err
	}
	filtered := make([]*adminin.MenuRouteSummary, 0, len(menus))
	for _, menu := range menus {
		if _, disabled := filteredIDs[menu.Id]; !disabled {
			filtered = append(filtered, menu)
		}
	}
	return filtered, nil
}
