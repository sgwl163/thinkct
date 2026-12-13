package addontransfer_test

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"

	_ "hotgo/addons/forum"
	"hotgo/internal/library/addontransfer"

	"net"
	"os"
	"os/exec"
	"path/filepath"

	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"hotgo/internal/library/addons"
	"hotgo/internal/model"
)

// No DSN is accepted here. Start a new server and do not connect until its own
// private log confirms it bound the selected loopback port.
func temporaryMySQL(t *testing.T) string {
	t.Helper()
	exe := os.Getenv("ADDON_TEST_MYSQLD")
	if exe == "" {
		t.Skip("set ADDON_TEST_MYSQLD to a MySQL 8 mysqld executable")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "server.log")
	args := []string{"--no-defaults", "--basedir=" + filepath.Dir(filepath.Dir(exe)), "--datadir=" + filepath.Join(dir, "data"), "--secure-file-priv=NULL", "--skip-log-bin"}
	if out, err := exec.Command(exe, append(args, "--initialize-insecure", "--console")...).CombinedOutput(); err != nil {
		t.Fatalf("initialize: %v: %s", err, out)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	must(t, err)
	addr := listener.Addr().String()
	port := fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	must(t, listener.Close())
	cmd := exec.Command(exe, append(args, "--port="+port, "--mysqlx=OFF", "--bind-address=127.0.0.1", "--socket="+filepath.Join(dir, "mysql.sock"), "--log-error="+log)...)
	must(t, cmd.Start())
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	t.Cleanup(func() {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	})
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		b, _ := os.ReadFile(log)
		if bytes.Contains(b, []byte("ready for connections")) && bytes.Contains(b, []byte("port: "+port)) {
			break
		}
		select {
		case <-done:
			t.Fatalf("temporary mysqld exited: %s", b)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("temporary mysqld startup timeout: %s", b)
		}
	}
	dsn := func(schema string) string {
		return "root@tcp(" + addr + ")/" + schema + "?timeout=3s&readTimeout=5s&writeTimeout=5s"
	}
	admin, err := sql.Open("mysql", dsn(""))
	must(t, err)
	t.Cleanup(func() { _, _ = admin.Exec("SHUTDOWN"); _ = admin.Close() })
	_, err = admin.Exec("CREATE DATABASE addon_source")
	must(t, err)
	return dsn("addon_source")
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestAddonLifecycle(t *testing.T) {
	source := temporaryMySQL(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, err := sql.Open("mysql", source)
	must(t, err)
	defer db.Close()
	exec := func(q string, args ...any) { t.Helper(); _, err := db.ExecContext(ctx, q, args...); must(t, err) }
	var e error
	must(t, err)
	const menuDDL = `CREATE TABLE hg_admin_menu(id BIGINT PRIMARY KEY AUTO_INCREMENT,pid BIGINT NOT NULL,level INT NOT NULL,tree VARCHAR(255),title VARCHAR(64) NOT NULL,name VARCHAR(128) NOT NULL,path VARCHAR(200),icon VARCHAR(128),type TINYINT NOT NULL,redirect VARCHAR(255),permissions VARCHAR(512),permission_name VARCHAR(64),component VARCHAR(255),always_show TINYINT,active_menu VARCHAR(255),is_root TINYINT,is_frame TINYINT,frame_src VARCHAR(512),keep_alive TINYINT,hidden TINYINT,affix TINYINT,sort INT,remark VARCHAR(255),status TINYINT,updated_at DATETIME,created_at DATETIME,gen_codes_id BIGINT) ENGINE=InnoDB`
	const roleDDL = `CREATE TABLE hg_admin_role_menu(role_id BIGINT NOT NULL,menu_id BIGINT NOT NULL) ENGINE=InnoDB`
	definitions := []string{menuDDL, roleDDL,
		`CREATE TABLE hg_sys_addons_install(id BIGINT PRIMARY KEY AUTO_INCREMENT,name VARCHAR(50),version VARCHAR(50),status INT,created_at DATETIME,updated_at DATETIME) ENGINE=InnoDB`,
		`CREATE TABLE hg_sys_addons_config(id BIGINT PRIMARY KEY,addon_name VARCHAR(50)) ENGINE=InnoDB`,
		`CREATE TABLE hg_sys_gen_codes(id BIGINT PRIMARY KEY,addon_name VARCHAR(50)) ENGINE=InnoDB`,
	}
	exec(definitions[2])
	exec("INSERT INTO hg_sys_addons_install(name,version,status) VALUES('forum','v1.0.0',1)")
	t.Run("settings", func(t *testing.T) { testSettings(t, db, source) })
	dst := db
	run := func(q string) { exec(q) }
	for i, q := range definitions {
		if i != 2 && i != 3 {
			run(q)
		}
	}
	check := func(q string, want int) {
		t.Helper()
		var n int
		must(t, db.QueryRowContext(ctx, q).Scan(&n))
		if n != want {
			t.Fatalf("%s: got %d", q, n)
		}
	}
	run("DELETE FROM hg_sys_addons_install")
	install := func() {
		c, release, e := addontransfer.Lock(ctx, db)
		must(t, e)
		defer release()
		m, _, e := addontransfer.PrepareInstall(ctx, c, "forum")
		must(t, e)
		if m == nil {
			t.Fatal("missing installation")
		}
		must(t, addons.EnsureSchema(ctx, addons.GetModule("forum")))
		tx, e := db.BeginTx(ctx, nil)
		must(t, e)
		defer tx.Rollback()
		_, e = tx.Exec("INSERT INTO hg_sys_addons_install(id,name,version,status) VALUES(1,'forum','v1.0.0',1) ON DUPLICATE KEY UPDATE status=1")
		must(t, e)
		r, e := tx.Exec("INSERT INTO hg_admin_menu(pid,level,title,name,type,permissions) VALUES(0,1,'forum','forum_category',1,'/forum/category/list')")
		must(t, e)
		mid, e := r.LastInsertId()
		must(t, e)
		must(t, addontransfer.Record(ctx, tx, *m, []int64{mid}))
		must(t, tx.Commit())
	}
	install()
	run("INSERT INTO hg_forum_category(id,pid,name,image,status) VALUES(42,0,'test','kept',1),(43,42,'child','kept',0)")
	remove := func(token string, files bool) (*addontransfer.Removal, error) {
		return addontransfer.Remove(ctx, dst, "forum", token, files)
	}
	if _, e = remove("", false); e == nil {
		t.Fatal("purge while enabled")
	}
	run("UPDATE hg_sys_addons_install SET status=3")
	if _, e = remove("", true); e == nil {
		t.Fatal("delete before purge")
	}
	run("INSERT INTO hg_admin_menu(pid,level,title,name,type) SELECT id,2,'host','host',1 FROM hg_admin_menu WHERE pid=0 LIMIT 1")
	if _, e = remove("", false); e == nil {
		t.Fatal("mixed menus")
	}
	run("UPDATE hg_admin_menu SET pid=0 WHERE name='host'")
	plan, e := remove("", false)
	must(t, e)
	run("INSERT INTO hg_admin_role_menu SELECT 1,id FROM hg_admin_menu")
	if _, e = remove(plan.Digest, false); e == nil {
		t.Fatal("accepted changed grants")
	}
	check("SELECT COUNT(*) FROM hg_forum_category", 2)
	plan, e = remove("", false)
	must(t, e)
	run("ALTER TABLE hg_sys_addons_install ADD CONSTRAINT no_finish CHECK (status<>4)")
	if _, e = remove(plan.Digest, false); e == nil {
		t.Fatal("expected incomplete purge")
	}
	check("SELECT status FROM hg_sys_addons_install", 6)
	run("ALTER TABLE hg_sys_addons_install DROP CHECK no_finish")
	plan, e = remove("", false)
	must(t, e)
	_, e = remove(plan.Digest, false)
	must(t, e)
	check("SELECT status FROM hg_sys_addons_install", 4)
	check("SELECT COUNT(*) FROM hg_admin_menu WHERE name='host'", 1)
	check("SELECT COUNT(*) FROM hg_admin_role_menu", 1)
	const countTables = "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name LIKE 'hg_forum_%'"
	check(countTables, 6)
	check("SELECT COUNT(*) FROM hg_forum_category WHERE image='kept'", 2)
	check("SELECT COUNT(*) FROM hg_admin_menu WHERE permissions='/forum/category/list'", 0)
	install()
	check("SELECT COUNT(*) FROM hg_admin_menu WHERE permissions='/forum/category/list'", 1)
	check("SELECT COUNT(*) FROM hg_forum_category", 2)
	check("SELECT status FROM hg_forum_category WHERE id=43", 0)
	run("RENAME TABLE hg_forum_report TO old_report")
	must(t, addons.EnsureSchema(ctx, addons.GetModule("forum")))
	check(countTables, 6)
	check("SELECT COUNT(*) FROM hg_forum_category", 2)
	t.Run("generated lifecycle", func(t *testing.T) {
		root := t.TempDir()
		must(t, os.MkdirAll(filepath.Join(root, "server/resource/generate/default/addon"), 0755))
		t.Chdir(filepath.Join(root, "server"))
		adapter, e := gcfg.NewAdapterContent(`{"system":{"addonsResourcePath":"resource"}}`)
		must(t, e)
		old := g.Cfg().GetAdapter()
		g.Cfg().SetAdapter(adapter)
		t.Cleanup(func() { g.Cfg().SetAdapter(old) })
		t.Run("versioned upgrade", func(t *testing.T) { testUpgrade(t, dst) })
		const name = "demotest"
		must(t, os.WriteFile("resource/generate/default/addon/main.go.template", []byte("package @{.name}"), 0644))
		must(t, addons.Build(ctx, &addons.BuildOption{Skeleton: addons.Skeleton{Name: name, Version: "v1"}, Config: &model.BuildAddonConfig{SrcPath: "resource/generate/default/addon", WebApiPath: "../web/src/api/addons/{$name}", WebViewsPath: "../web/src/views/addons/{$name}"}}))
		data, e := os.ReadFile("addons/demotest/addon.json")
		must(t, e)
		if _, exists := addons.Inventory(name); !exists {
			addons.RegisterModule(addons.NewBase(name, data, addons.Routes{}))
		}
		conn, release, e := addontransfer.Lock(ctx, dst)
		must(t, e)
		if _, unlock, e := addontransfer.Lock(ctx, dst); e == nil {
			unlock()
			t.Fatal("concurrent change")
		}
		fresh, _, e := addontransfer.PrepareInstall(ctx, conn, name)
		must(t, e)
		release()
		if fresh == nil {
			t.Fatal("missing fresh plugin")
		}
		tx, e := dst.BeginTx(ctx, nil)
		must(t, e)
		defer tx.Rollback()
		_, e = tx.ExecContext(ctx, "INSERT INTO hg_sys_addons_install(name,version,status) VALUES('demotest','v1',1)")
		must(t, e)
		must(t, addontransfer.Record(ctx, tx, *fresh, nil))
		must(t, tx.Commit())
		run("UPDATE hg_sys_addons_install SET status=3 WHERE name='demotest'")
		run("INSERT INTO hg_sys_addons_config(addon_name) VALUES('demotest'),('host')")
		for _, files := range []bool{false, true} {
			preview, e := addontransfer.Remove(ctx, dst, name, "", files)
			must(t, e)
			if files {
				run("ALTER TABLE hg_sys_addons_install ADD CONSTRAINT no_delete CHECK (status<>8)")
				if _, e = addontransfer.Remove(ctx, dst, name, preview.Digest, true); e == nil {
					t.Fatal("expected partial delete")
				}
				check("SELECT status FROM hg_sys_addons_install WHERE name='demotest'", 7)
				run("ALTER TABLE hg_sys_addons_install DROP CHECK no_delete")
				preview, e = addontransfer.Remove(ctx, dst, name, "", true)
				must(t, e)
			}
			_, e = addontransfer.Remove(ctx, dst, name, preview.Digest, files)
			must(t, e)
		}
		check("SELECT status FROM hg_sys_addons_install WHERE name='demotest'", 8)
		check("SELECT COUNT(*) FROM hg_sys_addons_config WHERE addon_name='host'", 1)
		check("SELECT COUNT(*) FROM hg_sys_addons_config WHERE addon_name='demotest'", 0)
		if _, e = os.Stat("addons/demotest"); !os.IsNotExist(e) {
			t.Fatal("plugin sources still exist")
		}
	})

}
