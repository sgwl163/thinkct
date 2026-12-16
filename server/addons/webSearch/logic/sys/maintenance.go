package sys

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RunIndexMaintenance removes documents belonging to disabled/deleted sites and retries tombstones.
func RunIndexMaintenance(ctx context.Context) error {
	var rows []struct {
		ID int64 `orm:"id"`
	}
	if err := g.DB().Model(documentTable).As("d").LeftJoin(siteTable+" s", "s.id=d.site_id").Where("(s.id IS NULL OR s.status <> ? OR s.deleted_at IS NOT NULL) OR d.status = ?", 1, 3).Fields("d.id").Limit(100).Scan(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := g.DB().Model(documentContentTable).Ctx(ctx).Where("document_id", row.ID).Delete(); err != nil {
			return err
		}
		if _, err := g.DB().Model(documentImageTable).Ctx(ctx).Where("document_id", row.ID).Delete(); err != nil {
			return err
		}
		if _, err := g.DB().Model(documentTable).Ctx(ctx).Where("id", row.ID).Delete(); err != nil {
			return err
		}
	}
	return nil
}

// ReconcileJobLeases returns interrupted claims to the retry queue on each maintenance pass.
func ReconcileJobLeases(ctx context.Context) error {
	now := time.Now()
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var expired []struct {
			ID       int64 `orm:"id"`
			JobID    int64 `orm:"job_id"`
			Attempts int   `orm:"attempts"`
		}
		if err := tx.Model(frontierTable).Ctx(ctx).Where("status", frontierLeased).Where("lease_until < ?", now).OrderAsc("id").LockUpdate().Limit(100).Scan(&expired); err != nil {
			return err
		}
		for _, item := range expired {
			status := frontierRetry
			message := "worker lease expired"
			if item.Attempts >= maxAttempts {
				status = frontierExcluded
				message = "多次 worker lease 过期，停止自动重试"
			}
			res, err := tx.Model(frontierTable).Ctx(ctx).Where("id", item.ID).Where("status", frontierLeased).Where("lease_until < ?", now).Data(g.Map{"status": status, "lease_owner": "", "lease_until": nil, "next_attempt_at": now, "last_error": message}).Update()
			if err != nil {
				return err
			}
			affected, err := res.RowsAffected()
			if err != nil || affected == 0 {
				continue
			}
			if status == frontierExcluded {
				if _, err = tx.Model(jobTable).Ctx(ctx).Where("id", item.JobID).Data(g.Map{"processed_count": gdb.Raw("processed_count + 1"), "failed_count": gdb.Raw("failed_count + 1")}).Update(); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("reconcile expired leases: %w", err)
	}
	return nil
}
