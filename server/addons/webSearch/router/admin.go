package router

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/webSearch/controller/admin/sys"
	"hotgo/addons/webSearch/global"
	"hotgo/addons/webSearch/router/genrouter"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

func Admin(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppAdmin, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Bind(sys.Index)
		group.Middleware(service.Middleware().AdminAuth)
		group.Bind(sys.Home, sys.Config)
	})

	genrouter.Register(ctx, group)
}
