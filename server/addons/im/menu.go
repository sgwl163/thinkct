package im

import "hotgo/internal/library/addons"

func init() {
	addons.RegisterMenu("im", addons.MenuDeclaration{
		RootTitle:      "即时通讯",
		ParentTitles:   []string{"IM"},
		ParentKeywords: []string{"即时通讯"},
		Pages: []addons.MenuPage{
			{Name: "conversation", Title: "会话列表管理", LegacyComponents: []string{"/im/conversation/index", "/conversation/index"}, Operations: []string{"list", "export", "view", "edit", "delete"}},
			{Name: "group", RequireParent: true, Title: "IM群组", LegacyComponents: []string{"/im/group/index", "/group/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "status"}},
			{Name: "message", Title: "IM聊天记录", LegacyComponents: []string{"/im/message/index", "/message/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "status"}},
		},
	})
}
