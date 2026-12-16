package sysin

import "github.com/gogf/gf/v2/os/gtime"

type IndexTestInp struct {
	Name string `json:"name" v:"length:1,100" dc:"测试名称"`
}

type IndexTestModel struct {
	Name   string      `json:"name" dc:"名称"`
	Module string      `json:"module" dc:"插件模块信息"`
	Time   *gtime.Time `json:"time" dc:"服务器时间"`
}
