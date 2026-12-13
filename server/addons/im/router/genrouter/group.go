package genrouter

import "hotgo/addons/im/controller/admin/im"

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, im.Group) // IM 群组
}
