package addons

import (
	"hotgo/internal/consts"
	"hotgo/internal/model/entity"
	"slices"
)

// MenuDeclaration 由插件在 init 中注册。未注册的插件仍按脚手架页面同步。
type MenuDeclaration struct {
	RootTitle string
	// ModuleDirectories 使用固定根目录，下设模块目录和隐藏列表页；否则原地迁移已有页面。
	ModuleDirectories    bool
	ParentTitles         []string // 上级标题完整匹配（忽略大小写）
	ParentKeywords       []string // 上级标题包含关键词，区分大小写
	ParentFoldKeywords   []string // 上级标题转小写后匹配
	DropChildPermissions []string // 仅清理页面后代的历史权限
	Pages                []MenuPage
}

type MenuPage struct {
	Name             string
	Title            string
	LegacyComponents []string
	Operations       []string
	RequireParent    bool // 通用 /<模块>/index 路径必须有上级归属证据
}

var menuDeclarations = make(map[string]MenuDeclaration)

// RegisterMenu 仅在插件初始化阶段调用，注册后声明只读。
func RegisterMenu(name string, declaration MenuDeclaration) {
	if _, exists := menuDeclarations[name]; exists {
		panic("重复注册插件菜单：" + name)
	}
	menuDeclarations[name] = declaration.clone()
}

// 每个生成文件只注册一个页面。读取时再合并，避免依赖 init 的执行顺序。
var generatedMenuPages = make(map[string][]MenuPage)

func RegisterGeneratedMenuPage(name string, page MenuPage) {
	page.Operations = slices.Clone(page.Operations)
	page.LegacyComponents = slices.Clone(page.LegacyComponents)
	generatedMenuPages[name] = append(generatedMenuPages[name], page)
}

func GetMenu(name string) (MenuDeclaration, bool) {
	declaration, ok := menuDeclarations[name]
	pages := generatedMenuPages[name]
	if len(pages) == 0 {
		return declaration.clone(), ok
	}
	if !ok {
		declaration.RootTitle = name
		if m, found := LookupModule(name); found && m.GetSkeleton().Label != "" {
			declaration.RootTitle = m.GetSkeleton().Label
		}
	}
	// 同名手写页面优先，保留其迁移规则和权限配置。
	declaration.Pages = slices.Clone(declaration.Pages)
	for _, page := range pages {
		if !slices.ContainsFunc(declaration.Pages, func(p MenuPage) bool { return p.Name == page.Name }) {
			declaration.Pages = append(declaration.Pages, page)
		}
	}
	return declaration.clone(), true
}

func (d MenuDeclaration) clone() MenuDeclaration {
	d.ParentTitles = slices.Clone(d.ParentTitles)
	d.ParentKeywords = slices.Clone(d.ParentKeywords)
	d.ParentFoldKeywords = slices.Clone(d.ParentFoldKeywords)
	d.DropChildPermissions = slices.Clone(d.DropChildPermissions)
	d.Pages = slices.Clone(d.Pages)
	for i := range d.Pages {
		p := &d.Pages[i]
		p.LegacyComponents = slices.Clone(p.LegacyComponents)
		p.Operations = slices.Clone(p.Operations)
	}
	return d
}

// MenuSpec 只生成新菜单的属性，父子编号和关系树由各安装流程写入。
type MenuSpec struct {
	Root  *entity.AdminMenu
	Pages []MenuPageSpec
}

type MenuPageSpec struct {
	Directory   *entity.AdminMenu
	Page        *entity.AdminMenu
	Buttons     []*entity.AdminMenu
	MissingList *entity.AdminMenu // 仅用于历史页面缺少列表权限时补建
}

func (d MenuDeclaration) Spec(name string) MenuSpec {
	root := &entity.AdminMenu{Name: consts.AddonsTag + name, Title: d.RootTitle, Path: "/addons/" + name, Type: 1, Component: "LAYOUT", AlwaysShow: 1, Sort: 99, Status: consts.StatusEnabled}
	if !d.ModuleDirectories {
		root.Icon = consts.AddonsGroupIconMap[1]
	}
	result := MenuSpec{Root: root}
	for _, module := range d.Pages {
		code := root.Name + "_" + module.Name
		prefix := "/" + name + "/" + module.Name + "/"
		page := &entity.AdminMenu{Name: code, Title: module.Title, Path: module.Name, Type: 2, Component: "/addons" + prefix + "index", AlwaysShow: 1, Status: consts.StatusEnabled, Permissions: prefix + "list", Sort: 99}
		item := MenuPageSpec{Page: page}
		if d.ModuleDirectories {
			code = name + "_" + module.Name
			item.Directory = &entity.AdminMenu{Title: module.Title, Name: code, Path: "/" + module.Name, Type: 1, Component: "ParentLayout", Redirect: page.Component, AlwaysShow: 1, Status: consts.StatusEnabled, Sort: 99}
			page.Title, page.Name, page.Path = module.Title+"列表", code+"Index", "index"
			page.Hidden, page.ActiveMenu = 1, code
		}
		for _, op := range module.Operations {
			if op == "list" {
				item.MissingList = menuButton(code, module.Title, prefix, op)
				continue
			}
			item.Buttons = append(item.Buttons, menuButton(code, module.Title, prefix, op))
		}
		result.Pages = append(result.Pages, item)
	}
	return result
}

func menuButton(code, title, prefix, op string) *entity.AdminMenu {
	return &entity.AdminMenu{Name: code + "_" + op, Title: title + "-" + op, Type: 3, Permissions: prefix + op, Sort: 99, Status: consts.StatusEnabled}
}
