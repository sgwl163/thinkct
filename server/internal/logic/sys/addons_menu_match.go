package sys

import (
	"slices"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"hotgo/internal/library/addons"
	"hotgo/internal/model/entity"
)

func findDeclaredMenuPage(addon string, declaration addons.MenuDeclaration, spec addons.MenuPage, menus []*entity.AdminMenu, generatedAddon map[int64]string, ordinaryGenerated map[int64]struct{}) (*entity.AdminMenu, error) {
	aliases := make(map[string]struct{}, len(spec.LegacyComponents))
	for _, component := range spec.LegacyComponents {
		aliases[component] = struct{}{}
	}
	canonical := addonMenuComponent(addon, spec.Name)
	var match *entity.AdminMenu
	for _, menu := range menus {
		if menu.Type != 2 {
			continue
		}
		if _, ordinary := ordinaryGenerated[menu.Id]; ordinary {
			continue
		}
		if owner, known := generatedAddon[menu.Id]; known && !strings.EqualFold(owner, addon) {
			continue
		}
		_, legacy := aliases[menu.Component]
		if menu.Component != canonical && !legacy {
			continue
		}
		if legacy && !strings.HasPrefix(menu.Component, "/addons/"+addon+"/") && !genericAddonMenuOwnership(addon, declaration, spec, menu, menus) {
			if owner, known := generatedAddon[menu.Id]; known && strings.EqualFold(owner, addon) {
				if match != nil && match.Id != menu.Id {
					return nil, gerror.Newf("发现多个可能属于 %s 插件的 %s 菜单，请先核实菜单归属", addon, spec.Name)
				}
				match = menu
				continue
			}
			if hasGenericAddonMenuHint(spec, menu) {
				return nil, gerror.Newf("菜单 %s 的组件路径归属不明确，请先核实后再安装或更新插件", menu.Component)
			}
			continue
		}
		if match != nil && match.Id != menu.Id {
			return nil, gerror.Newf("发现多个可能属于 %s 插件的 %s 菜单，请先核实菜单归属", addon, spec.Name)
		}
		match = menu
	}
	return match, nil
}

func genericAddonMenuOwnership(addon string, declaration addons.MenuDeclaration, spec addons.MenuPage, menu *entity.AdminMenu, menus []*entity.AdminMenu) bool {
	return addonMenuParentEvidence(addon, spec.Name, declaration, menu, menus) ||
		!spec.RequireParent && genericMenuNameMatch(spec.Name, menu.Name) && hasGenericAddonMenuPermission(spec, menu)
}

func hasGenericAddonMenuHint(spec addons.MenuPage, menu *entity.AdminMenu) bool {
	return genericMenuNameMatch(spec.Name, menu.Name) || hasGenericAddonMenuPermission(spec, menu)
}

func genericMenuNameMatch(module, name string) bool {
	return strings.EqualFold(name, module+"Index")
}

func hasGenericAddonMenuPermission(spec addons.MenuPage, menu *entity.AdminMenu) bool {
	for _, permission := range strings.Split(menu.Permissions, ",") {
		for _, operation := range spec.Operations {
			if permission == "/"+spec.Name+"/"+operation {
				return true
			}
		}
	}
	return false
}

func addonMenuParentEvidence(addon, module string, declaration addons.MenuDeclaration, menu *entity.AdminMenu, menus []*entity.AdminMenu) bool {
	byID := make(map[int64]*entity.AdminMenu, len(menus))
	for _, candidate := range menus {
		byID[candidate.Id] = candidate
	}
	seen := make(map[int64]bool)
	parentID := menu.Pid
	for parentID > 0 && !seen[parentID] {
		seen[parentID] = true
		parent := byID[parentID]
		if parent == nil {
			return false
		}
		if parent.Name == addon || hasPathSegment(parent.Path, addon) || strings.Contains(parent.Component, "/addons/"+addon+"/") || strings.Contains(parent.Redirect, "/addons/"+addon+"/") {
			return true
		}
		for _, title := range declaration.ParentTitles {
			if strings.EqualFold(parent.Title, title) {
				return true
			}
		}
		for _, keyword := range declaration.ParentKeywords {
			if strings.Contains(parent.Title, keyword) {
				return true
			}
		}
		for _, keyword := range declaration.ParentFoldKeywords {
			if strings.Contains(strings.ToLower(parent.Title), keyword) {
				return true
			}
		}
		if parent.Redirect == "/"+module+"/index" || strings.Contains(parent.Redirect, "/"+addon+"/"+module+"/") {
			return true
		}
		parentID = parent.Pid
	}
	return false
}

func hasPathSegment(path, segment string) bool {
	for _, part := range strings.Split(strings.Trim(path, "/"), "/") {
		if strings.EqualFold(part, segment) {
			return true
		}
	}
	return false
}

func addonMenuComponent(addon, module string) string {
	return "/addons/" + addon + "/" + module + "/index"
}

func migrateAddonPermissions(addon, module, permissions string, drop []string) string {
	items := strings.Split(permissions, ",")
	result := items[:0]
	prefix := "/" + module + "/"
	for _, permission := range items {
		if slices.Contains(drop, permission) {
			continue
		}
		if strings.HasPrefix(permission, prefix) && !strings.HasPrefix(permission, "/"+addon+prefix) {
			permission = "/" + addon + permission
		}
		result = append(result, permission)
	}
	return strings.Join(result, ",")
}

func containsPermission(permissions, permission string) bool {
	for _, current := range strings.Split(permissions, ",") {
		if current == permission {
			return true
		}
	}
	return false
}

func appendPermission(permissions, permission string) string {
	if permissions == "" {
		return permission
	}
	return permissions + "," + permission
}

func hasAddonPagePermission(menus []*entity.AdminMenu, page *entity.AdminMenu, permission string) bool {
	if containsPermission(page.Permissions, permission) {
		return true
	}
	for _, menu := range menus {
		if menu.Id != page.Id && isDescendantOf(menu, page, menus) && containsPermission(menu.Permissions, permission) {
			return true
		}
	}
	return false
}

func isDescendantOf(menu, ancestor *entity.AdminMenu, menus []*entity.AdminMenu) bool {
	byID := make(map[int64]*entity.AdminMenu, len(menus))
	for _, candidate := range menus {
		byID[candidate.Id] = candidate
	}
	seen := map[int64]bool{}
	parentID := menu.Pid
	for parentID > 0 && !seen[parentID] {
		if parentID == ancestor.Id {
			return true
		}
		seen[parentID] = true
		parent := byID[parentID]
		if parent == nil {
			return false
		}
		parentID = parent.Pid
	}
	return false
}
