package websocket

import (
	"context"
	"hotgo/addons/webSearch/api/websocket/index"
)

var Index = cIndex{}

type cIndex struct{}

func (c *cIndex) Index(context.Context, *index.IndexReq) (*index.IndexRes, error) {
	return &index.IndexRes{}, nil
}
