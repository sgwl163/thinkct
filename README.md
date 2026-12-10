# HotGo-V2
<div align="center">
	<img width="140px" src="https://gmycos.facms.cn/hotgo/logo.sig.png">
    <p>
        <h1>HotGo V2</h1>
    </p>
    <p align="center">
        <a href="https://goframe.org/pages/viewpage.action?pageId=1114119" target="_blank">
	        <img src="https://img.shields.io/badge/goframe-2.10.3-green" alt="goframe">
	    </a>
	    <a href="https://v3.vuejs.org/" target="_blank">
	        <img src="https://img.shields.io/badge/vue.js-3.5.44-green" alt="vue">
	    </a>
	    <a href="https://www.naiveui.com" target="_blank">
	        <img src="https://img.shields.io/badge/naiveui-%3E2.44.1-blue" alt="naiveui">
	    </a>
		<a href="https://www.tslang.cn/" target="_blank">
	        <img src="https://img.shields.io/badge/typescript-%3E4.0.0-blue" alt="typescript">
	    </a>
		<a href="https://vitejs.dev/" target="_blank">
		    <img src="https://img.shields.io/badge/vite-%3E5.4.2-yellow" alt="vite">
		</a>
		<a href="https://github.com/bufanyun/hotgo/blob/v2.0/LICENSE" target="_blank">
		    <img src="https://img.shields.io/badge/license-MIT-success" alt="license">
		</a>
	</p>
</div>


## 平台简介
* 基于 GoFrame2 + Vue3 + NaiveUI + uniapp 的企业级全栈框架，为二次开发而生。
* 前端采用 Naive-Ui-Admin、Vue、Naive UI、uniapp。
* 企业级 AI 赋能基础开发平台，内置 AI 开发规范，适配主流 AI 开发工具，实现人机协同开发，大幅提升开发效率。

## 演示地址
-  [https://hotgo.facms.cn/admin](https://hotgo.facms.cn/admin)
>  账号：admin  密码：123456

## 开发环境与目录

- `server/` 存放 Go API 服务和插件。当前使用 Go 1.24.4 和 GoFrame 2.10.3，版本以 `server/go.mod` 为准。
- `web/` 存放 Vue 3 管理后台，使用 Vite、TypeScript 和 Naive UI。当前支持 Node.js 22.12 及以上的 22.x 版本，或 Node.js 24 及以上版本。依赖与命令以 `web/package.json` 和 `web/pnpm-lock.yaml` 为准。
- `docs/` 存放安装指南及各模块的 API 文档。

## 使用文档

[安装文档](docs/guide-zh-CN/start-installation.md) · [本地文档](docs/guide-zh-CN/README.md) · [更新历史](docs/guide-zh-CN/start-update-log.md) · [常见问题](docs/guide-zh-CN/start-issue.md)

门户接入可参考 [站点 API](docs/api_site_doc.md)、[论坛 API](docs/api_forum_doc.md) 和 [用户 API](docs/api_user_doc.md)。

## CMS 与 ThinkCT 门户

HotGo 后台负责管理站点配置、导航、栏目与内容。独立部署的 ThinkCT 门户通过 HTTP API 读取数据，并使用当前主题渲染页面。

| 接口 | 用途 |
| --- | --- |
| `GET /api/site/index` | 读取站点配置和导航 |
| `GET /api/site/home` | 读取首页聚合数据，包括轮播图 |
| `GET /api/site/channel?channel=about` | 按栏目别名读取栏目、面包屑和单页正文 |
| `GET /api/site/content` | 读取内容详情 |
| `GET /api/site/search` | 全站搜索 |
| `POST /api/site/feedback` | 提交在线留言 |

本地联调时，在 ThinkCT 的 `.env.local` 中将 `API_BACKEND_URL` 设为 HotGo 服务地址，例如 `http://localhost:8000`。先确认站点接口可访问，再启动门户。部署到其他端口时使用实际的 HotGo 地址。

### 配置 CMS 单页

1. 在后台新增或编辑栏目，将类型设置为单页（`page`）。
2. 填写一段式栏目别名和模板标识。例如别名 `about` 对应门户地址 `/about`，模板标识 `about` 对应前端主题的 `page/about.tsx`。
3. 填写栏目名称、描述和正文，启用栏目并按需设置访问权限。发布后，在门户访问栏目地址并检查实际套用的主题。

栏目别名用于 API 查询和门户路由，模板标识决定展示样式。两者可以不同。ThinkCT 通过通用栏目路由渲染单页，复用已有模板时只需配置栏目。若站点 API 返回有效的 `siteTheme`，ThinkCT 优先使用该值，也可在缺省时通过前端环境变量 `SITE_THEME` 指定 `default`、`phups` 或 `vcdon`。

## 特征
* 高生产率：极强的可扩展性，应用化、模块化、插件化机制敏捷开发，几分钟即可搭建一个应用开发骨架。
* 多应用入口：多入口分为 Admin (后台)、Home (前台页面)、Api (对外通用接口)、WebSocket (即时通讯接口)，不同的业务，进入不同的应用入口。
* 极致的插件化： 微核架构，功能隔离，高可定制性，可以渐进式开发，亦可以多人协同开发。支持一键创建插件模板、一键安装、更新、卸载插件、可以非常方便的将插件迁移到新项目中。
* 快速生成代码：无需编写代码，只需创建表进行简单配置就能生成一个完善的 CURD、树表等常用的开发代码，其中所需表单控件也是勾选即可直接生成。
* 认证机制：采用 JWT 的用户状态认证及 casbin 的权限认证
* 路由模式：得益于 GoFrame 提供了规范化的路由注册方式，无需注解自动生成api文档
* 模块化设计，面向接口开发


## 内置功能
1. 用户管理：用户是系统操作者，该功能主要完成系统用户配置。
2. 部门管理：配置系统组织机构（公司、部门、岗位），树结构展现支持数据权限。
3. 岗位管理：配置系统用户所属担任职务。
4. 菜单管理：配置系统菜单，操作权限，按钮权限标识等。
5. 角色管理：角色菜单权限分配、设置角色按机构或按上下级关系进行数据范围权限划分。
6. 字典管理：对系统中经常使用的一些特定数据进行维护，支持枚举字典和自定义方法字典。
7. 配置管理：对系统动态配置常用参数。
8. 操作日志：系统正常操作日志记录和查询；系统异常信息日志记录和查询。
9. 登录日志：系统登录日志记录查询包含登录异常。
10. 服务日志：服务端运行所产生的警告、异常、崩溃日志的详细数据和堆栈信息。
11. 支付网关：集成支付宝、微信支付、QQ支付等多种支付方式，只需简单配置即可使用。
12. 资金管理：支持在线充值、订单申请/原路退款、资金提现、资金/积分变动明细等通用模块。
13. 在线用户：当前系统中活跃用户状态监控。
14. 定时任务：在线（添加、修改、删除)任务调度包含执行结果日志。
15. 代码生成：支持自动化生成前后端代码。CURD关联表、树表、消息队列、定时任务一键生成等。
16. 插件应用：支持一键生成插件模板，每个插件之间开发隔离，拥有独立多应用入口、独立配置。完美支持多人协同开发、插件插拔不会对原系统产生影响等。
17. 服务监控：监视当前系统CPU、内存、磁盘、网络、堆栈等相关信息。
18. 附件管理：文件图片上传，大文件分片上传、断点续传，支持本地、阿里云oss、腾讯云cos、ucloud对象存储、七牛云对象存储、minio等多种上传驱动，后台一键切换配置，并集成了文件选择器。
19. TCP服务：基于gtcp的服务应用，支持长连接、断线重连、服务认证、路由分发、RPC消息、拦截器和数据绑定等。简化和规范了服务器开发流程。
20. 消息队列：同时兼容 kafka、redis、rocketmq、磁盘队列，一键配置切换到场景适用的MQ。
21. 通知公告：采用WebSocket实时推送在线用户最新通知、公告、私信消息。
22. 地区编码：整合国内通用省市区编码，运用于项目于一身，支持动态省市区选项。
23. 常用工具：集成常用的工具包和命令行工具，可以快速开发自定义命令行，多种启动入口。


> HotGo开源以来得到了大家的很多支持，本项目初衷只为互相学习交流，没有任何盈利性目的！欢迎为HotGo贡献代码或提供建议！


## 演示图

<table>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/1.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/2.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/3.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/4.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/5.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/6.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/7.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/8.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/9.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/10.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/11.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/12.png"/></td>
    </tr>
</table>


## 感谢(排名不分先后)
> gf框架 [https://github.com/gogf/gf](https://github.com/gogf/gf)
>
> naive-ui [https://www.naiveui.com](https://www.naiveui.com)
>
> naive-ui-admin [https://github.com/jekip/naive-ui-admin](https://github.com/jekip/naive-ui-admin)
>
> websocket [https://github.com/gorilla/websocket](https://github.com/gorilla/websocket)
> 
> casbin [https://github.com/casbin/casbin](https://github.com/casbin/casbin)
>
> gopay [https://github.com/go-pay/gopay](https://github.com/go-pay/gopay)


## 交流QQ群
交流群①：190966648  <a target="_blank" href="https://qm.qq.com/cgi-bin/qm/qr?k=mJafkvme3VNyiQlCFIFNRtY8Xlr7pj9U&jump_from=webapi&authKey=jL10vIESr+vO8wpxwyd6DlChzkrbHpzN9uhAsIHgAinL/Vvd+nvuRyilf2UqUlCy"><img border="0" src="https://gmycos.facms.cn/hotgo/group.png" alt="HotGo框架交流1群" title="HotGo框架交流1群"></a>
> <img src="https://gmycos.facms.cn/hotgo/hotgo1qun.png" width="400px"/>


## 商用说明

> HotGo 是开源免费的，遵循 MIT 开源协议，意味着您无需支付任何费用，也无需授权，即可将它应用到您的产品中。

* 使用本项目必须保留所有版权信息。

* 本项目包含的第三方源码和二进制文件之版权信息另行标注。

* 版权所有Copyright © 2020-2026 by Ms (https://github.com/bufanyun/hotgo)

* All rights reserved。


## 免责声明：
* HotGo为开源学习项目，一切商业行为与HotGo无关。

* 用户不得利用HotGo从事非法行为，用户应当合法合规的使用，发现用户在使用产品时有任何的非法行为，HotGo有权配合有关机关进行调查或向政府部门举报，HotGo不承担用户因非法行为造成的任何法律责任，一切法律责任由用户自行承担，如因用户使用造成第三方损害的，用户应当依法予以赔偿。

* 所有与使用HotGo相关的资源直接风险均由用户承担。


#### 如果对您有帮助，您可以点右上角 💘Star💘支持



## [感谢JetBrains提供的免费GoLand](https://jb.gg/OpenSource)
[![avatar](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)


## License
[MIT © HotGo-2026](./LICENSE)
  


  

