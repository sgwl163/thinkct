package router

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/openai/controller/api/openai"
	"hotgo/addons/openai/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/service"
)

func Api(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppApi, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().ApiAuth)
		group.Bind(&openai.Openai, &openai.App)
	})
}

// ApiLegacy binds old OpenAI endpoints while the addon is installed. These
// routes use the shared API authentication and Addon context without URL
// rewriting, preserving POST, multipart upload, and SSE behavior.
func ApiLegacy(ctx context.Context, server *ghttp.Server) {
	legacyPrefix := "/" + consts.AppApi
	server.Group(legacyPrefix, func(group *ghttp.RouterGroup) {
		group.Middleware(func(r *ghttp.Request) {
			contexts.SetAddonName(r.Context(), global.GetSkeleton().Name)
			r.Middleware.Next()
		})
		group.Middleware(service.Middleware().ApiAuth)
		group.Bind(&openai.Openai, &openai.App)
	})
}
