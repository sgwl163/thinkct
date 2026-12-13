package addontransfer_test

import (
	"context"
	"database/sql"
	"errors"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/addontransfer"
	"testing"
)

type versioned struct {
	*addons.Base
	steps []addons.UpgradeStep
}

func (m *versioned) Upgrades() []addons.UpgradeStep { return m.steps }

func TestUpgradePlan(t *testing.T) {
	m := &versioned{Base: addons.NewBase("testup", []byte(`{"name":"testup","format":1,"namespace":"hg_testup_","version":"v1.10.0"}`), addons.Routes{})}
	apply := func(context.Context, *sql.Conn) error { return nil }
	m.steps = []addons.UpgradeStep{{Version: "v1.2.0", Apply: apply}, {Version: "1.10.0", Apply: apply}}
	for _, v := range []string{"v1.10.0", "2.0.0", "wrong"} {
		if _, err := addons.UpgradePlan(m, v); err == nil {
			t.Fatal(v)
		}
	}
	steps, e := addons.UpgradePlan(m, "1.2.0")
	must(t, e)
	if len(steps) != 1 {
		t.Fatal(steps)
	}
	m.steps[1].Version = "v1.1.0"
	if _, e = addons.UpgradePlan(m, "v1"); e == nil {
		t.Fatal("unordered")
	}
}

func testUpgrade(t *testing.T, db *sql.DB) {
	ctx := context.Background()
	const name = "stepdemo"
	m := &versioned{Base: addons.NewBase(name, []byte(`{"name":"stepdemo","format":1,"namespace":"hg_stepdemo_","version":"v1.2.0","tables":["hg_stepdemo_item"]}`), addons.Routes{})}
	if _, exists := addons.Inventory(name); !exists {
		addons.RegisterModule(m)
	}
	run := func(q string) { t.Helper(); _, e := db.Exec(q); must(t, e) }
	run("CREATE TABLE hg_stepdemo_item(id INT PRIMARY KEY, label VARCHAR(50)) ENGINE=InnoDB")
	run("INSERT INTO hg_stepdemo_item VALUES(42,'keep')")
	run("INSERT INTO hg_sys_addons_install(name,version,status) VALUES('stepdemo','v1.0.0',3)")
	old := m.Manifest()
	old.Version = "v1.0.0"
	tx, e := db.Begin()
	must(t, e)
	defer tx.Rollback()
	must(t, addontransfer.Record(ctx, tx, old, nil))
	must(t, tx.Commit())
	calls := 0
	m.steps = []addons.UpgradeStep{{Version: "v1.1.0", Apply: func(ctx context.Context, c *sql.Conn) error {
		calls++
		_, err := c.ExecContext(ctx, "ALTER TABLE hg_stepdemo_item ADD visible INT DEFAULT 1")
		return err
	}}, {Version: "v1.2.0", Apply: func(ctx context.Context, c *sql.Conn) error { return errors.New("simulated failure") }}}
	c, release, e := addontransfer.Lock(ctx, db)
	must(t, e)
	defer release()
	if _, e = addontransfer.BeginUpgrade(ctx, c, m, false); e == nil {
		t.Fatal("expected failed migration")
	}
	check := func(q string, want int) {
		t.Helper()
		var n int
		must(t, db.QueryRow(q).Scan(&n))
		if n != want {
			t.Fatalf("%s: %d", q, n)
		}
	}
	check("SELECT status FROM hg_sys_addons_install WHERE name='stepdemo' AND version='v1.0.0'", 9)
	m.steps[1].Apply = func(ctx context.Context, c *sql.Conn) error {
		_, err := c.ExecContext(ctx, "ALTER TABLE hg_stepdemo_item ADD INDEX idx_visible(visible)")
		return err
	}
	u, e := addontransfer.BeginUpgrade(ctx, c, m, false)
	must(t, e)
	if calls != 1 {
		t.Fatal("replayed completed migration")
	}
	tx, e = db.Begin()
	must(t, e)
	defer tx.Rollback()
	must(t, u.VerifyMenus(ctx, tx))
	must(t, u.Finish(ctx, tx, nil))
	must(t, tx.Rollback())
	u, e = addontransfer.BeginUpgrade(ctx, c, m, false)
	must(t, e)
	tx, e = db.Begin()
	must(t, e)
	defer tx.Rollback()
	must(t, u.Finish(ctx, tx, nil))
	must(t, tx.Commit())
	check("SELECT visible FROM hg_stepdemo_item WHERE id=42 AND label='keep'", 1)
	check("SELECT status FROM hg_sys_addons_install WHERE name='stepdemo' AND version='v1.2.0'", 3)
	check("SELECT COUNT(*) FROM hg_sys_addons_upgrade", 0)
	if _, e = addontransfer.BeginUpgrade(ctx, c, m, false); e == nil {
		t.Fatal("repeated disabled upgrade")
	}
	release()
	plan, e := addontransfer.Remove(ctx, db, name, "", false)
	must(t, e)
	_, e = addontransfer.Remove(ctx, db, name, plan.Digest, false)
	must(t, e)

	// 旧菜单随卸载删除，跨版本重装不能再次核对这些已不存在的菜单。
	run(`UPDATE hg_sys_addons_install SET version='v1.0.0' WHERE name='stepdemo'`)
	run(`UPDATE hg_sys_addons_resources SET ownership=JSON_SET(ownership,'$.Version','v1.0.0','$.Menus',JSON_OBJECT('99999','removed')) WHERE install_id=(SELECT id FROM hg_sys_addons_install WHERE name='stepdemo')`)
	c, release, e = addontransfer.Lock(ctx, db)
	must(t, e)
	defer release()
	m = addons.GetModule(name).(*versioned)
	calls = 0
	m.steps = []addons.UpgradeStep{{Version: "v1.1.0", Apply: func(ctx context.Context, c *sql.Conn) error {
		calls++
		_, err := c.ExecContext(ctx, "ALTER TABLE hg_stepdemo_item ADD score INT DEFAULT 7")
		return err
	}}, {Version: "v1.2.0", Apply: func(context.Context, *sql.Conn) error { return errors.New("interrupted") }}}
	if _, _, e = addontransfer.PrepareInstall(ctx, c, name); e == nil {
		t.Fatal("expected failed reinstall")
	}
	check("SELECT status FROM hg_sys_addons_install WHERE name='stepdemo' AND version='v1.0.0'", 9)
	m.steps[1].Apply = func(ctx context.Context, c *sql.Conn) error {
		_, err := c.ExecContext(ctx, "ALTER TABLE hg_stepdemo_item ADD INDEX idx_score(score)")
		return err
	}
	if _, e = addontransfer.BeginUpgrade(ctx, c, m, false); e == nil {
		t.Fatal("reinstall resumed without install permission")
	}
	check("SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='hg_stepdemo_item' AND INDEX_NAME='idx_score'", 0)
	u, e = addontransfer.BeginUpgrade(ctx, c, m, true)
	must(t, e)
	if calls != 1 || u.Status != 4 {
		t.Fatal("reinstall checkpoint not restored")
	}
	tx, e = db.Begin()
	must(t, e)
	defer tx.Rollback()
	must(t, u.VerifyMenus(ctx, tx))
	must(t, u.Finish(ctx, tx, nil))
	must(t, tx.Commit())
	check("SELECT score FROM hg_stepdemo_item WHERE id=42 AND label='keep'", 7)
	check("SELECT status FROM hg_sys_addons_install WHERE name='stepdemo' AND version='v1.2.0'", 1)
	check("SELECT COUNT(*) FROM hg_sys_addons_upgrade", 0)
}
