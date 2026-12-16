// Package admin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package admin

import (
	"context"
	"encoding/json"
	"strconv"

	"hotgo/api/admin/role"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmode"
)

type sAdminMenu struct{}

func NewAdminMenu() *sAdminMenu {
	return &sAdminMenu{}
}

func init() {
	service.RegisterAdminMenu(NewAdminMenu())
}

// Model Orm模型
func (s *sAdminMenu) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.AdminMenu.Ctx(ctx), option...)
}

// menuDeleteIDs accepts a single ID or an array, rejecting non-positive and fractional values.
func menuDeleteIDs(value any) ([]int64, error) {
	raw, err := json.Marshal(value)
	if err != nil || len(raw) == 0 {
		return nil, gerror.New("菜单ID无效")
	}
	items := []json.RawMessage{raw}
	if raw[0] == '[' {
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, gerror.New("菜单ID无效")
		}
	}
	if len(items) == 0 {
		return nil, gerror.New("请选择要删除的菜单")
	}
	ids := make([]int64, 0, len(items))
	seen := make(map[int64]struct{}, len(items))
	for _, item := range items {
		var rawID string
		if len(item) > 0 && item[0] == '"' {
			if err := json.Unmarshal(item, &rawID); err != nil {
				return nil, gerror.New("菜单ID无效")
			}
		} else {
			rawID = string(item)
		}
		if rawID == "" {
			return nil, gerror.New("菜单ID无效")
		}
		for _, digit := range rawID {
			if digit < '0' || digit > '9' {
				return nil, gerror.New("菜单ID无效")
			}
		}
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || id <= 0 {
			return nil, gerror.New("菜单ID无效")
		}
		if _, ok := seen[id]; !ok {
			ids = append(ids, id)
			seen[id] = struct{}{}
		}
	}
	return ids, nil
}

// Delete deletes one or more menus atomically, without implicitly deleting unselected children.
func (s *sAdminMenu) Delete(ctx context.Context, in *adminin.MenuDeleteInp) (err error) {
	ids, err := menuDeleteIDs(in.Id)
	if err != nil {
		return err
	}
	idSet := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	err = dao.AdminMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var menus []entity.AdminMenu
		if err := dao.AdminMenu.Ctx(ctx).WhereIn(dao.AdminMenu.Columns().Id, ids).OrderAsc(dao.AdminMenu.Columns().Level).LockUpdate().Scan(&menus); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if len(menus) != len(ids) {
			return gerror.New("部分菜单已不存在，请刷新后重试")
		}

		menuTitles := make(map[int64]string, len(menus))
		for _, menu := range menus {
			menuTitles[menu.Id] = menu.Title
		}
		var children []entity.AdminMenu
		if err := dao.AdminMenu.Ctx(ctx).WhereIn(dao.AdminMenu.Columns().Pid, ids).LockUpdate().Scan(&children); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		for _, child := range children {
			if _, selected := idSet[child.Id]; !selected {
				return gerror.Newf("请先选择或删除“%s”下的所有子菜单", menuTitles[child.Pid])
			}
		}

		if _, err := dao.AdminRoleMenu.Ctx(ctx).WhereIn(dao.AdminRoleMenu.Columns().MenuId, ids).Delete(); err != nil {
			return gerror.Wrap(err, "清理菜单角色权限失败")
		}
		// Delete deepest nodes first to preserve the existing single-delete constraint.
		for i := len(menus) - 1; i >= 0; i-- {
			result, err := dao.AdminMenu.Ctx(ctx).Where(dao.AdminMenu.Columns().Id, menus[i].Id).Delete()
			if err != nil {
				return gerror.Wrap(err, consts.ErrorORM)
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return gerror.Wrap(err, consts.ErrorORM)
			}
			if affected != 1 {
				return gerror.New("菜单数据已变更，请刷新后重试")
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := casbin.Refresh(ctx); err != nil {
		return gerror.Wrap(err, "菜单已删除，但权限刷新失败，请重试权限刷新或重启服务")
	}
	return nil
}

// VerifyUnique 验证菜单唯一属性
func (s *sAdminMenu) VerifyUnique(ctx context.Context, in *adminin.VerifyUniqueInp) (err error) {
	if in.Where == nil {
		return
	}

	cols := dao.AdminMenu.Columns()
	for k := range in.Where {
		if k != cols.Name && k != cols.Title && k != cols.Pid {
			return gerror.Newf("字段 [ %v ] 未配置唯一属性验证", k)
		}
	}
	// 菜单编码全局唯一，显示名称仅在目标父菜单下唯一。
	if name := in.Where[cols.Name]; name != nil && name != "" {
		if err = hgorm.IsUnique(ctx, &dao.AdminMenu, g.Map{cols.Name: name}, "菜单编码已存在，请换一个", in.Id); err != nil {
			return err
		}
	}
	if title := in.Where[cols.Title]; title != nil && title != "" {
		pid := max(gconv.Int64(in.Where[cols.Pid]), 0)
		return hgorm.IsUnique(ctx, &dao.AdminMenu, g.Map{cols.Pid: pid, cols.Title: title}, "同一上级菜单下已存在该名称，请换一个", in.Id)
	}
	return nil
}

// Edit 修改/新增
func (s *sAdminMenu) Edit(ctx context.Context, in *adminin.MenuEditInp) (err error) {
	// 验证唯一性
	err = s.VerifyUnique(ctx, &adminin.VerifyUniqueInp{
		Id: in.Id,
		Where: g.Map{
			dao.AdminMenu.Columns().Pid:   in.Pid,
			dao.AdminMenu.Columns().Title: in.Title,
			dao.AdminMenu.Columns().Name:  in.Name,
		},
	})
	if err != nil {
		return
	}

	if (in.Type == 1 || in.Type == 2) && len(in.Component) == 0 {
		err = gerror.Newf("请先设置目录组件/路径")
		return
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		in.Pid, in.Level, in.Tree, err = hgorm.AutoUpdateTree(ctx, &dao.AdminMenu, in.Id, in.Pid)
		if err != nil {
			return err
		}

		if in.Id > 0 {
			if _, err = dao.AdminMenu.Ctx(ctx).Where(dao.AdminMenu.Columns().Id, in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改菜单失败！")
				return err
			}
		} else {
			if _, err = dao.AdminMenu.Ctx(ctx).Data(in).OmitEmptyData().Insert(); err != nil {
				err = gerror.Wrap(err, "新增菜单失败！")
				return err
			}
		}
		return casbin.Refresh(ctx)
	})
}

// List 获取菜单列表
func (s *sAdminMenu) List(ctx context.Context, in *adminin.MenuListInp) (res *adminin.MenuListModel, err error) {
	var models []*entity.AdminMenu
	if err = dao.AdminMenu.Ctx(ctx).Order("sort asc,id desc").Scan(&models); err != nil {
		return
	}

	addonDisabledIDs, err := loadDirectAddonDisabledMenuIDs(ctx, models)
	if err != nil {
		return nil, gerror.Wrap(err, "读取插件菜单状态失败")
	}

	res = new(adminin.MenuListModel)
	res.List = s.treeList(0, models)
	markAddonDisabledMenuTree(res.List, addonDisabledIDs)
	return
}

// genNaiveMenus 生成NaiveUI菜单格式
func (s *sAdminMenu) genNaiveMenus(menus []*adminin.MenuRouteSummary) (sources []*adminin.MenuRoute) {
	for _, men := range menus {
		var source = new(adminin.MenuRoute)
		source.Name = men.Name
		source.Path = men.Path
		source.Redirect = men.Redirect
		source.Component = men.Component
		source.Meta = &adminin.MenuRouteMeta{
			Title:      men.Title,
			Icon:       men.Icon,
			KeepAlive:  men.KeepAlive == 1,
			Hidden:     men.Hidden == 1,
			Sort:       men.Sort,
			AlwaysShow: men.AlwaysShow == 1,
			ActiveMenu: men.ActiveMenu,
			IsRoot:     men.IsRoot == 1,
			FrameSrc:   men.FrameSrc,
			//Permissions: men.Permissions,
			Affix: men.Affix == 1,
			Type:  men.Type,
		}
		if len(men.Children) > 0 {
			source.Children = append(source.Children, s.genNaiveMenus(men.Children)...)
		}
		sources = append(sources, source)
	}
	return
}

// getChildrenList 生成菜单树
func (s *sAdminMenu) getChildrenList(menu *adminin.MenuRouteSummary, treeMap map[string][]*adminin.MenuRouteSummary) (err error) {
	menu.Children = treeMap[gconv.String(menu.Id)]
	for i := 0; i < len(menu.Children); i++ {
		if err = s.getChildrenList(menu.Children[i], treeMap); err != nil {
			return
		}
	}
	return
}

// GetMenuList 获取菜单列表
func (s *sAdminMenu) GetMenuList(ctx context.Context, memberId int64) (res *role.DynamicRes, err error) {
	var (
		allMenus []*adminin.MenuRouteSummary
		menus    []*adminin.MenuRouteSummary
		treeMap  = make(map[string][]*adminin.MenuRouteSummary)
		mod      = dao.AdminMenu.Ctx(ctx).Where(dao.AdminMenu.Columns().Status, consts.StatusEnabled).WhereIn(dao.AdminMenu.Columns().Type, []int{1, 2})
	)

	// 非超管验证允许的菜单列表
	if !service.AdminMember().VerifySuperId(ctx, memberId) {
		menuIds, err := dao.AdminRoleMenu.Ctx(ctx).Fields(dao.AdminRoleMenu.Columns().MenuId).Where(dao.AdminRoleMenu.Columns().RoleId, contexts.GetRoleId(ctx)).Array()
		if err != nil {
			return nil, err
		}
		if len(menuIds) > 0 {
			// Include every ancestor of an assigned menu so nested addon menus remain
			// connected to the root when a role is assigned only the page or module.
			allowed := make(map[string]struct{}, len(menuIds))
			frontier := menuIds
			for _, id := range menuIds {
				allowed[gconv.String(id)] = struct{}{}
			}
			for len(frontier) > 0 {
				pidList, err := dao.AdminMenu.Ctx(ctx).Fields(dao.AdminMenu.Columns().Pid).WhereIn(dao.AdminMenu.Columns().Id, frontier).Group("pid").Array()
				if err != nil {
					return nil, err
				}
				next := make(gdb.Array, 0, len(pidList))
				for _, pid := range pidList {
					if pid.IsEmpty() || pid.Int64() <= 0 {
						continue
					}
					key := pid.String()
					if _, exists := allowed[key]; exists {
						continue
					}
					allowed[key] = struct{}{}
					next = append(next, pid)
				}
				menuIds = append(menuIds, next...)
				frontier = next
			}
		}
		mod = mod.Where(dao.AdminMenu.Columns().Id, menuIds)
	}

	if err = mod.Order(dao.AdminMenu.Columns().Sort, dao.AdminMenu.Columns().Id, "desc").Scan(&allMenus); err != nil || len(allMenus) == 0 {
		return
	}
	allMenus, err = filterDisabledAddonRouteMenus(ctx, allMenus)
	if err != nil || len(allMenus) == 0 {
		return
	}

	// 生产环境下隐藏一些菜单
	if gmode.IsProduct() {
		newMenus := make([]*adminin.MenuRouteSummary, 0)
		devMenus := []string{"Develops", "doc"} // 如果你还有其他需要在生产环境隐藏的菜单，将菜单别名加入即可
		for _, menu := range allMenus {
			if !validate.InSlice(devMenus, menu.Name) {
				newMenus = append(newMenus, menu)
			}
		}
		allMenus = newMenus
	}

	for _, v := range allMenus {
		treeMap[gconv.String(v.Pid)] = append(treeMap[gconv.String(v.Pid)], v)
	}

	menus = treeMap["0"]
	for i := 0; i < len(menus); i++ {
		err = s.getChildrenList(menus[i], treeMap)
	}

	res = new(role.DynamicRes)
	res.List = append(res.List, s.genNaiveMenus(menus)...)
	return
}

// LoginPermissions 获取登录成功后的细粒度权限
func (s *sAdminMenu) LoginPermissions(ctx context.Context, memberId int64) (lists adminin.MemberLoginPermissions, err error) {
	var (
		menus []*entity.AdminMenu
		mod   = dao.AdminMenu.Ctx(ctx).
			Where(dao.AdminMenu.Columns().Status, consts.StatusEnabled)
	)

	// 非超管验证允许的菜单列表
	if !service.AdminMember().VerifySuperId(ctx, memberId) {
		menuIds, err := dao.AdminRoleMenu.Ctx(ctx).Fields(dao.AdminRoleMenu.Columns().MenuId).Where(dao.AdminRoleMenu.Columns().RoleId, contexts.GetRoleId(ctx)).Array()
		if err != nil {
			return nil, err
		}
		mod = mod.Where("id", menuIds)
	}

	if err = mod.Scan(&menus); err != nil {
		return
	}
	menus, err = filterDisabledAddonMenus(ctx, menus)
	if err != nil {
		return
	}

	// Apply the non-empty-permission projection after walking the full menu tree,
	// so addon roots and directories with empty permissions remain available for ownership checks.
	for _, menu := range menus {
		if menu.Permissions == "" {
			continue
		}
		for _, p := range gstr.Explode(`,`, menu.Permissions) {
			lists = append(lists, p)
		}
	}
	if len(lists) == 0 {
		lists = append(lists, "value")
		return
	}

	lists = convert.UniqueSlice(lists)
	return
}

// treeList 树状列表
func markAddonDisabledMenuTree(nodes []*adminin.MenuTree, disabledIDs map[int64]struct{}) {
	for _, node := range nodes {
		_, node.AddonDisabled = disabledIDs[node.Id]
		markAddonDisabledMenuTree(node.Children, disabledIDs)
	}
}

func (s *sAdminMenu) treeList(pid int64, nodes []*entity.AdminMenu) (list []*adminin.MenuTree) {
	list = make([]*adminin.MenuTree, 0)
	for _, v := range nodes {
		if v.Pid == pid {
			item := new(adminin.MenuTree)
			item.AdminMenu = *v
			item.Label = v.Title
			item.Key = v.Id

			child := s.treeList(v.Id, nodes)
			if len(child) > 0 {
				item.Children = child
			}
			list = append(list, item)
		}
	}
	return
}

// GetFastList 获取菜单列表
func (s *sAdminMenu) GetFastList(ctx context.Context) (res map[int64]*entity.AdminMenu, err error) {
	var models []*entity.AdminMenu
	if err = dao.AdminMenu.Ctx(ctx).Scan(&models); err != nil {
		return
	}

	res = make(map[int64]*entity.AdminMenu, len(models))
	for _, v := range models {
		res[v.Id] = v
	}
	return
}
