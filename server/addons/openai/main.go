package openai

import (
	_ "embed"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/openai/global"
	_ "hotgo/addons/openai/logic"
	"hotgo/addons/openai/router"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

//go:embed addon.json
var metadata []byte

type module struct{ *addons.Base }

func init() {
	addons.RegisterModule(&module{addons.NewBase("openai", metadata, addons.Routes{
		Init: global.Init, Middleware: func(r *ghttp.Request) { service.Middleware().Addon(r) },
		Bind: []addons.Route{router.Admin, router.Api}, Legacy: router.ApiLegacy,
	})})
}
