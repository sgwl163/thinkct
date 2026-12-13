package addontransfer

import (
	"context"
	"database/sql"
	"fmt"
)

func CheckTransactional(ctx context.Context, db *sql.DB, tables []string) error {
	for _, name := range tables {
		var safe bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_schema=DATABASE() AND BINARY table_name=? AND table_type='BASE TABLE' AND engine='InnoDB')
  AND NOT EXISTS(SELECT 1 FROM information_schema.triggers WHERE event_object_schema=DATABASE() AND event_object_table=?)
  AND NOT EXISTS(SELECT 1 FROM information_schema.referential_constraints WHERE unique_constraint_schema=DATABASE() AND referenced_table_name=?
  AND (delete_rule IN ('CASCADE','SET NULL','SET DEFAULT') OR update_rule IN ('CASCADE','SET NULL','SET DEFAULT')))`, name, name, name).Scan(&safe)
		if err != nil {
			return err
		}
		if !safe {
			return fmt.Errorf("宿主表 %s 不支持安全的事务维护", name)
		}
	}
	return nil
}
