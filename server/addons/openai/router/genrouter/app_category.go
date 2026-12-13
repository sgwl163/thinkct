package genrouter

import "hotgo/addons/openai/controller/admin/openai"

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, openai.OpenaiAppCategory) // AI应用分类
}
