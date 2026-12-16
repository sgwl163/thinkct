package router

import (
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/webSearch/controller/api"
	"hotgo/addons/webSearch/global"
	ads "hotgo/addons/webSearch/service"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/service"
	"mime"
	"strconv"
	"strings"
)

func Api(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppApi, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		// Clear the access logger's JSON copy without altering request binding.
		group.Middleware(func(r *ghttp.Request) {
			if local := contexts.Get(r.Context()); local != nil && local.Data != nil {
				local.Data["request.body"] = gjson.New(nil)
			}
			if strings.HasPrefix(r.URL.Path, prefix+"/ads/") {
				r.Response.Header().Set("Cache-Control", "no-store")
				defer func() { r.PostForm = nil }()
				contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
				if r.Method == "POST" && (r.ContentLength < 1 || r.ContentLength > 16384 || err != nil || contentType != "application/json" || r.URL.RawQuery != "") {
					r.Response.WriteStatusExit(400)
					return
				}
			}
			r.Middleware.Next()
		})
		group.GET("/ads/media/:id", func(r *ghttp.Request) {
			id, e := strconv.ParseInt(r.GetRouter("id").String(), 10, 64)
			if e != nil || id <= 0 {
				r.Response.WriteStatusExit(404)
				return
			}
			b, mime, e := ads.SysAds().Media(r.Context(), id)
			if e != nil {
				r.Response.WriteStatusExit(404)
				return
			}
			r.Response.Header().Set("Content-Type", mime)
			r.Response.Header().Set("X-Content-Type-Options", "nosniff")
			r.Response.WriteExit(b)
		})
		group.Bind(api.Index)
		group.Middleware(service.Middleware().OptionalApiAuth)
	})
}
