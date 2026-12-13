## 模块介绍及目录

目录

- 模块介绍
- 启动流程
- 目录结构

### 模块介绍

> 定位：开发独立、临时性、工具类型的功能时推荐使用插件化开发，例如：小游戏(大转盘/消消乐/抽奖/大屏互动/红包等)、小插件(广告管理/文章管理/友情链接等等)、小模块(报名/投票/签到)、小程序、大型插件微商城等等。

> 插件模块方便多项目复用，同时完美支持多人协同开发，每个插件模块都有独立的微架构目录结构，多插件之间完全隔离。

### 启动流程

HotGo 入口文件->隐式注入(hotgo/addons/modules)->注册所有插件->初始化已安装的插件->写入路由组->根据 HotGo 正常的开发和访问流程去开发访问插件


### 目录结构

默认生成 6 个文件，另有一份来源清单。业务目录由开发者或公共代码生成器按需添加。

```text
server/addons/
├── modules/demo.go            静态注册
├── .sources/demo.json         生成文件及摘要，随源码保留
└── demo/
    ├── addon.json             基本信息、资源范围、可选配置字段
    ├── main.go                入口及路由绑定
    ├── README.MD              开发说明
    ├── logic/logic.go         业务包导入
    └── router/genrouter/init.go  生成路由入口
```

参考 FastAdmin 的 [插件生成命令](https://github.com/fastadminnet/fastadmin/blob/master/application/admin/command/Addon.php) 和 [配置字段模板](https://github.com/fastadminnet/fastadmin/blob/master/application/admin/command/Addon/stubs/config.stub)，HotGo 将插件信息和表单字段集中到编译时嵌入的清单。后台统一渲染配置，保留旧插件的独立页面。

业务插件按需增加 `api`、`controller`、`model`、`logic` 和 `service`。可参照论坛在根目录用 `menu.go` 声明菜单、`schema.go` 定义全新安装结构。版本升级可放在 `upgrade.go`。需要初始化时可自行设置 `Routes.Init`。静态资源和模板按创建选项生成到 `server/resource/addons/<插件名>/`，定时任务和队列仅在有业务需要时添加。

插件专属的数据访问代码放在插件内的 `dao/`、`dao/internal/`、`model/do/` 和 `model/entity/`。共用模型仍由宿主维护。生成模型不改变表的归属，独占表和共享依赖由开发者按实际情况在 `addon.json` 声明。打包优先收录插件目录，旧布局仍支持从宿主补齐声明的专属模型。

详细步骤见[插件开发流程](addon-flow.md)。
