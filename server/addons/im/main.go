package im

import (
	_ "embed"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/im/global"
	_ "hotgo/addons/im/logic"
	"hotgo/addons/im/router"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

//go:embed addon.json
var metadata []byte

type module struct{ *addons.Base }

func init() {
	addons.RegisterModule(&module{addons.NewBase("im", metadata, addons.Routes{
		Init: global.Init, Middleware: func(r *ghttp.Request) { service.Middleware().Addon(r) },
		Bind: []addons.Route{router.Admin, router.Api, router.WebSocket},
	})})
}
