package router

import (
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/webSearch/controller/api"
	"hotgo/addons/webSearch/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/service"
)

func Api(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppApi, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		// Clear the access logger's JSON copy without altering request binding.
		group.Middleware(func(r *ghttp.Request) {
			if local := contexts.Get(r.Context()); local != nil && local.Data != nil {
				local.Data["request.body"] = gjson.New(nil)
			}
			r.Middleware.Next()
		})
		group.Bind(api.Index)
		group.Middleware(service.Middleware().OptionalApiAuth)
	})
}
