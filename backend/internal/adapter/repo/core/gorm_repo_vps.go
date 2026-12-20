package repo

import (
	"context"
	"gorm.io/gorm"
	"time"
	"xiaoheiplay/internal/domain"
)

func (r *GormRepo) CreateInstance(ctx context.Context, inst *domain.VPSInstance) error {

	row := toVPSInstanceRow(*inst)
	if err := r.gdb.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}
	*inst = fromVPSInstanceRow(row)
	return nil

}

func (r *GormRepo) GetInstance(ctx context.Context, id int64) (domain.VPSInstance, error) {

	var row vpsInstanceRow
	if err := r.gdb.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		return domain.VPSInstance{}, r.ensure(err)
	}
	return fromVPSInstanceRow(row), nil

}

func (r *GormRepo) GetInstanceByOrderItem(ctx context.Context, orderItemID int64) (domain.VPSInstance, error) {

	var row vpsInstanceRow
	if err := r.gdb.WithContext(ctx).Where("order_item_id = ?", orderItemID).First(&row).Error; err != nil {
		return domain.VPSInstance{}, r.ensure(err)
	}
	return fromVPSInstanceRow(row), nil

}

func (r *GormRepo) ListInstancesByUser(ctx context.Context, userID int64) ([]domain.VPSInstance, error) {

	var rows []vpsInstanceRow
	if err := r.gdb.WithContext(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.VPSInstance, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromVPSInstanceRow(row))
	}
	return out, nil

}

func (r *GormRepo) ListInstances(ctx context.Context, limit, offset int) ([]domain.VPSInstance, int, error) {

	var total int64
	if err := r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []vpsInstanceRow
	if err := r.gdb.WithContext(ctx).Order("id DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]domain.VPSInstance, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromVPSInstanceRow(row))
	}
	return out, int(total), nil

}

// ListUpcomingReminders is separate from the overdue query used by lock and cleanup.
func (r *GormRepo) ListUpcomingReminders(ctx context.Context, now, before time.Time) ([]domain.VPSInstance, error) {
	var rows []vpsInstanceRow
	err := r.gdb.WithContext(ctx).Select("id", "user_id", "name", "expire_at").
		Where("expire_at > ? AND expire_at <= ?", now, before).
		Where("reminder_for IS NULL OR reminder_for <> expire_at").
		Order("expire_at ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	instances := make([]domain.VPSInstance, 0, len(rows))
	for _, row := range rows {
		instances = append(instances, fromVPSInstanceRow(row))
	}
	return instances, nil
}

// ClaimExpiryReminder rechecks ownership and expiry and reserves this cycle before
// SMTP. A concurrent run, a restart or an ambiguous SMTP timeout cannot resend it.
func (r *GormRepo) ClaimExpiryReminder(ctx context.Context, id, userID int64, expiry, now time.Time) (bool, error) {
	result := r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).
		Where("id = ? AND user_id = ? AND expire_at = ? AND expire_at > ?", id, userID, expiry, now).
		Where("reminder_for IS NULL OR reminder_for <> expire_at").
		UpdateColumn("reminder_for", gorm.Expr("expire_at"))
	return result.RowsAffected == 1, result.Error
}

func (r *GormRepo) ListInstancesExpiring(ctx context.Context, before time.Time) ([]domain.VPSInstance, error) {

	var rows []vpsInstanceRow
	if err := r.gdb.WithContext(ctx).Where("expire_at IS NOT NULL AND expire_at <= ?", before).Order("expire_at ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.VPSInstance, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromVPSInstanceRow(row))
	}
	return out, nil

}

func (r *GormRepo) DeleteInstance(ctx context.Context, id int64) error {

	return r.gdb.WithContext(ctx).Delete(&vpsInstanceRow{}, id).Error

}

func (r *GormRepo) UpdateInstanceStatus(ctx context.Context, id int64, status domain.VPSStatus, automationState int) error {

	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&vpsInstanceRow{}).Where("id = ?", id).Updates(map[string]any{
			"status":           status,
			"automation_state": automationState,
			"updated_at":       time.Now(),
		}).Error; err != nil {
			return err
		}

		var inst vpsInstanceRow
		if err := tx.Where("id = ?", id).First(&inst).Error; err != nil {
			return err
		}
		orderItemID := inst.OrderItemID
		if orderItemID > 0 {
			switch {
			case isReadyVPSStatus(status):
				_ = tx.Model(&orderItemRow{}).
					Where("id = ? AND action = 'create' AND status IN ?", orderItemID, []string{string(domain.OrderItemStatusApproved), string(domain.OrderItemStatusProvisioning)}).
					Updates(map[string]any{"status": domain.OrderItemStatusActive, "updated_at": time.Now()}).Error
			case isFailedVPSStatus(status):
				_ = tx.Model(&orderItemRow{}).
					Where("id = ? AND action = 'create' AND status IN ?", orderItemID, []string{string(domain.OrderItemStatusApproved), string(domain.OrderItemStatusProvisioning)}).
					Updates(map[string]any{"status": domain.OrderItemStatusFailed, "updated_at": time.Now()}).Error
			}

			var item orderItemRow
			if err := tx.Where("id = ?", orderItemID).First(&item).Error; err == nil && item.OrderID > 0 {
				if err := recomputeOrderStatusByItemsGorm(ctx, tx, item.OrderID); err != nil {
					return err
				}
			}
		}
		return nil
	})

}

func (r *GormRepo) UpdateInstanceAdminStatus(ctx context.Context, id int64, status domain.VPSAdminStatus) error {

	return r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id = ?", id).Updates(map[string]any{
		"admin_status": status,
		"updated_at":   time.Now(),
	}).Error

}

func (r *GormRepo) UpdateInstanceExpireAt(ctx context.Context, id int64, expireAt time.Time) error {

	return r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id = ?", id).Updates(map[string]any{
		"expire_at":  expireAt,
		"updated_at": time.Now(),
	}).Error

}

func (r *GormRepo) UpdateInstancePanelCache(ctx context.Context, id int64, panelURL string) error {

	return r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id = ?", id).Updates(map[string]any{
		"panel_url_cache": panelURL,
		"updated_at":      time.Now(),
	}).Error

}

func (r *GormRepo) UpdateInstanceSpec(ctx context.Context, id int64, specJSON string) error {

	return r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id = ?", id).Updates(map[string]any{
		"spec_json":  specJSON,
		"updated_at": time.Now(),
	}).Error

}

func (r *GormRepo) UpdateInstanceAccessInfo(ctx context.Context, id int64, accessJSON string) error {

	return r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id = ?", id).Updates(map[string]any{
		"access_info_json": accessJSON,
		"updated_at":       time.Now(),
	}).Error

}

func (r *GormRepo) UpdateInstanceEmergencyRenewAt(ctx context.Context, id int64, at time.Time) error {

	return r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id = ?", id).Updates(map[string]any{
		"last_emergency_renew_at": at,
		"updated_at":              time.Now(),
	}).Error

}

func (r *GormRepo) UpdateInstanceLocal(ctx context.Context, inst domain.VPSInstance) error {

	return r.gdb.WithContext(ctx).Model(&vpsInstanceRow{}).Where("id = ?", inst.ID).Updates(map[string]any{
		"automation_instance_id": inst.AutomationInstanceID,
		"goods_type_id":          inst.GoodsTypeID,
		"name":                   inst.Name,
		"region":                 inst.Region,
		"region_id":              inst.RegionID,
		"line_id":                inst.LineID,
		"package_id":             inst.PackageID,
		"package_name":           inst.PackageName,
		"cpu":                    inst.CPU,
		"memory_gb":              inst.MemoryGB,
		"disk_gb":                inst.DiskGB,
		"bandwidth_mbps":         inst.BandwidthMB,
		"port_num":               inst.PortNum,
		"monthly_price":          inst.MonthlyPrice,
		"spec_json":              inst.SpecJSON,
		"system_id":              inst.SystemID,
		"status":                 inst.Status,
		"admin_status":           inst.AdminStatus,
		"panel_url_cache":        inst.PanelURLCache,
		"access_info_json":       inst.AccessInfoJSON,
		"updated_at":             time.Now(),
	}).Error

}

// SyncHostInfo fences stale refreshes after a rebind or a concurrent renewal.
func (r *GormRepo) SyncHostInfo(ctx context.Context, inst domain.VPSInstance) error {
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		fields := map[string]any{"port_num": inst.PortNum, "access_info_json": inst.AccessInfoJSON, "spec_json": inst.SpecJSON, "cpu": inst.CPU, "memory_gb": inst.MemoryGB, "disk_gb": inst.DiskGB, "bandwidth_mbps": inst.BandwidthMB, "updated_at": time.Now()}
		if inst.OrderItemID == 0 && inst.ExpireAt != nil {
			fields["expire_at"] = inst.ExpireAt
		}
		res := tx.Model(&vpsInstanceRow{}).Where("id=? AND automation_instance_id=? AND goods_type_id=? AND updated_at=?", inst.ID, inst.AutomationInstanceID, inst.GoodsTypeID, inst.UpdatedAt).Updates(fields)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return domain.ErrConflict
		}
		return NewGormRepo(tx).UpdateInstanceStatus(ctx, inst.ID, inst.Status, inst.AutomationState)
	})
}
