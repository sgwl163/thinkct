// Package forum
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package forum

import (
	_ "embed"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/forum/global"
	_ "hotgo/addons/forum/logic"
	"hotgo/addons/forum/router"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

//go:embed addon.json
var metadata []byte

type module struct{ *addons.Base }

func init() {
	addons.RegisterModule(&module{addons.NewBase("forum", metadata, addons.Routes{
		Init: global.Init, Middleware: func(r *ghttp.Request) { service.Middleware().Addon(r) },
		Bind: []addons.Route{router.Admin, router.Api},
	})})
}
