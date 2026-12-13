package addontransfer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

// UpgradeRun tracks only unfinished changes. The caller holds Lock until Finish commits.
type UpgradeRun struct {
	ID           int64
	From, Target string
	Status       int
	Plan         string
	Next         int
	Owned        *ownership
}

const upgrading = consts.AddonsInstallStatusUpgrading

func BeginUpgrade(ctx context.Context, c *sql.Conn, m addons.Module, canInstall bool) (*UpgradeRun, error) {
	sk := m.GetSkeleton()
	id, status, from, err := installation(ctx, c, sk.Name)
	if err != nil {
		return nil, err
	}
	if status != consts.AddonsInstallStatusOk && status != consts.AddonsInstallStatusUn && status != upgrading {
		return nil, errors.New("当前状态无法升级")
	}
	return beginUpgrade(ctx, c, m, id, status, from, canInstall)
}

func beginUpgrade(ctx context.Context, c *sql.Conn, m addons.Module, id int64, status int, from string, canInstall bool) (*UpgradeRun, error) {
	sk := m.GetSkeleton()
	reinstall := status == consts.AddonsInstallStatusPurged
	if from == sk.Version && status == consts.AddonsInstallStatusOk {
		return nil, nil
	}
	if addons.HasStarted(sk.Name) {
		return nil, errors.New("升级前请先停止旧实例及相关任务并正常重启")
	}
	steps, err := addons.UpgradePlan(m, from)
	if err != nil {
		return nil, err
	}
	versions := []string{sk.Name, from, sk.Version}
	for _, s := range steps {
		versions = append(versions, s.Version)
	}
	key := fingerprint(versions)
	u := &UpgradeRun{ID: id, Status: status, From: from, Target: sk.Version, Plan: key}
	meta, hasMeta := addons.Inventory(sk.Name)
	if status == upgrading {
		var raw []byte
		if err = c.QueryRowContext(ctx, "SELECT progress FROM hg_sys_addons_upgrade WHERE install_id=?", id).Scan(&raw); err != nil {
			return nil, err
		}
		if json.Unmarshal(raw, u) != nil || u.ID != id || u.Plan != key || u.From != from || u.Target != sk.Version || u.Next < 0 || u.Next > len(steps) || (u.Status != consts.AddonsInstallStatusOk && u.Status != consts.AddonsInstallStatusUn && u.Status != consts.AddonsInstallStatusPurged) {
			return nil, errors.New("升级计划已变化，请使用原目标版本重试")
		}
		// 重试来自升级入口，恢复重装前先核对安装权限。
		if u.Status == consts.AddonsInstallStatusPurged && !canInstall {
			return nil, errors.New("跨版本重装需要安装权限")
		}
	} else {
		if err = EnsureLedger(ctx, c); err != nil {
			return nil, err
		}
		if _, err = c.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS hg_sys_addons_upgrade (install_id BIGINT PRIMARY KEY, progress JSON NOT NULL) ENGINE=InnoDB`); err != nil {
			return nil, err
		}
		tx, e := c.BeginTx(ctx, nil)
		if e != nil {
			return nil, e
		}
		defer tx.Rollback()
		var raw []byte
		e = tx.QueryRowContext(ctx, "SELECT ownership FROM hg_sys_addons_resources WHERE install_id=? FOR UPDATE", id).Scan(&raw)
		if e == nil {
			var o ownership
			if !hasMeta || meta.Validate(sk.Name) != nil || json.Unmarshal(raw, &o) != nil || o.Name != sk.Name || o.Version != from || o.Menus == nil {
				return nil, errors.New("插件归属记录不一致")
			}

			// 卸载已清理旧菜单，重装只登记本次新建的菜单。
			if reinstall {
				o.Menus = map[int64]string{}
			}
			u.Owned = &o
			if e = u.VerifyMenus(ctx, tx); e != nil {
				return nil, e
			}
		} else if !errors.Is(e, sql.ErrNoRows) {
			return nil, e
		}
		if reinstall && u.Owned == nil {
			return nil, errors.New("缺少卸载前的插件归属记录")
		}
		if e = transition(ctx, tx, id, status, upgrading, from); e != nil {
			return nil, e
		}
		data, e := json.Marshal(u)
		if e != nil {
			return nil, e
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO hg_sys_addons_upgrade VALUES (?,?)", id, data); e != nil {
			return nil, e
		}
		if e = tx.Commit(); e != nil {
			return nil, e
		}
	}
	if u.Owned != nil && (!hasMeta || meta.Validate(sk.Name) != nil || u.Owned.Name != sk.Name) {
		return nil, errors.New("无法验证升级清单")
	}
	// 先补齐缺表，再执行历史步骤，最后验证目标结构。DDL 不进入菜单事务。
	if err = addons.CreateMissingTables(ctx, m); err != nil {
		return nil, err
	}
	for u.Next < len(steps) {
		s := steps[u.Next]
		if err = s.Apply(ctx, c); err != nil {
			return nil, fmt.Errorf("升级到 %s 失败，可重试: %w", s.Version, err)
		}
		u.Next++
		data, e := json.Marshal(u)
		if e != nil {
			return nil, e
		}
		if _, e = c.ExecContext(ctx, "UPDATE hg_sys_addons_upgrade SET progress=? WHERE install_id=?", data, id); e != nil {
			return nil, e
		}
	}
	if err = addons.ValidateSchema(ctx, m); err != nil {
		return nil, err
	}
	return u, nil
}

// Finish commits menu changes, the installed version and ownership together.
func (u *UpgradeRun) Finish(ctx context.Context, tx *sql.Tx, ids []int64) error {
	if u.Owned != nil {
		o := u.Owned
		for _, id := range ids {
			o.Menus[id] = ""
		}
		for id := range o.Menus {
			v, _, err := menuIdentity(ctx, tx, id)
			if err != nil {
				return err
			}
			o.Menus[id] = v
		}
		o.Version = u.Target
		raw, err := json.Marshal(o)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE hg_sys_addons_resources SET ownership=? WHERE install_id=?", raw, u.ID); err != nil {
			return err
		}
	}
	status := u.Status
	if status == consts.AddonsInstallStatusPurged {
		status = consts.AddonsInstallStatusOk
	}
	if err := transition(ctx, tx, u.ID, upgrading, status, u.Target); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM hg_sys_addons_upgrade WHERE install_id=?", u.ID)
	return err
}

func (u *UpgradeRun) VerifyMenus(ctx context.Context, tx *sql.Tx) error {
	if u.Owned == nil {
		return nil
	}
	for mid, want := range u.Owned.Menus {
		got, _, e := menuIdentity(ctx, tx, mid)
		if e != nil || got != want {
			return fmt.Errorf("菜单 %d 归属已变化", mid)
		}
	}
	return nil
}
