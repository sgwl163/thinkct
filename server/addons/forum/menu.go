package forum

import "hotgo/internal/library/addons"

func init() {
	addons.RegisterMenu("forum", addons.MenuDeclaration{
		RootTitle:            "社区论坛",
		ModuleDirectories:    true,
		DropChildPermissions: []string{"/topic/status"},
		Pages: []addons.MenuPage{
			{Name: "category", Title: "社区板块", LegacyComponents: []string{"/forum/category/index", "/views/forum/category/index"}, Operations: []string{"list", "view", "edit", "delete", "export", "status", "maxSort"}},
			{Name: "topic", Title: "社区主题", LegacyComponents: []string{"/forum/topic/index", "/views/forum/topic/index"}, Operations: []string{"list", "view", "edit", "delete", "export"}},
			{Name: "comment", Title: "评论管理", LegacyComponents: []string{"/forum/comment/index", "/views/forum/comment/index"}, Operations: []string{"list", "view", "edit", "delete", "export"}},
			{Name: "report", Title: "社区举报", LegacyComponents: []string{"/forum/report/index", "/views/forum/report/index"}, Operations: []string{"list", "view", "edit", "delete", "export"}},
		},
	})
}
