package openai

import "hotgo/internal/library/addons"

func init() {
	addons.RegisterMenu("openai", addons.MenuDeclaration{
		RootTitle:          "AI助手",
		ParentKeywords:     []string{"AI助手"},
		ParentFoldKeywords: []string{"openai"},
		Pages: []addons.MenuPage{
			{Name: "apiGroup", Title: "AI接口分组", LegacyComponents: []string{"/openai/apiGroup/index", "/apiGroup/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "maxSort", "status"}},
			{Name: "apiModel", Title: "AI模型列表", LegacyComponents: []string{"/openai/apiModel/index", "/apiModel/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "maxSort", "status"}},
			{Name: "app", Title: "AI应用", LegacyComponents: []string{"/openai/app/index", "/app/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "maxSort", "status"}},
			{Name: "chatSession", Title: "聊天会话", LegacyComponents: []string{"/openai/chatSession/index", "/chatSession/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "status"}},
			{Name: "drawTask", Title: "AI绘画任务", LegacyComponents: []string{"/openai/drawTask/index", "/drawTask/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "status"}},
			{Name: "musicTask", Title: "AI音乐任务", LegacyComponents: []string{"/openai/musicTask/index", "/musicTask/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "status"}},
			{Name: "videoTask", Title: "AI视频任务", LegacyComponents: []string{"/openai/videoTask/index", "/videoTask/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "status"}},
			{Name: "openaiAppCategory", Title: "AI应用分类", LegacyComponents: []string{"/openai/openaiAppCategory/index", "/openaiAppCategory/index", "/openai/appCategory/index", "/appCategory/index"}, Operations: []string{"list", "export", "view", "edit", "delete", "maxSort", "status"}},
		},
	})
}
