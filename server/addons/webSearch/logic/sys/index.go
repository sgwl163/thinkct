package sys

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/addons/webSearch/global"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
	"hotgo/internal/library/contexts"
)

type sSysIndex struct{}

func init() { service.RegisterSysIndex(&sSysIndex{}) }

func (s *sSysIndex) Test(ctx context.Context, in *sysin.IndexTestInp) (*sysin.IndexTestModel, error) {
	return &sysin.IndexTestModel{
		Name:   in.Name,
		Module: fmt.Sprintf("当前插件模块是：%s，当前应用模块是：%s", global.GetSkeleton().Name, contexts.Get(ctx).Module),
		Time:   gtime.Now(),
	}, nil
}
