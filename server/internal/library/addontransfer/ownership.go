package addontransfer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

// Lock holds the same database-wide lock for normal and ZIP lifecycle operations.
func Lock(ctx context.Context, db *sql.DB) (*sql.Conn, func(), error) {
	if db.Stats().MaxOpenConnections == 1 {
		return nil, nil, errors.New("插件操作需要至少两个数据库连接")
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, nil, err
	}
	release := func() { conn.Raw(func(any) error { return driver.ErrBadConn }); conn.Close() }
	var locked int
	if err = conn.QueryRowContext(ctx, `SELECT GET_LOCK(CONCAT('addon:',LEFT(SHA2(DATABASE(),256),48)),0)`).Scan(&locked); err != nil || locked != 1 {
		release()
		return nil, nil, errors.New("无法获取插件数据库操作锁，请稍后再试")
	}
	return conn, release, nil
}

type executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}
type reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func installation(ctx context.Context, c reader, name string) (id int64, status int, version string, err error) {
	var count int
	err = c.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(MAX(id),0),COALESCE(MAX(status),0),COALESCE(MAX(version),'') FROM hg_sys_addons_install WHERE LOWER(name)=LOWER(?) FOR UPDATE`, name).Scan(&count, &id, &status, &version)
	if err == nil && (count > 1 || count == 1 && id <= 0) {
		err = errors.New("插件安装记录重复或无效")
	}
	return
}
func transition(ctx context.Context, c executor, id int64, from, to int, version string) error {
	r, err := c.ExecContext(ctx, `UPDATE hg_sys_addons_install SET status=?,version=?,updated_at=NOW() WHERE id=? AND status=?`, to, version, id, from)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("插件状态已变化，请刷新后重试")
	}
	return nil
}

// Created outside the install transaction. Never backfill ownership from names.
func EnsureLedger(ctx context.Context, c executor) error {
	_, err := c.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS hg_sys_addons_resources (install_id BIGINT PRIMARY KEY, ownership JSON NOT NULL) ENGINE=InnoDB`)
	return err
}

type ownership struct {
	Name, Version string
	Menus         map[int64]string
}

func fingerprint(v any) string { b, _ := json.Marshal(v); return fmt.Sprintf("%x", sha256.Sum256(b)) }

func menuIdentity(ctx context.Context, tx *sql.Tx, id int64) (string, string, error) {
	var data, title string
	err := tx.QueryRowContext(ctx, `SELECT JSON_ARRAY(id,pid,level,tree,title,name,path,type,component,permissions,gen_codes_id,created_at),title FROM hg_admin_menu WHERE id=? FOR UPDATE`, id).Scan(&data, &title)
	return fingerprint(data), title, err
}
func Record(ctx context.Context, tx *sql.Tx, m addons.Manifest, ids []int64) error {
	if err := m.Validate(m.Name); err != nil {
		return err
	}
	id, _, _, err := installation(ctx, tx, m.Name)
	if err != nil {
		return err
	}
	if id <= 0 {
		return errors.New("没有有效安装记录")
	}
	o := ownership{Name: m.Name, Version: m.Version, Menus: map[int64]string{}}
	for _, mid := range ids {
		key, _, e := menuIdentity(ctx, tx, mid)
		if e != nil {
			return e
		}
		o.Menus[mid] = key
	}
	b, err := json.Marshal(o)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO hg_sys_addons_resources(install_id,ownership) VALUES(?,?) ON DUPLICATE KEY UPDATE ownership=?`, id, b, b)
	return err
}

// PrepareInstall 复用安装记录里的旧版本，跨版本重装先走增量升级。
func PrepareInstall(ctx context.Context, c *sql.Conn, name string) (*addons.Manifest, *UpgradeRun, error) {
	m, ok := addons.Inventory(name)
	if !ok || !m.Independent(name) {
		return nil, nil, nil
	}
	id, status, from, err := installation(ctx, c, name)
	if err != nil {
		return nil, nil, err
	}
	if id != 0 && status == consts.AddonsInstallStatusDeleted {
		if _, ready := addons.RebuiltSource(name); !ready {
			return nil, nil, errors.New("请核对同名插件源码并重新编译启动服务后安装")
		}
		if err = transition(ctx, c, id, status, consts.AddonsInstallStatusNo, m.Version); err != nil {
			return nil, nil, err
		}
		status = consts.AddonsInstallStatusNo
	}
	if id != 0 && status != consts.AddonsInstallStatusNo {
		if status != consts.AddonsInstallStatusPurged {
			return nil, nil, nil
		}
		if from != m.Version {
			run, err := beginUpgrade(ctx, c, addons.GetModule(name), id, status, from, true)
			return nil, run, err
		}
	}
	if err = EnsureLedger(ctx, c); err != nil {
		return nil, nil, err
	}
	return &m, nil, nil
}

func removable(name string) (addons.Manifest, error) {
	m, ok := addons.Inventory(name)
	if !ok || !m.Independent(name) {
		return m, errors.New("插件声明不完整或存在宿主、共享依赖，禁止自动清理")
	}
	if addons.HasStarted(name) {
		return m, errors.New("请先停用并正常重启所有服务实例，停止插件相关任务")
	}
	return m, nil
}
