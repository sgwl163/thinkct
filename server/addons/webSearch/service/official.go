package service

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type ISysOfficial interface {
	Admin(context.Context, string, *sysin.OfficialInput) (g.Map, error)
}

var localOfficial ISysOfficial

func RegisterSysOfficial(s ISysOfficial) { localOfficial = s }
func SysOfficial() ISysOfficial          { return localOfficial }
