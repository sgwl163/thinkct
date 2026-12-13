package addons

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"hotgo/utility/addonsettings"
	"regexp"
	"strings"
)

// Manifest 仅声明资源范围，不等同于本站已确认的归属。
type Manifest struct {
	Settings addonsettings.Fields `json:"settings,omitempty"`
	Skeleton
	Format    int      `json:"format"`
	Namespace string   `json:"namespace"`
	Tables    []string `json:"tables"`
	Shared    []string `json:"shared"`
	Blocked   string   `json:"blocked,omitempty"`
}

var identifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{1,23}$`)
var tableName = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

func (m Manifest) Validate(name string) error {
	if m.Format != 1 || name != m.Name || !identifier.MatchString(name) || m.Version == "" || !tableName.MatchString(m.Namespace) || !strings.HasSuffix(m.Namespace, "_") {
		return gerror.New("插件清单格式、标识、版本或表前缀无效")
	}
	seen := map[string]bool{}
	for _, t := range m.Tables {
		if !strings.HasPrefix(t, m.Namespace) || t == m.Namespace {
			return gerror.New("插件表超出登记前缀")
		}
	}
	for _, group := range [][]string{m.Tables, m.Shared} {
		for _, t := range group {
			if !tableName.MatchString(t) || seen[t] {
				return gerror.New("插件资源重复或表名无效")
			}
			seen[t] = true
		}
	}
	return m.Settings.Validate()
}

type Route func(context.Context, *ghttp.RouterGroup)
type Routes struct {
	Init       func(context.Context, *Skeleton)
	Middleware ghttp.HandlerFunc
	Bind       []Route
	Legacy     func(context.Context, *ghttp.Server)
}
type Base struct {
	ctx    context.Context
	meta   Manifest
	routes Routes
}

func NewBase(name string, data []byte, r Routes) *Base {
	b := &Base{ctx: gctx.New(), routes: r}
	if err := json.Unmarshal(data, &b.meta); err != nil {
		panic(err)
	}
	if err := b.meta.Validate(name); err != nil {
		panic(err)
	}
	return b
}
func (b *Base) Start(o *Option) error {
	if b.routes.Init != nil {
		b.routes.Init(b.ctx, b.GetSkeleton())
	}
	o.Server.Group("/", func(g *ghttp.RouterGroup) {
		g.Middleware(b.routes.Middleware)
		for _, bind := range b.routes.Bind {
			bind(b.ctx, g)
		}
	})
	if b.routes.Legacy != nil {
		b.routes.Legacy(b.ctx, o.Server)
	}
	return nil
}
func (b *Base) Ctx() context.Context            { return b.ctx }
func (b *Base) GetSkeleton() *Skeleton          { return &b.meta.Skeleton }
func (b *Base) Stop() error                     { return nil }
func (b *Base) Install(context.Context) error   { return nil }
func (b *Base) Upgrade(context.Context) error   { return nil }
func (b *Base) UnInstall(context.Context) error { return nil }
func (b *Base) Manifest() Manifest {
	m := b.meta
	m.Tables = append([]string{}, m.Tables...)
	m.Shared = append([]string{}, m.Shared...)
	m.Settings = append(addonsettings.Fields(nil), m.Settings...)
	for i, field := range m.Settings {
		m.Settings[i].Options = append([]addonsettings.Option(nil), field.Options...)
	}
	return m
}

// Independent 判断插件能否独立打包和清理菜单。
func (m Manifest) Independent(name string) bool {
	return m.Blocked == "" && len(m.Shared) == 0 && m.Validate(name) == nil
}

func Inventory(name string) (Manifest, bool) {
	module, _ := LookupModule(name)
	p, ok := module.(interface{ Manifest() Manifest })
	if !ok {
		return Manifest{}, false
	}
	return p.Manifest(), true
}
