package admin

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"hotgo/internal/dao"
	"hotgo/internal/library/casbin"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"

	casbinlib "github.com/casbin/casbin/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

// 使用独立的 HotGo PostgreSQL 测试库，测试数据随外层事务回滚。
func TestMenuTitleScope(t *testing.T) {
	link := os.Getenv("HOTGO_MENU_TEST_PG_LINK")
	if link == "" {
		t.Skip("需要独立的 PostgreSQL 菜单测试库")
	}
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(`{"database":{"default":{"link":%q}}}`, link))
	if err != nil {
		t.Fatal(err)
	}
	old := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	defer g.Cfg().SetAdapter(old)
	defer gdb.SetDefaultConfigGroup(gdb.GetConfig("default"))
	if err = gdb.SetDefaultConfigGroup(gdb.ConfigGroup{{Type: "pgsql", Link: link}}); err != nil {
		t.Fatal(err)
	}
	previous := casbin.Enforcer
	defer func() { casbin.Enforcer = previous }()
	casbin.Enforcer, err = casbinlib.NewEnforcer("../../../manifest/config/casbin.conf")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := g.DB().Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := gdb.WithTX(t.Context(), tx)
	menus := NewAdminMenu()
	save := func(id, pid int64, name, title, wantErr string) {
		t.Helper()
		in := &adminin.MenuEditInp{AdminMenu: entity.AdminMenu{Id: id, Pid: pid, Name: name, Title: title, Path: name, Component: "LAYOUT", Type: 1}}
		err := menus.Edit(ctx, in)
		if (wantErr == "" && err != nil) || (wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr))) {
			t.Fatalf("保存 %s 到 %d，预期错误 %q，实际 %v", name, pid, wantErr, err)
		}
	}
	idOf := func(name string) int64 {
		t.Helper()
		cols := dao.AdminMenu.Columns()
		id, err := dao.AdminMenu.Ctx(ctx).Where(cols.Name, name).Value(cols.Id)
		if err != nil || id.Int64() == 0 {
			t.Fatalf("读取 %s 失败: %v", name, err)
		}
		return id.Int64()
	}
	save(0, 0, "scopeA", "测试目录甲", "")
	save(0, 0, "scopeB", "测试目录乙", "")
	a, b := idOf("scopeA"), idOf("scopeB")
	save(0, 0, "scopeC", "测试目录甲", "同一上级菜单")
	save(0, a, "configA", "插件配置", "")
	save(0, b, "configB", "插件配置", "")
	save(0, b, "configC", "插件配置", "同一上级菜单")
	save(0, b, "configA", "其他名称", "菜单编码已存在")
	id := idOf("configB")
	save(id, b, "configB", "插件配置", "")
	save(id, a, "configB", "插件配置", "同一上级菜单")
	save(id, a, "configB", "其他配置", "")
	save(id, b, "configB", "插件配置", "")
}
