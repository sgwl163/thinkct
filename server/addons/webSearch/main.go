// Package webSearch
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package webSearch

import (
	_ "embed"

	"github.com/gogf/gf/v2/net/ghttp"
	_ "hotgo/addons/webSearch/crons"
	"hotgo/addons/webSearch/global"
	_ "hotgo/addons/webSearch/logic"
	_ "hotgo/addons/webSearch/queues"
	"hotgo/addons/webSearch/router"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

//go:embed addon.json
var metadata []byte

type module struct{ *addons.Base }

func init() {
	addons.RegisterModule(&module{addons.NewBase("webSearch", metadata, addons.Routes{
		Init:       global.Init,
		Middleware: func(r *ghttp.Request) { service.Middleware().Addon(r) },
		Bind:       []addons.Route{router.Admin, router.Api, router.Home, router.WebSocket},
	})})
}
