package db

import (
	"context"
	"database/sql"
	"regexp"
	"strconv"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
)

// ImportBuildMenus 在实际 INSERT 中写入配置 ID，归属随新菜单原子提交或回滚。
func ImportBuildMenus(ctx context.Context, database gdb.DB, id int64, content string) error {
	if id <= 0 {
		return gerror.New("生成配置ID不合法")
	}
	content, err := ownedMenuScript(content, database.GetPrefix()+"admin_menu", id)
	if err != nil {
		return err
	}
	return withMenuWrite(ctx, database, func(tx gdb.TX, table string) error {
		rows, err := tx.GetAll("SELECT id FROM "+table+" WHERE gen_codes_id=? FOR UPDATE", id)
		if err != nil {
			return gerror.Wrap(err, "读取生成菜单归属失败，请确认已执行菜单归属升级脚本")
		}
		if len(rows) > 0 {
			return gerror.New("该生成配置已有关联菜单，请先预检并清理后重试")
		}
		if database.GetConfig().Type == "pgsql" {
			// 保留完整 DO 块及其局部变量和 RETURNING。
			_, err = tx.Exec(content)
			return err
		}
		return execMysqlMenuSQL(tx, content)
	})
}

var menuInsertLine = regexp.MustCompile(`(?im)^[\t ]*INSERT\b`)

// 模板使用显式列和单行 VALUES 值列表（PostgreSQL 的 VALUES 在下一行）。
// 只处理列头，原样保留文本、函数和数据库生成 ID 的表达式。
func ownedMenuScript(content, table string, id int64) (string, error) {
	name := regexp.QuoteMeta(table)
	target := "(?:`" + name + "`|\"" + name + "\"|" + name + ")"
	header := regexp.MustCompile(`(?im)^([\t ]*INSERT\s+INTO\s+` + target + `\s*\()([\w\x60",\s]+\)\s*VALUES\s*\()`)
	inserts := len(menuInsertLine.FindAllStringIndex(content, -1))
	if inserts == 0 || len(header.FindAllStringIndex(content, -1)) != inserts {
		return "", gerror.New("生成菜单 SQL 的目标表或 INSERT 格式与模板不符")
	}
	return header.ReplaceAllString(content, "${1}gen_codes_id, ${2}"+strconv.FormatInt(id, 10)+", "), nil
}

// InspectBuildMenus 返回配置实际拥有的菜单数。存在外部子菜单时，同时返回阻塞原因。
func InspectBuildMenus(ctx context.Context, database gdb.DB, id int64) (int, error) {
	if id <= 0 {
		return 0, gerror.New("生成配置ID不合法")
	}
	var count int
	err := database.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		ids, err := inspectOwnedMenus(tx, menuTable(database), id, false)
		count = len(ids)
		return err
	})
	return count, err
}

func menuTable(database gdb.DB) string {
	return database.GetCore().QuoteWord(database.GetPrefix() + "admin_menu")
}

func inspectOwnedMenus(tx gdb.TX, table string, id int64, lock bool) ([]int64, error) {
	suffix := ""
	if lock {
		suffix = " FOR UPDATE"
	}
	rows, err := tx.GetAll("SELECT id FROM "+table+" WHERE gen_codes_id=? ORDER BY id"+suffix, id)
	if err != nil {
		return nil, gerror.Wrap(err, "读取生成菜单归属失败，请确认已执行菜单归属升级脚本")
	}
	var ids []int64
	for _, row := range rows {
		ids = append(ids, row["id"].Int64())
	}
	if len(ids) == 0 {
		return nil, nil
	}
	children, err := tx.GetAll("SELECT id,gen_codes_id FROM "+table+" WHERE pid IN (?)"+suffix, ids)
	if err != nil {
		return ids, gerror.Wrap(err, "读取生成菜单子节点失败")
	}
	for _, child := range children {
		if child["gen_codes_id"].Int64() != id {
			return ids, gerror.Newf("菜单 %d 属于其他配置或为手工菜单，请先移出再清理", child["id"].Int64())
		}
	}
	return ids, nil
}

// CleanBuildMenus 在删除事务内重新检查外部子节点，失败时保留全部菜单和归属供重试。
func CleanBuildMenus(ctx context.Context, database gdb.DB, id int64) error {
	if id <= 0 {
		return gerror.New("生成配置ID不合法")
	}
	return withMenuWrite(ctx, database, func(tx gdb.TX, table string) error {
		ids, err := inspectOwnedMenus(tx, table, id, true)
		if err != nil || len(ids) == 0 {
			return err
		}
		roles := database.GetCore().QuoteWord(database.GetPrefix() + "admin_role_menu")
		if _, err = tx.Exec("DELETE FROM "+roles+" WHERE menu_id IN (?)", ids); err != nil {
			return gerror.Wrap(err, "清理生成菜单角色关联失败")
		}
		if _, err = tx.Exec("DELETE FROM "+table+" WHERE gen_codes_id=? AND id IN (?)", id, ids); err != nil {
			return gerror.Wrap(err, "清理生成菜单失败")
		}
		return nil
	})
}

// MySQL 的归属和 pid 范围用 next-key lock 保护。PostgreSQL 没有间隙锁，
// 清理和导入先取得阻止其他菜单写入的表锁，再查询当前已提交数据。
func withMenuWrite(ctx context.Context, database gdb.DB, run func(gdb.TX, string) error) error {
	opts := gdb.DefaultTxOptions()
	switch database.GetConfig().Type {
	case "mysql", "mariadb":
		opts.Isolation = sql.LevelRepeatableRead
	case "pgsql":
		opts.Isolation = sql.LevelReadCommitted
	default:
		return gerror.New("当前数据库不支持生成菜单导入与清理")
	}
	table := menuTable(database)
	return database.TransactionWithOptions(ctx, opts, func(ctx context.Context, tx gdb.TX) error {
		if database.GetConfig().Type == "pgsql" {
			if _, err := tx.Exec("LOCK TABLE " + table + " IN SHARE ROW EXCLUSIVE MODE"); err != nil {
				return gerror.Wrap(err, "锁定菜单表失败")
			}
		} else {
			// 覆盖主键全范围和末尾间隙，包括当前没有子菜单的 pid。
			if _, err := tx.GetAll("SELECT id FROM " + table + " FORCE INDEX (PRIMARY) ORDER BY id FOR UPDATE"); err != nil {
				return gerror.Wrap(err, "锁定菜单表失败")
			}
		}
		return run(tx, table)
	})
}
