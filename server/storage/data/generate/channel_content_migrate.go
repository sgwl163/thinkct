//go:build ignore

// Run from server with go run ./storage/data/generate/channel_content_migrate.go.
// Stop application writes before running. Backups never print page content.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	dsn := os.Getenv("HOTGO_MIGRATION_DSN")
	if dsn == "" {
		return fmt.Errorf("HOTGO_MIGRATION_DSN is required")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	backup := map[string][]map[string]interface{}{}
	for _, table := range []string{"hg_web_channel", "hg_web_channel_page"} {
		var exists int
		if err = db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?", table).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			continue
		}
		rows, e := db.Query("SELECT * FROM " + table)
		if e != nil {
			return e
		}
		cols, e := rows.Columns()
		if e != nil {
			rows.Close()
			return e
		}
		backup[table] = []map[string]interface{}{}
		for rows.Next() {
			vals := make([]interface{}, len(cols))
			ptrs := make([]interface{}, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if e = rows.Scan(ptrs...); e != nil {
				rows.Close()
				return e
			}
			row := map[string]interface{}{}
			for i, c := range cols {
				if b, ok := vals[i].([]byte); ok {
					row[c] = string(b)
				} else {
					row[c] = vals[i]
				}
			}
			backup[table] = append(backup[table], row)
		}
		if e = rows.Err(); e != nil {
			rows.Close()
			return e
		}
		rows.Close()
	}
	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return err
	}
	path := "storage/data/generate/channel_content_backup_" + time.Now().Format("20060102_150405.000000000") + ".json"
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	read, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(read, data) {
		return fmt.Errorf("backup verification failed")
	}
	fmt.Printf("Verified backup: %s; channels=%d; legacy pages=%d\n", path, len(backup["hg_web_channel"]), len(backup["hg_web_channel_page"]))
	script, err := os.ReadFile("storage/data/generate/web_channel_content.sql")
	if err != nil {
		return err
	}
	delimiter := ";"
	var statement strings.Builder
	for _, line := range strings.Split(string(script), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") || trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "DELIMITER ") {
			delimiter = strings.TrimSpace(strings.TrimPrefix(trimmed, "DELIMITER "))
			continue
		}
		statement.WriteString(line)
		statement.WriteByte('\n')
		sqlText := strings.TrimSpace(statement.String())
		if strings.HasSuffix(sqlText, delimiter) {
			sqlText = strings.TrimSuffix(sqlText, delimiter)
			if _, err = db.Exec(sqlText); err != nil {
				return fmt.Errorf("migration failed (backup preserved): %w", err)
			}
			statement.Reset()
		}
	}
	if strings.TrimSpace(statement.String()) != "" {
		return fmt.Errorf("unfinished migration statement")
	}
	fmt.Println("Migration completed; legacy table removed after verification")
	return nil
}
