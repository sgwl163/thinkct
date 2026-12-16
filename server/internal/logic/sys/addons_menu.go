package sys

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/addontransfer"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

// addonWithMenus 将默认菜单初始化接入原有安装事务，不改变插件接口和开发者钩子。
type addonWithMenus struct {
	addons.Module
	ctx   context.Context
	fresh *addons.Manifest
	run   *addontransfer.UpgradeRun
}
type menuIDsKey struct{}

func (m *addonWithMenus) EnsureSchema(ctx context.Context) error {
	return addons.EnsureSchema(ctx, m.Module)
}

func (m *addonWithMenus) Ctx() context.Context { return m.ctx }

func (m *addonWithMenus) Install(ctx context.Context) error {
	if err := m.Module.Install(ctx); err != nil {
		return err
	}
	if m.fresh == nil {
		return m.syncMenus(ctx)
	}
	var ids []int64
	if err := m.syncMenus(context.WithValue(ctx, menuIDsKey{}, &ids)); err != nil {
		return err
	}
	tx := gdb.TXFromCtx(ctx, g.DB().GetGroup())
	if tx == nil {
		return gerror.New("缺少插件安装事务")
	}
	return addontransfer.Record(ctx, tx.GetSqlTX(), *m.fresh, ids)
}

func (m *addonWithMenus) completeUpgrade(ctx context.Context) error {
	change := m.Upgrade
	if m.run.Status == consts.AddonsInstallStatusPurged {
		change = m.Install
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := m.run.VerifyMenus(ctx, tx.GetSqlTX()); err != nil {
			return err
		}
		var ids []int64
		if err := change(context.WithValue(ctx, menuIDsKey{}, &ids)); err != nil {
			return err
		}
		return m.run.Finish(ctx, tx.GetSqlTX(), ids)
	})
}

func (m *addonWithMenus) Upgrade(ctx context.Context) error {
	if err := m.Module.Upgrade(ctx); err != nil {
		return err
	}
	return m.syncMenus(ctx)
}

func (m *addonWithMenus) syncMenus(ctx context.Context) error {
	skeleton := m.GetSkeleton()
	if declaration, ok := addons.GetMenu(skeleton.Name); ok {
		return syncDeclaredAddonMenus(ctx, skeleton.Name, declaration)
	}
	return syncAddonMenus(ctx, skeleton)
}

// registeredAddon 只使用服务端注册信息，避免信任列表请求携带的标签、路径等字段。
func registeredAddon(name string) (addons.Module, error) {
	if m, ok := addons.LookupModule(name); ok {
		return m, nil
	}
	return nil, gerror.New("插件不存在，请确认插件已注册并重启服务")
}

func addonMenuName(name string) string { return consts.AddonsTag + name }

// findAddonMenuRoot 优先使用固定编码，其次复用只属于该插件的人工一级目录。
// 不移动既有菜单，也不把其他插件或主模块的目录误认为本插件目录。
func findAddonMenuRoot(menus []*entity.AdminMenu, name string) (*entity.AdminMenu, error) {
	byID := make(map[int64]*entity.AdminMenu, len(menus))
	for _, menu := range menus {
		byID[menu.Id] = menu
		if menu.Name == addonMenuName(name) {
			if menu.Pid != 0 || menu.Type != 1 || menu.Component != "LAYOUT" {
				return nil, gerror.New("插件一级菜单编码已被其他菜单占用，请先在菜单管理中核对")
			}
		}
	}
	for _, menu := range menus {
		if menu.Name == addonMenuName(name) {
			return menu, nil
		}
	}
	top := func(menu *entity.AdminMenu) *entity.AdminMenu {
		seen := map[int64]bool{}
		for menu != nil && menu.Pid > 0 {
			if seen[menu.Id] {
				return nil
			}
			seen[menu.Id] = true
			menu = byID[menu.Pid]
		}
		return menu
	}
	prefix := "/addons/" + name + "/"
	// 旧生成器也会为单个业务模块建立 LAYOUT 一级目录，不能将它当作插件总目录。
	moduleRoots := make(map[int64]bool)
	for _, menu := range menus {
		parent := byID[menu.Pid]
		if parent != nil && menu.Type == 2 && menu.Name == parent.Name+"Index" && menu.Component == prefix+parent.Name+"/index" {
			moduleRoots[parent.Id] = true
		}
	}
	var root *entity.AdminMenu
	for _, menu := range menus {
		if !strings.HasPrefix(menu.Component, prefix) {
			continue
		}
		candidate := top(menu)
		if candidate == nil || candidate.Type != 1 || candidate.Component != "LAYOUT" || moduleRoots[candidate.Id] {
			continue
		}
		if root != nil && root.Id != candidate.Id {
			return nil, nil
		}
		root = candidate
	}
	if root != nil {
		for _, menu := range menus {
			if menu.Type != 2 {
				continue
			}
			ancestor := top(menu)
			if ancestor != nil && ancestor.Id == root.Id && !strings.HasPrefix(menu.Component, prefix) {
				return nil, nil
			}
		}
	}
	return root, nil
}

type addonMenuPage struct {
	module, component string
	config            bool
}

// addonMenuPages 只识别脚手架配置页和标准模块入口，不把弹窗和子组件当成菜单。
// 源码未随二进制部署时返回空页面列表，仍可复用数据库中已有菜单。
func addonMenuPages(ctx context.Context, name string) ([]addonMenuPage, error) {
	config, err := service.SysConfig().GetLoadGenerate(ctx)
	if err != nil {
		return nil, gerror.Wrap(err, "读取插件页面生成配置失败")
	}
	if config == nil || config.Addon == nil || config.Addon.WebViewsPath == "" {
		return nil, nil
	}
	base := strings.ReplaceAll(config.Addon.WebViewsPath, "{$name}", name)
	base, err = filepath.Abs(base)
	if err != nil {
		return nil, gerror.Wrap(err, "解析插件页面目录失败")
	}
	info, err := os.Lstat(base)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "读取插件页面目录失败")
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, gerror.New("插件页面目录必须为普通目录")
	}
	normalized := filepath.ToSlash(base)
	marker := "/web/src/views/"
	index := strings.LastIndex(normalized, marker)
	if index < 0 {
		return nil, gerror.New("插件页面目录必须位于 web/src/views 下")
	}
	componentBase := "/" + strings.Trim(normalized[index+len(marker):], "/")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, gerror.Wrap(err, "读取插件页面文件失败")
	}
	var pages []addonMenuPage
	regularFile := func(path string) (bool, error) {
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return info.Mode().IsRegular(), nil
	}
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() {
			continue
		}
		module := entry.Name()
		if module == "components" || module == "component" || strings.HasPrefix(module, ".") {
			continue
		}
		filename := "index.vue"
		isConfig := module == "config"
		if isConfig {
			filename = "system.vue"
		}
		ok, err := regularFile(filepath.Join(base, module, filename))
		if err != nil {
			return nil, gerror.Wrap(err, "检查插件页面入口失败")
		}
		if !ok {
			continue
		}
		pages = append(pages, addonMenuPage{module: module, component: componentBase + "/" + module + "/" + strings.TrimSuffix(filename, ".vue"), config: isConfig})
	}
	return pages, nil
}

func syncAddonMenus(ctx context.Context, skeleton *addons.Skeleton) error {
	pages, err := addonMenuPages(ctx, skeleton.Name)
	if err != nil {
		return err
	}
	var menus []*entity.AdminMenu
	if err = dao.AdminMenu.Ctx(ctx).Scan(&menus); err != nil {
		return gerror.Wrap(err, "查询插件菜单失败")
	}
	root, err := findAddonMenuRoot(menus, skeleton.Name)
	if err != nil {
		return err
	}
	if root == nil {
		root = &entity.AdminMenu{Name: addonMenuName(skeleton.Name), Title: skeleton.Label, Path: "/addons/" + skeleton.Name, Type: 1, Component: "LAYOUT", AlwaysShow: 1, Sort: 99, Status: consts.StatusEnabled, Icon: consts.AddonsGroupIconMap[skeleton.Group]}
		if root.Title == "" {
			root.Title = skeleton.Name
		}
		if err = insertAddonMenu(ctx, skeleton.Name, root, menus); err != nil {
			return err
		}
		menus = append(menus, root)
	}
	var records []*entity.SysGenCodes
	if len(pages) > 0 {
		if err = dao.SysGenCodes.Ctx(ctx).Where(dao.SysGenCodes.Columns().AddonName, skeleton.Name).Scan(&records); err != nil {
			return gerror.Wrap(err, "读取插件代码生成配置失败")
		}
	}
	for _, page := range pages {
		var menu *entity.AdminMenu
		var generation *entity.SysGenCodes
		matches := make([]*entity.SysGenCodes, 0, 1)
		if !page.config {
			for _, record := range records {
				if gstr.LcFirst(record.VarName) == page.module && (record.GenType == consts.GenCodesTypeCurd || record.GenType == consts.GenCodesTypeTree) {
					matches = append(matches, record)
				}
			}
			if len(matches) == 1 {
				generation = matches[0]
			} else if len(matches) > 1 {
				return gerror.Newf("插件 %s 的模块 %s 匹配到多个生成配置，请先核对", skeleton.Name, page.module)
			}
		}
		for _, existing := range menus {
			if existing.Type != 2 || existing.Component != page.component {
				continue
			}
			if menu != nil {
				return gerror.Newf("插件 %s 的页面 %s 匹配到多个菜单，请先核对菜单归属", skeleton.Name, page.module)
			}
			menu = existing
		}
		if menu != nil && generation != nil && menu.GenCodesId != 0 && menu.GenCodesId != generation.Id {
			return gerror.Newf("插件 %s 的页面 %s 已关联其他生成配置，请先核对菜单归属", skeleton.Name, page.module)
		}
		if menu == nil {
			menu = &entity.AdminMenu{Pid: root.Id, Name: addonMenuName(skeleton.Name) + "_" + page.module, Title: skeleton.Label + "-" + page.module, Path: page.module, Type: 2, Component: page.component, Sort: 99, Status: consts.StatusEnabled}
			if page.config {
				menu.Title = skeleton.Label + "配置"
				menu.Permissions = "/" + skeleton.Name + "/config/get"
			} else if generation != nil {
				menu.Name = gstr.LcFirst(generation.VarName)
				menu.Title = generation.TableComment
				menu.Permissions = "/" + skeleton.Name + "/" + page.module + "/list"
			}
			if err = insertAddonMenu(ctx, skeleton.Name, menu, menus); err != nil {
				return err
			}
			menus = append(menus, menu)
		}
		if page.config {
			permission := "/" + skeleton.Name + "/config/update"
			exists := false
			for _, existing := range menus {
				if existing.Pid == menu.Id && gstr.InArray(strings.Split(existing.Permissions, ","), permission) {
					exists = true
					break
				}
			}
			if !exists {
				button := &entity.AdminMenu{Pid: menu.Id, Name: addonMenuName(skeleton.Name) + "_config_update", Title: skeleton.Label + "配置保存", Type: 3, Permissions: permission, Sort: 10, Status: consts.StatusEnabled}
				if err = insertAddonMenu(ctx, skeleton.Name, button, menus); err != nil {
					return err
				}
				menus = append(menus, button)
			}
		}
	}
	return nil
}

// 仅对跨目录重名的新子菜单加包名前缀，保留全局编码和同级路由约束。
func resolveAddonMenuTitle(addon string, menu *entity.AdminMenu, existing []*entity.AdminMenu) error {
	qualified := addon + "-" + menu.Title
	var duplicate bool
	var occupied *entity.AdminMenu
	for _, other := range existing {
		if other.Name == menu.Name {
			return gerror.Newf("插件菜单编码 %s 已被菜单 %s（ID %d）占用", menu.Name, other.Title, other.Id)
		}
		if other.Pid == menu.Pid && menu.Type != 3 && other.Path == menu.Path {
			return gerror.Newf("插件菜单路由 %s 已被同级菜单 %s（ID %d）占用", menu.Path, other.Title, other.Id)
		}
		if other.Title == menu.Title {
			if other.Pid == menu.Pid || menu.Pid == 0 {
				return gerror.Newf("插件菜单名称 %s 与已有菜单（ID %d）冲突", menu.Title, other.Id)
			}
			duplicate = true
		}
		if other.Title == qualified {
			occupied = other
		}
	}
	if duplicate {
		if occupied != nil {
			return gerror.Newf("插件菜单名称 %s 已被占用（ID %d）", qualified, occupied.Id)
		}
		menu.Title = qualified
	}
	return nil
}

// insertAddonMenu 复用菜单输入校验和关系树维护；只插入缺失项，不覆盖人工菜单。
func insertAddonMenu(ctx context.Context, addon string, menu *entity.AdminMenu, existing []*entity.AdminMenu) error {
	if err := resolveAddonMenuTitle(addon, menu, existing); err != nil {
		return err
	}
	in := &adminin.MenuEditInp{AdminMenu: *menu}
	if err := in.Filter(ctx); err != nil {
		return err
	}
	var err error
	menu.Pid, menu.Level, menu.Tree, err = hgorm.AutoUpdateTree(ctx, &dao.AdminMenu, 0, menu.Pid)
	if err != nil {
		return gerror.Wrap(err, "生成插件菜单关系树失败")
	}
	menu.Id, err = dao.AdminMenu.Ctx(ctx).Data(menu).OmitEmptyData().InsertAndGetId()
	if err != nil {
		return gerror.Wrap(err, "创建插件菜单失败")
	}
	if ids, ok := ctx.Value(menuIDsKey{}).(*[]int64); ok {
		*ids = append(*ids, menu.Id)
	}
	return nil
}
