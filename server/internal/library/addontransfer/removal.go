package addontransfer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

type Removal struct {
	Items  []string
	Files  []addons.SourceRemovalItem
	Digest string
}

// Remove previews when digest is empty. The caller holds the generation lock.
func Remove(ctx context.Context, db *sql.DB, name, digest string, deleteFiles bool) (*Removal, error) {
	m, err := removable(name)
	if err != nil {
		return nil, err
	}
	conn, release, err := Lock(ctx, db)
	if err != nil {
		return nil, err
	}
	defer release()
	id, status, version, err := installation(ctx, conn, name)
	if err != nil {
		return nil, err
	}
	from, partial, done := consts.AddonsInstallStatusUn, consts.AddonsInstallStatusPurgePartial, consts.AddonsInstallStatusPurged
	if deleteFiles {
		from, partial, done = status, consts.AddonsInstallStatusDeletePartial, consts.AddonsInstallStatusDeleted
		if status != consts.AddonsInstallStatusUn && status != consts.AddonsInstallStatusPurged && status != consts.AddonsInstallStatusPurgePartial && status != partial {
			return nil, errors.New("插件状态或版本不符，请先停用插件再卸载")
		}
	}
	if id == 0 || version != m.Version || status != from && status != partial {
		return nil, errors.New("插件状态或版本不符，请先停用插件再卸载")
	}
	if err = CheckTransactional(ctx, db, []string{"hg_sys_addons_install", "hg_admin_menu", "hg_admin_role_menu", "hg_sys_addons_resources", "hg_sys_addons_config"}); err != nil {
		return nil, fmt.Errorf("无法验证资源归属，旧安装不能自动清理: %w", err)
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var raw []byte
	var o ownership
	if err = tx.QueryRowContext(ctx, `SELECT ownership FROM hg_sys_addons_resources WHERE install_id=? FOR UPDATE`, id).Scan(&raw); err != nil || json.Unmarshal(raw, &o) != nil || o.Name != name || o.Version != version {
		return nil, errors.New("本站没有完整的安装归属记录，请人工核对，禁止自动删除")
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM hg_sys_gen_codes WHERE addon_name=? FOR UPDATE`, name).Scan(&count); err != nil {
		return nil, err
	}
	if count != 0 {
		return nil, errors.New("存在关联代码生成记录，请先核对生成文件及菜单")
	}
	plan := &Removal{}
	menusRemoved := deleteFiles && status == consts.AddonsInstallStatusPurged
	allowMissingMenus := deleteFiles && (status == consts.AddonsInstallStatusPurgePartial || status == consts.AddonsInstallStatusDeletePartial)
	ids, roles, err := reviewMenus(ctx, tx, name, o.Menus, menusRemoved, allowMissingMenus, plan)
	if err != nil {
		return nil, err
	}
	var filesPlan addons.SourceRemovalPlan
	var configs []int64
	if deleteFiles {
		filesPlan, err = addons.RemovalSourcePlan(name)
		if err != nil {
			return nil, fmt.Errorf("无法生成源码清理预览: %w", err)
		}
		plan.Files = filesPlan.Items
		configs, err = queryIDs(ctx, tx, `SELECT id FROM hg_sys_addons_config WHERE BINARY addon_name=? ORDER BY id FOR UPDATE`, name)
		if err != nil {
			return nil, err
		}
		plan.Items = append(plan.Items, fmt.Sprintf("插件配置 %d 条及资源归属记录", len(configs)))
	}
	filesDigest := filesPlan.Digest
	plan.Digest = fingerprint([]any{id, status, o, plan.Items, filesDigest, configs, roles})
	if digest == "" {
		return plan, nil
	}
	if digest != plan.Digest {
		return nil, errors.New("操作范围已变化，请重新预览")
	}
	// Persist the disabled intermediate state independently before irreversible changes.
	if status != partial && (deleteFiles || status == from) {
		if err = transition(ctx, conn, id, status, partial, version); err != nil {
			return nil, err
		}
	}
	if deleteFiles {
		for _, mid := range ids {
			if _, err = tx.ExecContext(ctx, `DELETE FROM hg_admin_role_menu WHERE menu_id=?`, mid); err != nil {
				return nil, err
			}
			if _, err = tx.ExecContext(ctx, `DELETE FROM hg_admin_menu WHERE id=?`, mid); err != nil {
				return nil, err
			}
		}
		if err = addons.StageSourceDeletion(name, filesPlan.Digest); err != nil {
			return nil, err
		}
		for _, cid := range configs {
			if _, err = tx.ExecContext(ctx, `DELETE FROM hg_sys_addons_config WHERE id=? AND BINARY addon_name=?`, cid, name); err != nil {
				return nil, err
			}
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM hg_sys_addons_resources WHERE install_id=?`, id); err != nil {
			return nil, err
		}
	} else {
		// 卸载只移除菜单和角色授权，保留业务表供重装使用。
		for _, mid := range ids {
			if _, err = tx.ExecContext(ctx, `DELETE FROM hg_admin_role_menu WHERE menu_id=?`, mid); err != nil {
				return nil, err
			}
			if _, err = tx.ExecContext(ctx, `DELETE FROM hg_admin_menu WHERE id=?`, mid); err != nil {
				return nil, err
			}
		}
	}
	if err = transition(ctx, tx, id, partial, done, version); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if deleteFiles {
		if err = addons.FinishSourceDeletion(name, filesDigest); err != nil {
			return nil, fmt.Errorf("插件已删除，清理进度文件失败: %w", err)
		}
	}
	return plan, nil
}

func queryIDs(ctx context.Context, tx *sql.Tx, q string, args ...any) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func reviewMenus(ctx context.Context, tx *sql.Tx, name string, owned map[int64]string, deleted, allowMissing bool, plan *Removal) ([]int64, [][]int64, error) {
	prefix := "/addons/" + name + "/"
	candidates, err := queryIDs(ctx, tx, `SELECT id FROM hg_admin_menu WHERE name=? OR LEFT(component,CHAR_LENGTH(?))=? OR permissions REGEXP ? FOR UPDATE`, consts.AddonsTag+name, prefix, prefix, "(^|,)[[:space:]]*/"+name+"/")
	if err != nil {
		return nil, nil, err
	}
	for _, id := range candidates {
		if deleted || owned[id] == "" {
			return nil, nil, fmt.Errorf("菜单 %d 归属不明或已被复用", id)
		}
	}
	var ids []int64
	for id := range owned {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var roles [][]int64
	total := 0
	for _, id := range ids {
		key, title, e := menuIdentity(ctx, tx, id)
		missing := errors.Is(e, sql.ErrNoRows)
		if deleted {
			if !missing {
				return nil, nil, errors.New("原菜单仍存在或已被复用")
			}
		} else if !(missing && allowMissing) && (e != nil || key != owned[id]) {
			return nil, nil, fmt.Errorf("菜单 %d 已修改或缺失", id)
		}
		children, e := queryIDs(ctx, tx, `SELECT id FROM hg_admin_menu WHERE pid=? FOR UPDATE`, id)
		if e != nil {
			return nil, nil, e
		}
		if missing && allowMissing {
			if len(children) != 0 {
				return nil, nil, fmt.Errorf("菜单 %d 已缺失但仍包含子菜单", id)
			}
			grants, grantErr := queryIDs(ctx, tx, `SELECT role_id FROM hg_admin_role_menu WHERE menu_id=? ORDER BY role_id FOR UPDATE`, id)
			if grantErr != nil {
				return nil, nil, grantErr
			}
			roles = append(roles, grants)
			total += len(grants)
			continue
		}
		if e != nil {
			return nil, nil, e
		}
		for _, child := range children {
			if owned[child] == "" {
				return nil, nil, fmt.Errorf("菜单 %d 包含其他来源的子菜单", id)
			}
		}
		grants, e := queryIDs(ctx, tx, `SELECT role_id FROM hg_admin_role_menu WHERE menu_id=? ORDER BY role_id FOR UPDATE`, id)
		if e != nil {
			return nil, nil, e
		}
		if deleted && len(grants) > 0 {
			return nil, nil, errors.New("仍有角色授权关联原菜单")
		}
		roles = append(roles, grants)
		total += len(grants)
		if !deleted {
			plan.Items = append(plan.Items, fmt.Sprintf("菜单 %s (#%d)", title, id))
		}
	}
	if !deleted {
		plan.Items = append(plan.Items, fmt.Sprintf("关联角色授权 %d 条", total))
	}
	return ids, roles, nil
}
