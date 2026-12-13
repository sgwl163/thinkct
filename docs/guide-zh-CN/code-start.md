## 使用前提


在HotGo中可以通过后台开发工具快速的一键生成CRUD，自动生成Api、控制器、业务逻辑、Web页面、表单组件、菜单权限等。


- hotgo 版本号 >= 2.13.1
- 使用前必须配置 [生成配置](code-config.md)
- 使用前必须了解 [数据库](sys-db.md)

生成配置支持统一参数校验、预览文件创建/覆盖/跳过状态，以及基础 CRUD、菜单权限和树形 CRUD 常用预设。预设只调整生成按钮和自动生成选项，表、字段、菜单及关联表配置会保留。提交前请核对预览；代码文件覆盖和菜单 SQL 跳过状态分别显示，菜单冲突仍以生成时的服务端检查为准。


相关目录

- [生成配置](code-config.md)
- [生成CURD](code-curd.md)
- [生成关联表CURD](code-curd-join.md)
- [生成树型CURD](code-tree.md)
- [生成业务模板](code-business.md)
- [生成模板开发](code-template-dev.md)
- [生成常见问题](code-help.md)