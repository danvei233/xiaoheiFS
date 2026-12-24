package repo

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"time"
	"xiaoheiplay/internal/domain"
)

type operationRow struct {
	domain.InstanceOperation `gorm:"embedded"`
	ActiveKey                *string `gorm:"size:100;uniqueIndex"`
}

func (operationRow) TableName() string { return "automation_tasks" }
func (r *GormRepo) BeginOperation(ctx context.Context, t *domain.InstanceOperation) error {
	key := operationKey(*t)
	if t.Action == "renew" || t.Action == "delete" {
		// Honor receipts persisted before delete and renew shared an active key.
		var count int64
		if err := r.gdb.WithContext(ctx).Model(&operationRow{}).Where("active_key IN ?", []string{fmt.Sprintf("%d/renew", t.VPSID), fmt.Sprintf("%d/delete", t.VPSID)}).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return domain.ErrConflict
		}
	}
	row := operationRow{InstanceOperation: *t, ActiveKey: &key}
	if err := r.gdb.WithContext(ctx).Create(&row).Error; err != nil {
		var count int64
		if r.gdb.WithContext(ctx).Model(&operationRow{}).Where("active_key = ?", key).Count(&count).Error == nil && count > 0 {
			return domain.ErrConflict
		}
		return err
	}
	*t = row.InstanceOperation
	return nil
}
func operationKey(t domain.InstanceOperation) string {
	if t.Action == "renew" || t.Action == "delete" {
		return fmt.Sprintf("%d/expiry", t.VPSID)
	}
	return fmt.Sprintf("%d/%s", t.VPSID, t.Action)
}
func (r *GormRepo) SaveOperation(ctx context.Context, t domain.InstanceOperation) error {
	vals := map[string]any{"status": t.Status, "last_error": t.LastError, "upstream_task_id": t.UpstreamTaskID, "attempts": t.Attempts, "next_check_at": t.NextCheckAt, "updated_at": time.Now()}
	if t.Status == "done" || t.Status == "failed" {
		vals["active_key"] = nil
	}
	q := r.gdb.WithContext(ctx).Model(&operationRow{}).Where("id = ? AND status IN ? AND attempts = ?", t.ID, []string{"running", "verifying"}, max(t.Attempts-1, 0)).Updates(vals)
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (r *GormRepo) DueOperations(ctx context.Context, limit int) ([]domain.InstanceOperation, error) {
	var rows []operationRow
	err := r.gdb.WithContext(ctx).Where("status IN ? AND next_check_at <= ?", []string{"running", "verifying"}, time.Now()).Order("next_check_at ASC").Limit(limit).Find(&rows).Error
	out := make([]domain.InstanceOperation, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.InstanceOperation)
	}
	return out, err
}
func (r *GormRepo) RecheckAutomationTask(ctx context.Context, kind string, id int64) error {
	db := r.gdb.WithContext(ctx)
	var q *gorm.DB
	switch kind {
	case "operation":
		q = db.Model(&operationRow{})
	case "resize":
		q = db.Model(&resizeTaskRow{}).Where("started_at IS NOT NULL AND host_id > 0")
	case "provision":
		q = db.Model(&provisionJobRow{}).Where("id = ? AND (host_id > 0 OR request_id <> '') AND status IN ?", id, []string{"pending", "retry", "unknown"}).Updates(map[string]any{"next_run_at": time.Now(), "status": "retry", "last_error": "manual_check"})
	default:
		return domain.ErrInvalidInput
	}
	if kind != "provision" {
		q = q.Where("id = ? AND status IN ?", id, []string{"verifying", "unknown"}).Updates(map[string]any{"next_check_at": time.Now(), "status": "verifying"})
	}
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected != 1 {
		return domain.ErrConflict
	}
	return nil
}

// Project only public fields. Plugin errors and provisioning payloads may contain secrets.
func (r *GormRepo) ListAutomationTasks(ctx context.Context, f domain.TaskFilter) ([]domain.AutomationTask, int, error) {
	db := r.gdb.WithContext(ctx)
	op := db.Table("automation_tasks").Select("id, kind, user_id, vps_id, order_id, action, status, request_id, controller, upstream_task_id, last_error, attempts, created_at, updated_at")
	resize := db.Table("resize_tasks AS t").Joins("JOIN orders AS o ON o.id=t.order_id").Select("t.id, 'resize', o.user_id, t.vps_id, t.order_id, 'resize', t.status, t.request_id, t.controller, t.upstream_task_id, t.last_error, t.attempts, t.created_at, t.updated_at")
	provision := db.Table("provision_jobs AS t").Joins("JOIN orders AS o ON o.id=t.order_id LEFT JOIN vps_instances AS v ON v.order_item_id=t.order_item_id AND v.user_id=o.user_id").Select(`t.id, 'provision', o.user_id, COALESCE(v.id,0), t.order_id, 'create',
 CASE WHEN t.status='retry' THEN 'verifying' WHEN t.status='done' AND t.last_error='timeout' THEN 'unknown' WHEN t.status='done' AND t.last_error<>'' THEN 'failed' ELSE t.status END,
 t.request_id,t.controller,t.upstream_task_id, CASE WHEN t.status='unknown' OR t.last_error='timeout' THEN '开通结果待核实' WHEN t.status='done' AND t.last_error<>'' THEN '开通未完成，请检查自动化日志' ELSE '' END, t.attempts,t.created_at,t.updated_at`)
	q := db.Table("(? UNION ALL ? UNION ALL ?) AS tasks", op, resize, provision)
	if f.UserID > 0 {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.VPSID > 0 {
		q = q.Where("vps_id = ?", f.VPSID)
	}
	if f.OrderID > 0 {
		q = q.Where("order_id = ?", f.OrderID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Kind != "" {
		q = q.Where("kind = ?", f.Kind)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 20
	}
	rows := []domain.AutomationTask{}
	err := q.Order("created_at DESC, kind, id DESC").Offset(f.Offset).Limit(f.Limit).Scan(&rows).Error
	return rows, int(total), err
}

func (r *GormRepo) DeleteBoundInstance(ctx context.Context, i domain.VPSInstance) error {
	q := r.gdb.WithContext(ctx).Where("id=? AND user_id=? AND goods_type_id=? AND automation_instance_id=? AND updated_at=?", i.ID, i.UserID, i.GoodsTypeID, i.AutomationInstanceID, i.UpdatedAt).Delete(&vpsInstanceRow{})
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (r *GormRepo) HasOpenProvision(ctx context.Context, id int64) (bool, error) {
	var n int64
	e := r.gdb.WithContext(ctx).Model(&provisionJobRow{}).Where("order_item_id=? AND status<>?", id, "done").Count(&n).Error
	return n > 0, e
}

func (r *GormRepo) SaveVerifiedResize(ctx context.Context, i domain.VPSInstance) error {
	q := r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id=? AND user_id=? AND automation_instance_id=? AND goods_type_id=? AND updated_at=?", i.ID, i.UserID, i.AutomationInstanceID, i.GoodsTypeID, i.UpdatedAt).Updates(map[string]any{
		"cpu": i.CPU, "memory_gb": i.MemoryGB, "disk_gb": i.DiskGB, "bandwidth_mbps": i.BandwidthMB, "port_num": i.PortNum, "package_id": i.PackageID, "package_name": i.PackageName, "spec_json": i.SpecJSON, "monthly_price": i.MonthlyPrice, "updated_at": time.Now(),
	})
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (r *GormRepo) ConfirmAdminUnlock(ctx context.Context, i domain.VPSInstance) error {
	q := r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id=? AND user_id=? AND goods_type_id=? AND automation_instance_id=? AND admin_status=? AND updated_at=?", i.ID, i.UserID, i.GoodsTypeID, i.AutomationInstanceID, i.AdminStatus, i.UpdatedAt).Updates(map[string]any{"admin_status": domain.VPSAdminStatusNormal, "updated_at": time.Now()})
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected != 1 {
		return domain.ErrConflict
	}
	return nil
}
