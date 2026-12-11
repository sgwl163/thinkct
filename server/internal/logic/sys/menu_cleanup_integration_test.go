package sys

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"hotgo/internal/consts"
	"hotgo/internal/library/casbin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	dbutil "hotgo/utility/db"
)

// Run separately against a disposable, freshly installed HotGo database. The
// service refreshes all Casbin policies, so use a dedicated schema.
func TestGeneratorCleanupServiceMySQL(t *testing.T) {
	link := os.Getenv("HOTGO_GEN_SERVICE_TEST_MYSQL_LINK")
	if link == "" {
		t.Skip("需要独立安装的 HotGo MySQL 测试库")
	}
	ctx := context.Background()
	conf, err := os.ReadFile("../../../manifest/config/casbin.conf")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err = os.MkdirAll("manifest/config", 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("manifest/config/casbin.conf", conf, 0600); err != nil {
		t.Fatal(err)
	}
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(`{"database":{"default":{"link":%q,"prefix":"hg_"}},"hggen":{"application":{"crud":{"templates":[{"group":"active","apiPath":"api"}]},"queue":{"templates":[]},"addon":{"templates":[]}}}}`, link))
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	defer g.Cfg().SetAdapter(previous)
	oldGroup := gdb.GetConfig("default")
	defer gdb.SetDefaultConfigGroup(oldGroup)
	if err = gdb.SetDefaultConfigGroup(gdb.ConfigGroup{{Type: "mysql", Link: link, Prefix: "hg_"}}); err != nil {
		t.Fatal(err)
	}
	db := g.DB()
	schema, err := db.GetValue(ctx, "SELECT DATABASE()")
	if err != nil || !strings.HasPrefix(schema.String(), "gen_service_test_") {
		t.Fatal("测试库名称必须以 gen_service_test_ 开头")
	}
	oldEnforcer := casbin.Enforcer
	defer func() { casbin.Enforcer = oldEnforcer }()
	casbin.InitEnforcer(ctx)
	marker := fmt.Sprintf("Integration%d", time.Now().UnixNano())
	svc := service.SysGenCodes()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, e := db.Exec(ctx, query, args...); e != nil {
			t.Fatal(e)
		}
	}
	scalar := func(query string, args ...any) int64 {
		t.Helper()
		v, e := db.GetValue(ctx, query, args...)
		if e != nil {
			t.Fatal(e)
		}
		return v.Int64()
	}
	// The generated configuration points at a real business table containing user data.
	exec("CREATE TABLE " + marker + " (id INT PRIMARY KEY, payload VARCHAR(32) NOT NULL)")
	defer exec("DROP TABLE " + marker)
	exec("INSERT INTO " + marker + " (id,payload) VALUES (1,'keep')")
	addConfig := func(template, status int) int64 {
		t.Helper()
		res, e := db.Exec(ctx, "INSERT INTO hg_sys_gen_codes (gen_type,gen_template,var_name,table_name,status) VALUES (?,?,?,?,?)", consts.GenCodesTypeCurd, template, marker, marker, status)
		if e != nil {
			t.Fatal(e)
		}
		id, e := res.LastInsertId()
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	defer exec("DELETE FROM hg_sys_gen_codes WHERE var_name=?", marker)
	safe := addConfig(0, consts.GenCodesStatusWait)
	legacy := addConfig(299, consts.GenCodesStatusWait)
	owned := addConfig(0, consts.GenCodesStatusOk)
	list := func() map[int64]*sysin.GenCodesListModel {
		t.Helper()
		in := &sysin.GenCodesListInp{VarName: marker}
		in.Page = 1
		in.PerPage = 10
		rows, total, e := svc.List(ctx, in)
		if e != nil || total != 3 || len(rows) != 3 {
			t.Fatalf("List returned %v of %v: %v", len(rows), total, e)
		}
		out := map[int64]*sysin.GenCodesListModel{}
		for _, row := range rows {
			out[row.Id] = row
		}
		return out
	}
	rows := list()
	if !rows[safe].CanDeleteConfig || rows[legacy].CanDeleteConfig || rows[legacy].CanCleanBuild || !strings.Contains(rows[legacy].CleanupMessage, "模板") {
		t.Fatalf("legacy preflight: %+v, safe %+v", rows[legacy].GenCodesBuildInfo, rows[safe].GenCodesBuildInfo)
	}
	if e := svc.Delete(ctx, &sysin.GenCodesDeleteInp{Id: []int64{safe, legacy}}); e == nil {
		t.Fatal("mixed batch was accepted")
	}
	if scalar("SELECT COUNT(*) FROM hg_sys_gen_codes WHERE var_name=?", marker) != 3 {
		t.Fatal("mixed batch partially deleted configurations")
	}
	deleteBuild := func(id int64) error {
		_, err := svc.DeleteBuild(ctx, &sysin.GenCodesDeleteBuildInp{Id: id})
		return err
	}
	if deleteBuild(legacy) == nil {
		t.Fatal("missing legacy template allowed cleanup")
	}
	m, e := loadBuildArtifacts(owned)
	if e != nil {
		t.Fatal(e)
	}
	manual := filepath.Join("api", "manual.go")
	generated := filepath.Join("api", "generated.go")
	if e = os.MkdirAll("api", 0755); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(manual, []byte("manual contents"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = m.publish("manual.go", &sysin.GenFile{Path: manual, Meth: consts.GenCodesBuildMethSkip}, ""); e != nil {
		t.Fatal(e)
	}
	if _, e = m.publish("api.go", &sysin.GenFile{Path: generated, Meth: consts.GenCodesBuildMethCreate, Content: "generated contents"}, ""); e != nil {
		t.Fatal(e)
	}
	defer exec("DELETE FROM hg_admin_menu WHERE name IN (?,?)", marker, marker+"Child")
	if e = dbutil.ImportBuildMenus(ctx, db, owned, "INSERT INTO hg_admin_menu (pid,name,title) VALUES (0,'"+marker+"','generated')"); e != nil {
		t.Fatal(e)
	}
	exec("INSERT INTO hg_admin_menu (pid,name,title) SELECT id,?,'manual child' FROM hg_admin_menu WHERE name=?", marker+"Child", marker)
	if e = os.WriteFile(generated, []byte("manual edit"), 0600); e != nil {
		t.Fatal(e)
	}
	rows = list()
	var snapshot *sysin.GenCodesDeleteBuildModel
	confirmedCleanup := func() error {
		var err error
		snapshot, err = svc.DeleteBuild(ctx, &sysin.GenCodesDeleteBuildInp{Id: owned, ConfirmedModifiedFiles: rows[owned].ModifiedFiles})
		return err
	}
	if rows[owned].CanCleanBuild || rows[owned].CanConfirmCleanBuild || confirmedCleanup() == nil {
		t.Fatal("external menu allowed cleanup")
	}
	if data, e := os.ReadFile(generated); e != nil || string(data) != "manual edit" {
		t.Fatalf("blocked cleanup changed generated file: %v", e)
	}
	exec("UPDATE hg_admin_menu SET pid=0 WHERE name=?", marker+"Child")
	if rows = list(); rows[owned].CanCleanBuild || !rows[owned].CanConfirmCleanBuild || len(rows[owned].ModifiedFiles) != 1 || deleteBuild(owned) == nil {
		t.Fatal("modified artifact eligibility mismatch")
	}
	if scalar("SELECT COUNT(*) FROM hg_admin_menu WHERE gen_codes_id=?", owned) != 1 {
		t.Fatal("blocked cleanup changed owned menu")
	}
	if e = confirmedCleanup(); e != nil {
		t.Fatal(e)
	}
	if data, e := os.ReadFile(manual); e != nil || string(data) != "manual contents" {
		t.Fatal("manual file changed")
	}
	if _, e = os.Stat(generated); !os.IsNotExist(e) {
		t.Fatal("owned file was not removed")
	}
	if scalar("SELECT COUNT(*) FROM hg_admin_menu WHERE name=?", marker+"Child") != 1 || scalar("SELECT COUNT(*) FROM hg_admin_menu WHERE gen_codes_id=?", owned) != 0 {
		t.Fatal("unexpected menu cleanup result")
	}
	if !list()[owned].CanDeleteConfig {
		t.Fatal("cleanup did not release configuration")
	}
	if snapshot == nil || snapshot.ConfigFingerprint == "" {
		t.Fatal("missing cleanup fingerprint")
	}
	exec("UPDATE hg_sys_gen_codes SET table_comment=? WHERE id=?", "edited after cleanup", owned)
	if err := svc.Delete(ctx, &sysin.GenCodesDeleteInp{Id: owned, ConfigFingerprint: &snapshot.ConfigFingerprint}); err == nil {
		t.Fatal("deleted config edited after cleanup")
	}
	if e = svc.Delete(ctx, &sysin.GenCodesDeleteInp{Id: []int64{safe, owned}}); e != nil {
		t.Fatal(e)
	}
	if scalar("SELECT COUNT(*) FROM "+marker+" WHERE id=1 AND payload='keep'") != 1 {
		t.Fatal("cleanup changed business table data")
	}
	if scalar("SELECT COUNT(*) FROM hg_sys_gen_codes WHERE var_name=?", marker) != 1 {
		t.Fatal("final configuration delete mismatch")
	}
}
