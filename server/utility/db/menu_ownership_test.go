package db

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

func TestOwnedMenuScript(t *testing.T) {
	for _, name := range []string{"source.sql.template", "source_pgsql.sql.template"} {
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile("../../resource/generate/default/curd/" + name)
			if err != nil {
				t.Fatal(err)
			}
			script := strings.ReplaceAll(string(b), "@{.menuTable}", "demo_admin_menu")
			out, err := ownedMenuScript(script, "demo_admin_menu", 27)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Count(script, "INSERT INTO")
			if want == 0 || strings.Count(out, "gen_codes_id, ") != want || strings.Count(out, "VALUES (27, ") != want {
				t.Fatalf("未标记全部 %d 条菜单 INSERT", want)
			}
			if got := strings.ReplaceAll(strings.ReplaceAll(out, "gen_codes_id, ", ""), "VALUES (27, ", "VALUES ("); got != script {
				t.Fatal("改变了原始菜单脚本的其他内容")
			}
		})
	}
	if _, err := ownedMenuScript("INSERT INTO other_table (id) VALUES (NULL)", "demo_admin_menu", 27); err == nil {
		t.Fatal("错误的目标表应被拒绝")
	}
}

// HOTGO_MENU_TEST_MYSQL_LINK points at an isolated test database. Each run
// creates and removes only its uniquely prefixed fixture tables.
func TestBuildMenusMySQL(t *testing.T) {
	link := os.Getenv("HOTGO_MENU_TEST_MYSQL_LINK")
	if link == "" {
		t.Skip("需要独立 MySQL 测试数据库")
	}
	ctx := context.Background()
	prefix := fmt.Sprintf("menu_test_%d_", time.Now().UnixNano())
	database, err := gdb.New(gdb.ConfigNode{Type: "mysql", Link: link, Prefix: prefix})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close(ctx)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(query string, want int) {
		t.Helper()
		v, err := database.GetValue(ctx, query)
		if err != nil || v.Int() != want {
			t.Fatalf("%s: got %v, want %d, err %v", query, v, want, err)
		}
	}
	menu, roles := prefix+"admin_menu", prefix+"admin_role_menu"
	exec("CREATE TABLE " + menu + " (id BIGINT AUTO_INCREMENT PRIMARY KEY, pid BIGINT, name VARCHAR(64) UNIQUE, gen_codes_id BIGINT NULL, KEY(pid), KEY(gen_codes_id)) ENGINE=InnoDB")
	defer exec("DROP TABLE " + menu)
	exec("CREATE TABLE " + roles + " (menu_id BIGINT) ENGINE=InnoDB")
	defer exec("DROP TABLE " + roles)
	exec("INSERT INTO " + menu + " (id,pid,name) VALUES (7,0,'history')")
	script := "INSERT INTO `" + menu + "` (pid,name) VALUES (7,'generated');\nSET @root=LAST_INSERT_ID();\nINSERT INTO `" + menu + "` (pid,name) VALUES (@root,'button');"
	if err := ImportBuildMenus(ctx, database, 12, script+"\nINSERT INTO `"+menu+"` (pid,name) VALUES (0,'history');"); err == nil {
		t.Fatal("重复名称必须回滚整批导入")
	}
	count("SELECT COUNT(*) FROM "+menu, 1)
	if err := ImportBuildMenus(ctx, database, 12, script); err != nil {
		t.Fatal(err)
	}
	if err := ImportBuildMenus(ctx, database, 12, strings.ReplaceAll(script, "generated", "different")); err == nil {
		t.Fatal("已有归属时应拒绝重新导入")
	}
	if n, err := InspectBuildMenus(ctx, database, 12); err != nil || n != 2 {
		t.Fatalf("导入后预检 %d, %v", n, err)
	}
	exec("INSERT INTO " + roles + " SELECT id FROM " + menu)
	exec("INSERT INTO " + menu + " (pid,name) SELECT id,'manual' FROM " + menu + " WHERE name='button'")
	if n, err := InspectBuildMenus(ctx, database, 12); err == nil || n != 2 {
		t.Fatalf("手工子菜单预检 %d, %v", n, err)
	}
	if err := CleanBuildMenus(ctx, database, 12); err == nil {
		t.Fatal("存在手工子菜单时仍能删除")
	}
	count("SELECT COUNT(*) FROM "+roles, 3)
	exec("UPDATE " + menu + " SET pid=7 WHERE name='manual'")
	// 菜单删除晚于角色关联删除，故障时两次写入必须一起回滚。
	exec("CREATE TRIGGER " + prefix + "fail_delete BEFORE DELETE ON " + menu + " FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='forced failure'")
	if err := CleanBuildMenus(ctx, database, 12); err == nil {
		t.Fatal("清理故障应返回错误")
	}
	count("SELECT COUNT(*) FROM "+roles, 3)
	count("SELECT COUNT(*) FROM "+menu+" WHERE gen_codes_id=12", 2)
	exec("DROP TRIGGER " + prefix + "fail_delete")
	if err := CleanBuildMenus(ctx, database, 12); err != nil {
		t.Fatal(err)
	}
	if err := CleanBuildMenus(ctx, database, 12); err != nil {
		t.Fatal(err)
	}
	count("SELECT COUNT(*) FROM "+menu+" WHERE name IN ('history','manual')", 2)
	count("SELECT COUNT(*) FROM "+menu, 2)
	count("SELECT COUNT(*) FROM "+roles+" WHERE menu_id=7", 1)
	count("SELECT COUNT(*) FROM "+roles, 1)
}
