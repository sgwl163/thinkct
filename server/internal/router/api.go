// Package router
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package router

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/consts"
	apicommon "hotgo/internal/controller/api/common"
	"hotgo/internal/controller/api/member"
	"hotgo/internal/controller/api/pay"
	"hotgo/internal/controller/api/shop"
	"hotgo/internal/controller/api/site"
	"hotgo/internal/controller/api/user"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

// Api 前台路由
func Api(ctx context.Context, group *ghttp.RouterGroup) {
	group.Bind(
		apicommon.Site, // 健康检查，路径 /health
	)
	group.Group(simple.RouterPrefix(ctx, consts.AppApi), func(group *ghttp.RouterGroup) {
		group.Bind(
			pay.NewV1(), // 支付异步通知
		)
		group.Group("/", func(group *ghttp.RouterGroup) {
			group.Middleware(service.Middleware().OptionalApiAuth)
			group.Bind(site.NewV1()) // 前台站点支持可选会员身份
		})
		group.Middleware(service.Middleware().ApiAuth)
		group.Bind(
			user.NewV1(),   // 用户登录等接口
			shop.NewV1(),   // 商城订单前台接口
			member.NewV1(), // 会员
		)
	})
}
