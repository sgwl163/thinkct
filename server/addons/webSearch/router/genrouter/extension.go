package genrouter

import "hotgo/addons/webSearch/controller/admin/extension"

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, extension.Extension) // 扩展管理
}
