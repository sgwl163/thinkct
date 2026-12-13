package router

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/forum/controller/api"
	"hotgo/addons/forum/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

func Api(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppApi, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Group("/", func(group *ghttp.RouterGroup) {
			group.Middleware(service.Middleware().OptionalApiAuth)
			group.Bind(api.NewPublicV1())
		})
		group.Middleware(service.Middleware().ApiAuth)
		group.Bind(api.NewV1())
	})
}
