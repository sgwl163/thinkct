package sys

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model/entity"
)

// 安装和升级已开启事务。先检查全部页面归属，再原地迁移，不复制角色授权。
func syncDeclaredAddonMenus(ctx context.Context, name string, declaration addons.MenuDeclaration) error {
	modules := declaration.Pages
	plan := declaration.Spec(name)
	cols := dao.AdminMenu.Columns()
	menus := make([]*entity.AdminMenu, 0)
	if err := dao.AdminMenu.Ctx(ctx).Scan(&menus); err != nil {
		return gerror.Wrap(err, "读取历史插件菜单失败")
	}

	generatedAddon, ordinaryGenerated, err := addonGenerationOwners(ctx, menus)
	if err != nil {
		return err
	}
	var generationRecords []*entity.SysGenCodes
	if err := dao.SysGenCodes.Ctx(ctx).Where(dao.SysGenCodes.Columns().AddonName, name).Scan(&generationRecords); err != nil {
		return gerror.Wrap(err, "读取插件生成配置失败")
	}
	// Resolve every legacy/canonical match before writing so ambiguous ownership
	// rolls back the install/update rather than partially migrating permissions.
	matches := make(map[string]*entity.AdminMenu, len(modules))
	claimed := make(map[int64]string, len(modules))
	for _, spec := range modules {
		page, err := findDeclaredMenuPage(name, declaration, spec, menus, generatedAddon, ordinaryGenerated)
		if err != nil {
			return err
		}
		if page == nil {
			continue
		}
		if other, ok := claimed[page.Id]; ok {
			return gerror.Newf("同一菜单同时匹配 %s 和 %s 插件页面，请先核对菜单归属", other, spec.Name)
		}
		matches[spec.Name] = page
		claimed[page.Id] = spec.Name
	}

	missing := len(matches) < len(modules)
	var root *entity.AdminMenu
	if missing || declaration.ModuleDirectories {
		if declaration.ModuleDirectories {
			for _, menu := range menus {
				if menu.Name == addonMenuName(name) {
					if menu.Pid != 0 || menu.Type != 1 || menu.Component != "LAYOUT" {
						return gerror.Newf("%s 插件菜单根编码冲突，请核对菜单", name)
					}
					root = menu
				}
			}
		} else {
			var err error
			root, err = findAddonMenuRoot(menus, name)
			if err != nil {
				return err
			}
		}
		if root == nil {
			root = plan.Root
			if err := insertAddonMenu(ctx, name, root, menus); err != nil {
				return err
			}
			menus = append(menus, root)
		}
	}

	for i, spec := range modules {
		item := plan.Pages[i]
		page := matches[spec.Name]
		if _, err := uniqueAddonGenerationID(name, spec.Name, generationRecords); err != nil {
			return err
		}
		if page == nil {
			page = item.Page
			// 普通安装沿用数据库默认排序。
			page.Sort = 0
			page.Pid = root.Id
			if directory := item.Directory; directory != nil {
				directory.Pid, directory.Sort = root.Id, 0
				if err := insertAddonMenu(ctx, name, directory, menus); err != nil {
					return err
				}
				menus = append(menus, directory)
				page.Pid = directory.Id
			}
			if err := insertAddonMenu(ctx, name, page, menus); err != nil {
				return err
			}
			menus = append(menus, page)
		} else {
			page.Component = item.Page.Component
			page.Permissions = migrateAddonPermissions(name, spec.Name, page.Permissions, nil)
			if declaration.ModuleDirectories {
				if err := moveAddonModule(ctx, root, page, spec.Name, menus); err != nil {
					return err
				}
			} else if !containsPermission(page.Permissions, item.Page.Permissions) {
				page.Permissions = appendPermission(page.Permissions, item.Page.Permissions)
			}
			if _, err := dao.AdminMenu.Ctx(ctx).WherePri(page.Id).Data(g.Map{
				cols.Component:   page.Component,
				cols.Permissions: page.Permissions,
			}).Update(); err != nil {
				return gerror.Wrapf(err, "更新 %s 插件页面路径和权限失败", spec.Name)
			}
		}

		// Migrate only permissions within this existing page subtree. Missing
		// actions are inserted as ungranted menu rows; existing role links are
		// never copied to newly-created permissions.
		for _, menu := range menus {
			if menu.Id == page.Id || !isDescendantOf(menu, page, menus) || menu.Permissions == "" {
				continue
			}
			updated := migrateAddonPermissions(name, spec.Name, menu.Permissions, declaration.DropChildPermissions)
			if updated != menu.Permissions {
				menu.Permissions = updated
				if _, err := dao.AdminMenu.Ctx(ctx).WherePri(menu.Id).Data(g.Map{cols.Permissions: updated}).Update(); err != nil {
					return gerror.Wrapf(err, "更新 %s 插件操作权限失败", spec.Name)
				}
			}
		}

		buttons := item.Buttons
		if item.MissingList != nil && matches[spec.Name] != nil {
			buttons = append(buttons, item.MissingList)
		}
		for _, button := range buttons {
			if hasAddonPagePermission(menus, page, button.Permissions) {
				continue
			}
			button.Pid = page.Id
			if err := insertAddonMenu(ctx, name, button, menus); err != nil {
				return err
			}
			menus = append(menus, button)
		}
	}
	return nil
}

// 旧生成器的模块目录连同子树一起移动，保留各级菜单 ID。
func moveAddonModule(ctx context.Context, root, page *entity.AdminMenu, module string, menus []*entity.AdminMenu) error {
	target := page
	cols := dao.AdminMenu.Columns()
	data := g.Map{}
	for _, parent := range menus {
		if parent.Id != page.Pid || parent.Type != 1 || (parent.Component != "ParentLayout" && parent.Component != "LAYOUT") {
			continue
		}
		if parent.Name == module {
			target = parent
			data[cols.Redirect] = page.Component
		} else if parent.Pid == root.Id && parent.Name == page.ActiveMenu && page.Name == parent.Name+"Index" && parent.Redirect == page.Component {
			return nil
		}
		break
	}
	if target == page || target.Pid != root.Id {
		pid, level, tree, err := hgorm.AutoUpdateTree(ctx, &dao.AdminMenu, target.Id, root.Id)
		if err != nil {
			return gerror.Wrap(err, "迁移插件菜单关系树失败")
		}
		target.Pid, target.Level, target.Tree = pid, level, tree
		data[cols.Pid], data[cols.Level], data[cols.Tree] = pid, level, tree
	}
	_, err := dao.AdminMenu.Ctx(ctx).WherePri(target.Id).Data(data).Update()
	return gerror.Wrap(err, "更新插件菜单目录失败")
}
