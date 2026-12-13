package router

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/im/controller/websocket/handler/im"
	"hotgo/addons/im/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
	ws "hotgo/internal/websocket"
)

var registerIMEvent sync.Once

func WebSocket(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppWebSocket, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().WebSocketAuth)
		group.GET("/", ws.WsPage)
		group.GET("", ws.WsPage)
	})
	registerIMEvent.Do(func() {
		ws.RegisterMsg(ws.EventHandlers{"im/chat/send": im.Chat.SendMsg})
	})
}
