// Package hgexample
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgexample

import (
	_ "embed"

	"github.com/gogf/gf/v2/net/ghttp"
	_ "hotgo/addons/hgexample/crons"
	"hotgo/addons/hgexample/global"
	_ "hotgo/addons/hgexample/logic"
	_ "hotgo/addons/hgexample/queues"
	"hotgo/addons/hgexample/router"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

//go:embed addon.json
var metadata []byte

type module struct{ *addons.Base }

func init() {
	addons.RegisterModule(&module{addons.NewBase("hgexample", metadata, addons.Routes{
		Init: global.Init, Middleware: func(r *ghttp.Request) { service.Middleware().Addon(r) },
		Bind: []addons.Route{router.Admin, router.Api, router.Home, router.WebSocket},
	})})
}
