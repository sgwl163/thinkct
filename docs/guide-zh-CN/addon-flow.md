## 模块开发流程

目录

- 创建新插件
- 开发
- 调用主模块服务接口
- 访问路径
- 数据迁移



### 创建新插件

1、HotGo 后台进入 开发工具->插件管理->找到创建新插件，根据引导进行创建即可。

```shell
创建成功后默认情况下会在以下目录中生成插件文件，假设新生成的插件名为：hgexample

1. /server/addons/hgexample/                   # 插件模块目录
2. /server/addons/modules/hgexample.go         # 隐式注册插件文件
3. /server/resource/addons/hgexample           # 静态资源和页面模板目录，属于扩展功能选项，勾选对应选项后才会生成
4. /server/addons/.sources/hgexample.json       # 生成记录
# 插件管理共用配置表单。业务页面和 API 按需生成。

# 创建插件时只生成文件，不立即写菜单。通过插件管理安装后，会自动创建插件一级菜单，并为已存在的配置页及标准模块入口补齐菜单，详见下方规则。
```


2、创建插件完毕重新构建并启动服务端后，插件管理中会出现你新创建的插件信息。操作栏有几个按钮，在此进行说明
- 安装：插件管理先调用插件可选的 `EnsureSchema(ctx)` 预检钩子（未实现时跳过），再执行 `server/addons/<name>/main.go` 中开发者定义的 `Install`，最后初始化菜单。预检适合执行事务外且无法回滚的 schema 检查/准备；如预检失败，不会开始安装或菜单同步。`Install` 钩子和默认菜单写入共用安装事务，菜单冲突或写入失败会回滚安装记录及事务内数据。钩子中的外部调用、文件操作仍需开发者自行保证可恢复。
  - 创建以插件标签命名的一级目录，固定编码为 `addons_<name>`；可明确识别为该插件独占的现有人工一级目录时优先复用。旧生成器为单个业务模块创建的目录不作为插件总目录，原业务菜单位置保持不变。
  - 前端目录从 `hggen.addon.webViewsPath` 读取：存在 `config/system.vue` 时创建配置页菜单、配置读取权限和保存按钮权限。
  - 存在直接子目录 `<module>/index.vue` 时创建页面菜单；对应代码生成记录可提供菜单名称和列表权限。`edit.vue`、`view.vue`、`BasicSetting.vue`、`components` 等子组件不自动登记。任意命名的页面、嵌套页面及其他操作权限，仍通过菜单管理或代码生成器配置，避免误把组件开放为菜单。
  - 已有页面菜单按组件路径复用，保留人工设置的上级、路由、排序和启停状态；名称、编码或同级路由冲突会明确报错，不覆盖。
  - 菜单只自动创建，不向普通角色自动授权。非超级管理员需在角色权限中分配页面和按钮权限。
  - 自动识别页面需要服务端部署对应前端源码；仅部署后端二进制、未携带前端源码时，只确保一级目录，不猜测不存在的页面。
  - 原有菜单 SQL 不会在安装时再次执行，已有业务表和代码生成配置不会被修改。
```go
// Install 安装模块
func (m *module) Install(ctx context.Context) (err error) {
	// ...
	return
}
```

- 更新：通过相同的 `EnsureSchema(ctx)` 预检后执行 `Upgrade`，再补齐缺失菜单；可用于已有插件补上配置页菜单，无需先卸载。已有菜单不重复创建、不覆盖。
```go
// Upgrade 更新模块
func (m *module) Upgrade(ctx context.Context) (err error) {
	// ...
	return
}
```

- 仅停用：保留现有业务数据、菜单和源码，不生成快照。旧插件可选 `UnInstall` 钩子应只执行非破坏性停用逻辑。
- 卸载前先停用并重启所有服务实例。卸载清理插件菜单和角色授权，保留业务表、数据、源码和配置。重装后按需重新授权。
- 删除只允许在卸载完成后操作。后台核对创建时的文件清单、静态注册及引用，删除匹配的源码和插件专属配置，保留已删除状态阻止旧程序重新安装。请正常重新构建发布。源码缺失、已修改、目录非标准或存在共享引用时需人工核对。
- 卸载或删除中断时，先排查提示，再从原按钮重新预览并继续。不要手动重置安装状态。

### 通用配置

在 `addon.json` 中添加以下字段，重新构建发布。安装并启用后可在插件管理点“配置”。论坛已接入发帖及评论开关，默认均允许。

```json
"settings": [
  {"key":"allowTopics","label":"允许发帖","type":"switch","default":true}
]
```

支持 `text`、`textarea`、`number`（整数）、`switch` 和 `select`（字符串选项），可选 `help`、`required`。下拉框通过 `options` 声明 `label` 和 `value`。运行时调用 `service.SysAddonsConfig().GetSettings(ctx, "forum")`，先处理错误，再读取对应键。配置保存至本站插件配置表，未保存的字段使用声明默认值。配置不随 ZIP 导出。通用表单仅用于普通配置，不要填写密码和密钥。

已有站点需单独配置读取 `GET /addons/settings`、保存 `POST /addons/saveSettings` 的菜单权限。

### 增量升级

先停止使用旧版本的服务实例和任务，发布包含新插件的后端。安装版和编译版不一致时跳过插件启动。进入“更多 → 升级”，成功后保留原启停状态，正常重启使已启用插件的路由生效。同版本可同步菜单，不重复执行版本步骤。升级不接受 ZIP 中的 SQL。

当前支持 MySQL 和默认 hg_ 表名。版本用递增的语义版本号。仅有代码变化时只需调整版本。结构变化时同步更新全新安装结构，在模块上按版本顺序实现可选方法，例如下例中的两个函数由插件提供。

```go
func (m *module) Upgrades() []addons.UpgradeStep {
    return []addons.UpgradeStep{
        {Version: "v1.1.0", Apply: addDisplayColumn},
        {Version: "v1.2.0", Apply: addDisplayIndex},
    }
}
```

步骤签名为 `func(context.Context, *sql.Conn) error`。每步先核对字段或索引，已经完成时直接返回成功。MySQL DDL 会隐式提交，步骤中断后可能再次执行。系统使用 `hg_sys_addons_upgrade` 记录进度，完成的步骤不重放。在 `schema.go` 中实现 `EnsureSchema(ctx context.Context) error`，只创建缺失的完整表。首次安装直接使用最新结构。升级先补表，再执行 `upgrade.go` 中的增量步骤，最后调用可选的 `ValidateSchema(ctx context.Context) error` 检查字段和索引。校验通过后，在事务内执行 `Upgrade`、同步菜单并更新安装版本。已卸载的独立插件跨版本重装也执行增量步骤，最后调用 `Install` 恢复菜单并启用。重装中断后通过“重试升级”继续，需要安装和升级权限。状态 9 表示升级未完成，修复错误后使用相同版本序列重试。不要手动修改状态或清空进度。

### 资源归属与权限

MySQL 8 使用 hg_ 表前缀时，安装会在 hg_sys_addons_resources 记录插件菜单归属。旧安装缺少菜单归属时需要人工核对。生成器创建的文件清单在 server/addons/.sources 下，应随源码保留。

现有站点在菜单管理中将 `/addons/uninstall` 标为停用，按需授权 `/addons/purge`、`/addons/delete`、`/addons/uploadZip`、`/addons/packSource` 四个 POST 操作。参见 [插件 ZIP 上传与安装](addon-maintenance.md)。

### 插件与代码生成菜单联动

- 创建插件并重新编译后，在代码生成器选择通用 `addon` 模板和插件名称。插件专属 DAO、DO、Entity 随插件源码生成，业务路由由生成器注册。
- 勾选“生成菜单权限”后，每个业务生成一份 `menu_<业务名>_gen.go` 菜单声明。无需预先创建父菜单。同名手写页面优先，取消勾选则不生成该声明。主模块仍使用原有菜单流程。
- 重新构建发布后，首次安装时同步菜单。已安装的插件请更新版本后升级。生成插件声明时不导入菜单 SQL。
- 安装、更新、卸载与代码生成/删除生成代码共用项目操作锁，防止同机并发修改插件菜单。
- 安装后仍需重启后端使插件路由生效，再刷新页面加载后端菜单；前端生产构建需包含对应页面。正常停用后也要重启。

### 开发

完全可以根据HotGo正常的开发流程去开发对应的API、控制器、业务逻辑、插件内的应用

### 调用主模块服务接口

这里推荐的方式是在插件input层新建一个结构，继承主模块中的input结构。这样做的目的是为了服务与服务之间的输入/输出关系解耦，便于参数扩展和避免插件模块下使用`gf gen service`时出现`import cycle not allowed`。

一个简单的例子：
> 假设hgexample插件模块要通过主模块的服务接口更新插件配置

插件模块input：\server\addons\hgexample\model\input\sysin\config.go
```go
package sysin

import (
	"hotgo/internal/model/input/sysin"
)

// UpdateConfigInp 更新指定配置
type UpdateConfigInp struct {
	sysin.UpdateAddonsConfigInp
}

```

插件模块业务逻辑：\server\addons\hgexample\logic\sys\config.go
```go
package sys

import (
	"context"
	"hotgo/addons/hgexample/global"
	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/addons/hgexample/service"
	isc "hotgo/internal/service"
)

type sSysConfig struct{}

func NewSysConfig() *sSysConfig {
	return &sSysConfig{}
}

func init() {
	service.RegisterSysConfig(NewSysConfig())
}

// UpdateConfigByGroup 更新指定分组的配置
func (s *sSysConfig) UpdateConfigByGroup(ctx context.Context, in sysin.UpdateConfigInp) error {
	in.UpdateAddonsConfigInp.AddonName = global.GetSkeleton().Name
	return isc.SysAddonsConfig().UpdateConfigByGroup(ctx, in.UpdateAddonsConfigInp)
}

```

主模块input：\server\internal\model\input\sysin\addons_config.go
```go
package sysin

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UpdateAddonsConfigInp 更新指定插件的配置
type UpdateAddonsConfigInp struct {
	AddonName string `json:"addonName"`
	Group     string `json:"group"`
	List      g.Map  `json:"list"`
}

```

主模块业务逻辑：\server\internal\logic\sys\addons_config.go
```go
package sys

import (
	"context"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

type sSysAddonsConfig struct{}

func NewSysAddonsConfig() *sSysAddonsConfig {
	return &sSysAddonsConfig{}
}

func init() {
	service.RegisterSysAddonsConfig(NewSysAddonsConfig())
}

// UpdateConfigByGroup 更新指定分组的配置
func (s *sSysAddonsConfig) UpdateConfigByGroup(ctx context.Context, in sysin.UpdateAddonsConfigInp) error {
	// ...
	return nil
}

```




### 访问路径

#### 后台插件访问路径

```
// IP+端口或域名/admin/插件名称/API路径
如：127.0.0.1:8000/admin/hgexample/index/test
```

- 对应控制器路径：`server/addons/hgexample/controller/admin/sys/index.go`

#### 前端API插件访问路径

```
// IP+端口或域名/api/插件名称/API路径
如：127.0.0.1:8000/api/hgexample/index/test
```

- 对应控制器路径：`server/addons/hgexample/controller/api/index.go`

#### 前台页面插件访问路径

```
// IP+端口或域名/home/插件名称/API路径
如：127.0.0.1:8000/home/hgexample/index/test
```

- 对应控制器路径：`server/addons/hgexample/controller/home/index.go`
- 对应模板路径：`server/addons/hgexample/resource/public/template`

#### 静态资源插件访问路径

```
// IP+端口或域名/home/插件名称/API路径
如：127.0.0.1:8000/addons/hgexample/default
```

- 对应资源路径：`server/addons/hgexample/resource/public`


#### Websocket插件访问路径

```
// IP+端口或域名/socket/插件名称/API路径
如：127.0.0.1:8000/socket/hgexample/index/test
```

- 对应控制器路径：`server/addons/hgexample/controller/socket/index.go`


### 数据迁移

- 可以将数据迁移逻辑写进server/xxx插件/main.go 文件中的Install方法中，并遵循系统规范进行数据安装
