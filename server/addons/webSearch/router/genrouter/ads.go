package genrouter

import "hotgo/addons/webSearch/controller/admin/ads"

func init() { LoginRequiredRouter = append(LoginRequiredRouter, ads.Ads) }
