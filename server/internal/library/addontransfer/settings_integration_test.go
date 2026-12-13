package addontransfer_test

import (
	"context"
	"database/sql"
	"github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"hotgo/internal/logic/sys"
	"hotgo/internal/model/input/sysin"
	"testing"
)

func testSettings(t *testing.T, db *sql.DB, source string) {
	cfg, e := mysql.ParseDSN(source)
	must(t, e)
	adapter, e := gcfg.NewAdapterContent(`{"database":{"default":{"link":"mysql:root:@tcp(` + cfg.Addr + `)/addon_source"}}}`)
	must(t, e)
	old := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	defer g.Cfg().SetAdapter(old)
	must(t, gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "mysql", Link: "mysql:root:@tcp(" + cfg.Addr + ")/addon_source"}}))
	_, e = db.Exec("CREATE TABLE hg_sys_addons_config(id BIGINT PRIMARY KEY AUTO_INCREMENT,addon_name VARCHAR(128),`group` VARCHAR(128),name VARCHAR(100),`type` VARCHAR(32),`key` VARCHAR(100),`value` VARCHAR(500),default_value VARCHAR(500),tip VARCHAR(500),created_at DATETIME,updated_at DATETIME,UNIQUE(addon_name,`key`)) ENGINE=InnoDB")
	must(t, e)
	ctx := context.Background()
	s := sys.NewSysAddonsConfig()
	v, e := s.GetSettings(ctx, "forum")
	must(t, e)
	if v["allowTopics"] != true {
		t.Fatal(v)
	}
	in := &sysin.AddonsSaveSettingsInp{AddonsSettingsInp: sysin.AddonsSettingsInp{Name: "forum"}, Values: v}
	for _, b := range []bool{false, true} {
		v["allowTopics"] = b
		must(t, s.SaveSettings(ctx, in))
		got, e := s.GetSettings(ctx, "forum")
		must(t, e)
		if got["allowTopics"] != b || got["allowComments"] != true {
			t.Fatal(got)
		}
	}
	v["unknown"] = true
	if s.SaveSettings(ctx, in) == nil {
		t.Fatal("unknown setting accepted")
	}
}
