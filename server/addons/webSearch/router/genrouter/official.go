package genrouter

import "hotgo/addons/webSearch/controller/admin/official"

func init() { LoginRequiredRouter = append(LoginRequiredRouter, official.Official) }
