package genrouter

import "hotgo/addons/webSearch/controller/admin/document"

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, document.Document) // 已收录内容
}
