# webSearch 自建网页搜索

本插件自行抓取后台配置的公开网站、维护网页索引并提供搜索结果。首期仅限明确配置的站点主机名，搜索数据全部保存在 HotGo 使用的 MySQL 中；不调用第三方搜索 API，也不抓取需要登录或绕过访问控制的页面。

## 存储方式

第一版不依赖 OpenSearch、Elasticsearch 或其他外部服务。网页元数据保存在 `hg_websearch_document`，网页正文保存在 `hg_websearch_document_content`，搜索由 MySQL 查询完成。适合指定网站和中小规模数据；后续数据量增大时可再增加专用搜索引擎适配。

## 插件表

插件表由 `EnsureSchema` 幂等创建，表名以清单 namespace `hg_websearch_` 开头。当前仅支持 MySQL：

- `hg_websearch_site`：抓取站点配置。
- `hg_websearch_crawl_job`：抓取任务及统计。
- `hg_websearch_frontier`：待抓取 URL 队列和租约状态。
- `hg_websearch_document`：已索引网页的元数据。
- `hg_websearch_document_content`：网页正文。
- `hg_websearch_document_image`：网页预览图地址，仅保存已配置站点范围内的 HTTPS 图片元数据。
- `hg_websearch_search_event`：公开搜索请求、脱敏词条和返回的文档 ID。
- `hg_websearch_click_event`：关联至搜索请求的自然结果和推荐点击。

DAO/entity/DO 使用 HotGo 的 addon-aware GoFrame CLI 生成入口；运行 `gf gen dao` 前，需配置连接到目标 MySQL 的 `gfcli.gen.dao`，将 `group` 设为目标数据库分组、`tables` 限定以上八张插件表、`removePrefix` 设为 `hg_websearch_`，并在插件生成入口指定 `addons/webSearch` 作为输出映射。不要手写 `dao/internal`、`model/entity` 或 `model/do` 生成物。当前仓库的 addon-aware 生成器只在 CRUD 生成流程中封装了输出映射；独立 CLI 运行流程尚未提供直连插件目录的参数，因此生成映射需要由现有插件生成流程完成。

## 抓取任务

后台接口：

- `/admin/webSearch/site/list`、`site/edit`、`site/delete`、`site/crawl` 管理站点及立即受理一次抓取。
- `/admin/webSearch/job/list`、`job/retry` 查看和重抓任务；`job/urls` 查询 URL 抓取结果列表；`job/failed-urls` 查询耗尽自动重试的 URL，`job/retry-url` 为单个 URL 建立新任务，`job/stats` 按站点汇总 frontier 状态。
- `/admin/webSearch/site/cleanup-preview` 只读预览按当前规则不再允许的索引 URL；`site/cleanup-apply` 确认后按站点清理，每次最多 500 条，并同时删除正文和图片。规则签名不匹配时必须重新预览。
- `POST /api/webSearch/search` 搜索已启用站点的索引。

先在系统“定时任务”中登记并启用 `webSearchWorker`，策略选单例，建议每分钟运行一次。站点页的“立即抓取”会创建任务并异步尝试处理该任务的一个批次，HTTP 返回只代表任务已受理，不等待完整抓取；如果 worker 正忙或锁竞争，持久任务由 cron 接续。worker 从 MySQL 持久队列领取最多 20 个 URL，每站点使用配置的并发/间隔限制；租约超时可回收，临时网络错误采用退避重试。抓取成功后正文直接写入 MySQL，搜索不需要额外服务。遵守 robots.txt、站点 host allowlist 和 `noindex`；拒绝非公网目标及越界重定向。页面正文只解析静态 HTML，不执行 JavaScript。

搜索 API 仅接受 query、page、pageSize、site hostname、period。最多 100 页、每页 20 条；站点 ID 由服务端从已启用站点查询，不信任客户端传入。索引或后端不可用时返回统一错误，不伪造结果。搜索结果按标题、摘要、正文匹配强度排序，并对适中的连续中文词生成有限的重叠词项；响应中的 `highlightTerms` 供前端安全高亮使用。

## v1.0.3 抓取规则与相关搜索

站点表新增 `include_patterns` 和 `exclude_patterns` 两个可空 TEXT 字段，存储 JSON 字符串数组。插件升级逐列检查和补齐；手工核对见 `upgrade-v1.0.3.sql`，不要重复执行已存在列的 ALTER。旧站点 NULL 与空数组均表示无该类规则，编辑时传 `[]` 清空。

后台每行一条路径规则，每类最多 50 条，每条最多 300 字节、3 个 `*`。按规范化的路径及查询字符串区分大小写做前缀匹配，`*` 表示任意字符，末尾 `$` 锚定结束，不是正则表达式。包含为空表示不限，否则需命中至少一条；排除优先。起始 URL 也需符合条件。例如起始地址是首页时，包含规则分别填 `/$` 和 `/docs/`，排除规则分别填 `/docs/private/` 和 `/*?*preview=`。规则同样限制发现的页面链接、页面跳转及 canonical，不替代主机、公网地址、robots 和页面指令检查。robots 策略请求及图片元数据仍使用原有主机限制。每批次重新载入配置，缩小范围不会自动清除旧索引。

任务页的重新抓取返回新 `jobId`，保留原任务，从当前站点起始地址重新发现页面，不是逐个重放失败 URL。停用或删除的站点不能重抓。`noindex` 会移除对应旧条目，是否跟踪页面链接由 `nofollow` 决定。新任务的规则排除与达到页面上限不算重试耗尽。

`POST /api/webSearch/search` 可返回 `relatedSearches`（最多 8 个标题短语）和 `recommendations`（最多 4 条当前页之外的额外命中，可能在下页出现），不修改主列表的页码、总数或每页条数。没有候选则省略。结果页与后台预览点击相关词从第一页搜索。搜索框只结合本地历史和本次浏览最近返回的相关词，首次访问没有历史时不会预填示例，也不逐字请求外部服务。

## v1.0.4 站点地图、页面详情和搜索质量

新建整站任务在起始页首次处理时读取 robots.txt 中的 Sitemap 声明，未声明时尝试同源 `/sitemap.xml`。地图本身、子地图、重定向和候选页面均受站点主机与路径规则约束。使用包含规则时需允许相应地图路径。支持 XML urlset、sitemapindex 和 gzip，每次发现最多 10 个地图文件、两层子地图、每文件解压后 4 MiB、总时长 30 秒。地图不可用时继续常规 HTML 抓取。候选按深度 1 入队，与普通链接去重，受页面上限约束。站点深度为零时不扩展地图。v1.0.4 新建的单链接重试使用队列深度 `-1` 标记，即使随后调高站点深度，也不发现地图或扩展页面链接。升级前已排队的单链接重试沿用原深度，建议等这些任务完成后再调整深度。lastmod 仅用于候选排序。未发现的旧文档不会自动删除。

增量更新在索引写入时比较正文哈希，未变则跳过已有正文的写入，缺失时修复。元数据、图片和链接仍会处理，fetched_at 表示抓取时间。仍需下载 HTML，现有定时任务只接续已创建的任务，不会自动创建周期性整站任务。

`GET /admin/webSearch/job/url-detail?id=...&page=1&pageSize=10` 接受队列记录 ID，展示本次记录、当前可匹配的索引和同站点同请求地址的其他任务记录。正文为提取文本。每个任务仅保留该 URL 的尝试次数和最后状态，重定向、canonical、清理或 noindex 可能导致当前索引为空。

### 升级与统计开关

1. 在备份并停止 worker 后通过插件管理升级。`upgrade-v1.0.4.sql` 与安装程序使用同一份建表语句，仅添加两张表。若已存在同名表，先核对字段、主键和时间索引。不要重复执行旧版 ALTER。回滚前停用统计并保留新表，旧版本不会自动清理其中的数据。
2. 同步菜单，为所需角色分配 `quality/list`、`site/preview`、`job/url-detail` 和相关列表、重试、清理权限。后台搜索测试走专用认证接口，排除在公开统计之外。同步更新 Next 前端，保证浏览器可同源 POST `/api/webSearch/click`。
3. 在 HotGo 服务进程设置独立的 `WEBSEARCH_ANALYTICS_KEY`，使用至少 32 字节的随机密钥，各实例保持一致，勿放入公开配置。未设置或长度不足时停采，搜索仍可用。更换密钥会分开计算新旧词条。检查网关限流和日志脱敏后再启用。插件清空公开接口在 HotGo 请求上下文中的 JSON 日志副本，但框架访问日志仍可能记录请求头、IP 和表单。另需检查 SQL 调试日志、Next 和代理对 `/search?q=...` 的记录，避免写入搜索词和点击关联信息。
4. 保持 `webSearchWorker` 单例运行，即使没有抓取任务也会清理超过 30 天的明细，每次每表最多删除 1000 条。监测过期积压，停用采集后仍需保留清理任务。事件表不记录用户、IP、浏览器标识、来源页或目标 URL。规范化搜索词文本与 HMAC 一同保存，疑似联系方式、链接和敏感标识的词条会被过滤，仅计请求。过滤无法保证去除文本中所有个人信息，应限定后台及数据库访问权限。

`GET /admin/webSearch/quality/list?days=7` 支持最近 1、7、30 天。统计公开搜索成功响应的第一页，含零结果。热门和无结果榜单各显示至少 3 次的前 20 个词。自然点击率按有自然结果的首页请求计算，同一请求点多个结果只计一次。每次搜索、来源、文档只计一次点击，校验当次返回的 ID、来源和位置，有效期 30 分钟。推荐单独统计。数据衡量请求和成功上报的点击，不能据此推断访客人数。不会自动调整排序。

## 部署与验收

生产数据库验证必须由获准的运维人员在备份后执行；开发检查和构建不代表生产 Schema 已升级。插件升级前先在 staging 演练并确认可恢复备份，停止旧服务实例和抓取 worker，检查 `addon.json` 的目标版本严格高于当前安装版本，再通过 HotGo 插件管理的安装/升级生命周期执行 Schema 操作。正常重启不会代替插件升级。

升级完成后，使用只读数据库工具核对八张 `hg_websearch_*` 表、`hg_websearch_document_content.ft_content` 全文索引、队列和文档唯一索引，以及图片表的 `document_id` 主键和 `image_url VARCHAR(2048) NOT NULL`。同时确认安装版本、旧表迁移结果和关键表行数。`CREATE TABLE IF NOT EXISTS` 不会修复已有表的列或索引；若版本已登记但表结构缺失，应停止 worker 并按审查过的版本迁移或修复流程处理，不要直接删表或手工改版本记录。

确认 `webSearchWorker` 以单例方式启用后，选择一个明确获准、页面量较小且包含已知静态图片元数据的站点，创建一次新的抓取任务。任务接口返回仅表示已受理；在任务列表确认完成、索引数及失败数合理后，再通过 `POST /api/webSearch/search` 用已知唯一短语检查标题优先排序、中文与中英混合匹配、站点/时间过滤、分页和可选 `imageUrl`。确认图片主机属于站点 allowlist、无有效图片的结果仍可搜索，并在 Next 结果页验证缩略图和图片不可加载时的文本回退。重复抓取已索引页面用于图片补录；不要把重试旧任务当作完整回填。

发生差异时保持 worker 停止，先检查是否已部分执行 DDL 和插件升级状态，再采用 staging 演练过的恢复步骤。应用二进制回滚不会自动撤销 MySQL 已提交的 DDL 或表重命名。

## 生命周期限制

`v1.0.1` 将四张业务表统一改名为 `hg_websearch_*`，`v1.0.2` 增加独立预览图表。插件升级会在新表不存在时自动将 `hg_addon_websearch_*` 旧表重命名，数据会保留；若新旧同名表同时存在，升级会停止并要求人工核对，不会覆盖数据。预览图使用独立表，现有文档表结构无需变更。首次升级前请备份数据库，并在目标 MySQL 验证表结构。`v1.0.2` 已安装但图片表缺失属于 Schema 漂移，不能通过重复升级相同版本修复。网页须提供 `og:image`、`twitter:image` 或 `image_src` 元数据，且图片地址必须是配置站点范围内的 HTTPS URL；已有页面需重新抓取后才会补齐图片。
