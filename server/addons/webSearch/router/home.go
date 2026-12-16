package router

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/webSearch/controller/home"
	"hotgo/addons/webSearch/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

func Home(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppHome, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Bind(home.Index)
	})
}
