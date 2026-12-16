package service

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type ISysAds interface {
	Admin(context.Context, string, *sysin.AdInput) (g.Map, error)
	Info(context.Context) (*sysin.AdInfo, error)
	Apply(context.Context, *sysin.AdApplication) (*sysin.AdReceipt, error)
	Event(context.Context, *sysin.AdEvent) error
	Media(context.Context, int64) ([]byte, string, error)
}

var localAds ISysAds

func RegisterSysAds(s ISysAds) { localAds = s }
func SysAds() ISysAds          { return localAds }
