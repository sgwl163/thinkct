package genrouter

import (
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/service"
	"strings"
)

var (
	NoLoginRouter       []interface{}
	LoginRequiredRouter []interface{}
)

func Register(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppAdmin, "webSearch")
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(func(r *ghttp.Request) {
			if strings.HasPrefix(r.URL.Path, prefix+"/ads/") || strings.HasPrefix(r.URL.Path, prefix+"/official/") || strings.HasPrefix(r.URL.Path, prefix+"/extension/") {
				r.Response.Header().Set("Cache-Control", "no-store")
				if local := contexts.Get(r.Context()); local != nil && local.Data != nil {
					local.Data["request.body"] = gjson.New(nil)
				}
				defer func() { r.PostForm = nil }()
			}
			r.Middleware.Next()
		})
		group.Middleware(service.Middleware().AdminAuth)
		if len(LoginRequiredRouter) > 0 {
			group.Bind(LoginRequiredRouter...)
		}
	})
}
