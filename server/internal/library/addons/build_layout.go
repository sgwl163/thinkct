// Package addons
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package addons

const (
	importModules = `// Package modules
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package modules

import _ "hotgo/addons/@{.name}"
`

	resourceTemplateHomeFile = `<!doctype html>
<html><head><meta charset="utf-8"><title>@{.Title}</title></head><body></body></html>`
)
