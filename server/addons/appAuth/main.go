// Package appAuth
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package appAuth

import (
	_ "embed"

	"github.com/gogf/gf/v2/net/ghttp"
	_ "hotgo/addons/appAuth/crons"
	"hotgo/addons/appAuth/global"
	_ "hotgo/addons/appAuth/logic"
	_ "hotgo/addons/appAuth/queues"
	"hotgo/addons/appAuth/router"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

//go:embed addon.json
var metadata []byte

type module struct{ *addons.Base }

func init() {
	addons.RegisterModule(&module{addons.NewBase("appAuth", metadata, addons.Routes{
		Init: global.Init, Middleware: func(r *ghttp.Request) { service.Middleware().Addon(r) },
		Bind: []addons.Route{router.Admin, router.Api, router.Home, router.WebSocket},
	})})
}
