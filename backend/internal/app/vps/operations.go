package vps

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

func (s *Service) ListAutomationTasks(ctx context.Context, f domain.TaskFilter) ([]domain.AutomationTask, int, error) {
	r, ok := s.vps.(ports.AutomationTaskRepository)
	if !ok {
		return nil, 0, shared.ErrNotSupported
	}
	return r.ListAutomationTasks(ctx, f)
}
func (s *Service) RecheckAutomationTask(ctx context.Context, kind string, id int64) error {
	r, ok := s.vps.(ports.AutomationTaskRepository)
	if !ok {
		return shared.ErrNotSupported
	}
	return r.RecheckAutomationTask(ctx, kind, id)
}

// Renew records any auto-unlock receipt independently from the absolute expiry.
// Only legacy synchronous renewals need a separate unlock call.
func Renew(ctx context.Context, repo ports.VPSRepository, cli AutomationClient, inst domain.VPSInstance, next time.Time, unlock bool) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	done, err := submitOperation(ctx, repo, cli, inst, "renew", "", func(call context.Context) error { return cli.RenewHost(call, hostID, next) }, func(save context.Context, _ bool) error {
		// Persist the accepted expiry before releasing the shared renewal/deletion lease.
		return repo.UpdateInstanceExpireAt(save, inst.ID, next)
	})
	if err == nil && done && unlock {
		// Renewal must not clear a separate administrator restriction.
		inst.AdminStatus = ""
		_, _ = SubmitOperation(ctx, repo, cli, inst, "unlock", nil, func(call context.Context) error { return cli.UnlockHost(call, hostID) })
	}
	return err
}

// SubmitOperation records the intent before making the single mutating call.
// A stale running record is only ever read back, never resubmitted.
func SubmitOperation(ctx context.Context, repo ports.VPSRepository, c AutomationClient, i domain.VPSInstance, action string, target *shared.AutomationElasticUpdateRequest, submit func(context.Context) error) (bool, error) {
	var data string
	if target != nil {
		data = mustJSON(target)
	}
	return submitOperation(ctx, repo, c, i, action, data, submit, nil)
}

func submitOperation(ctx context.Context, repo ports.VPSRepository, c AutomationClient, i domain.VPSInstance, action, data string, submit func(context.Context) error, finish func(context.Context, bool) error) (bool, error) {
	r, ok := repo.(ports.AutomationTaskRepository)
	if !ok {
		err := submit(ctx)
		if err == nil && finish != nil {
			err = finish(ctx, true)
		}
		return true, err
	}
	due := time.Now().Add(2 * time.Minute)
	t := domain.InstanceOperation{AutomationTask: domain.AutomationTask{RequestID: shared.NewRequestID(), Controller: shared.Controller(c), Kind: "operation", UserID: i.UserID, VPSID: i.ID, Action: action, Status: "running"}, HostID: parseHostID(i.AutomationInstanceID), GoodsTypeID: i.GoodsTypeID, NextCheckAt: &due}
	if action == "unlock" && i.AdminStatus != "" && i.AdminStatus != domain.VPSAdminStatusNormal {
		t.TargetJSON = mustJSON(i.AdminStatus)
	}
	if data != "" {
		t.TargetJSON = data
	}
	if err := r.BeginOperation(ctx, &t); err != nil {
		return false, err
	}
	if action == "renew" || action == "delete" {
		// The expiry scan may be stale even when the earlier renewal already released its lease.
		fresh, e := repo.GetInstance(ctx, i.ID)
		if e != nil || fresh.UserID != i.UserID || fresh.GoodsTypeID != i.GoodsTypeID || fresh.AutomationInstanceID != i.AutomationInstanceID ||
			(i.ExpireAt == nil) != (fresh.ExpireAt == nil) || (i.ExpireAt != nil && !i.ExpireAt.Equal(*fresh.ExpireAt)) {
			t.Status = "failed"
			t.LastError = "实例绑定或到期时间已变化，未提交"
			t.NextCheckAt = nil
			if err := r.SaveOperation(ctx, t); err != nil {
				return false, err
			}
			if e != nil {
				return false, e
			}
			return false, domain.ErrConflict
		}
	}
	call, receipt := shared.CaptureReceipt(shared.WithRequest(ctx, t.RequestID))
	err := submit(call)
	t.UpstreamTaskID = receipt.ID
	t.NextCheckAt = nil
	switch {
	case receipt.ID != "":
		wait(&t, "正在核对上游任务")
		if receipt.Status == "failed" && action != "renew" {
			err = domain.ErrAutomationTaskFailed
		}
	case receipt.Status == "failed":
		err = domain.ErrAutomationTaskFailed
		t.Status = "failed"
		t.LastError = "上游执行失败"
	case shared.UncertainDelivery(err):
		wait(&t, "请求结果未确认，正在核对")
	case err != nil:
		t.Status = "failed"
		t.LastError = "提交失败，请检查自动化日志"
	case action == "resize" && data != "" || (receipt.Status != "succeeded" && receipt.Status != ""):
		wait(&t, "已受理，正在核对执行结果")
	default:
		t.Status = "done"
	}
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err == nil && finish != nil {
		if e := finish(save, t.Status == "done"); e != nil {
			err = e
			t.NextCheckAt = nil
			t.Status = "unknown"
			t.LastError = "上游已受理，本地写入失败，请人工核对"
			if errors.Is(e, domain.ErrDeleteRefund) {
				t.Status = "failed"
				t.LastError = e.Error()
			}
		}
	}
	if e := r.SaveOperation(save, t); e != nil {
		return false, e
	}
	return t.Status == "done", err
}

func (s *Service) submit(ctx context.Context, c AutomationClient, i domain.VPSInstance, action string, call func(context.Context) error) error {
	_, err := SubmitOperation(ctx, s.vps, c, i, action, nil, call)
	return err
}
func (s *Service) ProcessAutomationTasks(ctx context.Context, limit int) error {
	r, ok := s.vps.(ports.AutomationTaskRepository)
	if !ok {
		return shared.ErrNotSupported
	}
	tasks, err := r.DueOperations(ctx, limit)
	if err != nil {
		return err
	}
	var first error
	for _, t := range tasks {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		t.Attempts++
		t.Status = "verifying"
		t.LastError = "正在核对执行结果"
		t.NextCheckAt = nil
		s.checkOperation(ctx, &t)
		if t.Status == "verifying" {
			if t.Attempts >= 30 {
				t.Status = "unknown"
				t.LastError = "多次核对未确认，请人工核对"
			} else {
				wait(&t, t.LastError)
			}
		}
		if e := r.SaveOperation(ctx, t); e != nil && first == nil {
			first = e
		}
	}
	return first
}
func wait(t *domain.InstanceOperation, reason string) {
	due := time.Now().Add(15 * time.Second)
	t.Status = "verifying"
	t.LastError = reason
	t.NextCheckAt = &due
}

func (s *Service) checkOperation(ctx context.Context, t *domain.InstanceOperation) {
	i, e := s.vps.GetInstance(ctx, t.VPSID)
	if e != nil {
		return
	}
	if i.UserID != t.UserID || i.GoodsTypeID != t.GoodsTypeID || t.HostID <= 0 || parseHostID(i.AutomationInstanceID) != t.HostID {
		t.Status = "unknown"
		t.LastError = "实例绑定已变化，请人工核对"
		return
	}
	c, e := s.client(ctx, i.GoodsTypeID)
	if e != nil {
		return
	}
	expected := map[string]string{
		"create": "create_host", "reinstall": "reset_os", "resize": "elastic_update",
		"create_snapshot": "snapshot_add", "restore_snapshot": "snapshot_restore", "delete_snapshot": "snapshot_del",
		"create_backup": "backups_add", "restore_backup": "backups_restore", "delete_backup": "backups_del",
		"add_port": "add_port_host", "delete_port": "remove_port_host",
		"add_rule": "security_acl_add", "delete_rule": "security_acl_del",
	}[t.Action]
	if expected == "" {
		expected = t.Action
	}
	receipt := shared.TaskReceipt{ID: t.UpstreamTaskID, Controller: t.Controller, RequestID: t.RequestID, Action: expected}
	if t.Action == "create" && receipt.ID == "" {
		receipt.RequestID = ""
	}
	result, e := shared.ResolveTask(ctx, c, t.HostID, receipt)
	if result.ID != "" {
		t.UpstreamTaskID = result.ID
	}
	state := result.Status
	if e != nil {
		return
	}
	switch state {
	case "failed":
		t.Status = "failed"
		t.LastError = shared.SafeFailure(result.FailureReason)
		return
	case "", "succeeded":
	default:
		return
	}
	switch t.Action {
	case "start", "shutdown", "resize", "create", "delete", "reinstall", "unlock", "reset_password":
		if t.Action == "delete" {
			if state != "succeeded" || !result.Deleted {
				return
			}
			var admin *AdminDeletion
			if t.TargetJSON != "" {
				if json.Unmarshal([]byte(t.TargetJSON), &admin) != nil || admin == nil || admin.AdminID <= 0 || s.refunder == nil {
					t.Status = "unknown"
					t.LastError = "管理员销毁记录需人工核对"
					return
				}
			}
			if err := finishDeletion(ctx, s.vps, i, admin, s.refunder); err != nil {
				if errors.Is(err, domain.ErrDeleteRefund) {
					t.Status = "failed"
					t.LastError = err.Error()
				}
				return
			}
			break
		}
		h, e := c.GetHostInfo(ctx, t.HostID)
		if e != nil || h.HostID != t.HostID {
			return
		}
		switch t.Action {
		case "unlock":
			if state != "succeeded" || h.State != 2 && h.State != 3 {
				return
			}
			if t.TargetJSON != "" && i.AdminStatus != domain.VPSAdminStatusNormal {
				if t.TargetJSON != mustJSON(i.AdminStatus) || i.UpdatedAt.After(t.CreatedAt) {
					t.Status = "unknown"
					t.LastError = "实例已更新，请人工核对管理状态"
					return
				}
				unlocker, ok := s.vps.(interface {
					ConfirmAdminUnlock(context.Context, domain.VPSInstance) error
				})
				if !ok || unlocker.ConfirmAdminUnlock(ctx, i) != nil {
					return
				}
				t.Status = "done"
				t.LastError = ""
				return
			}
		case "reset_password":
			if state != "succeeded" {
				return
			}
		case "start":
			if h.State != 2 {
				return
			}
		case "shutdown":
			if h.State != 3 {
				return
			}
		case "resize":
			var target shared.AutomationElasticUpdateRequest
			if json.Unmarshal([]byte(t.TargetJSON), &target) != nil || target.HostID != h.HostID {
				return
			}
			if a := result.Actual; a != nil && a.Source == "controller" && !a.Matches(target) {
				return
			}
			if target.CPU != nil && h.CPU != *target.CPU || target.MemoryGB != nil && h.MemoryGB != *target.MemoryGB || target.DiskGB != nil && h.DiskGB != *target.DiskGB || target.Bandwidth != nil && h.Bandwidth != shared.EffectiveBandwidth(target.ProviderValuesJSON, *target.Bandwidth) {
				return
			}
			if target.PortNum != nil && *target.PortNum != i.PortNum {
				if state != "succeeded" {
					t.Status = "unknown"
					t.LastError = "主机信息不含端口配额，请人工核对"
					return
				}
				i.PortNum = *target.PortNum
			}
			if target.NextValuesJSON != "" {
				i.SpecJSON = shared.SetSnapshot(i.SpecJSON, shared.Values(target.NextValuesJSON))
				if s.vps.UpdateInstanceSpec(ctx, i.ID, i.SpecJSON) != nil {
					return
				}
			}
		case "create", "reinstall":
			if h.State == 11 || h.State == 5 {
				t.Status = "failed"
				t.LastError = "上游执行失败"
				_ = ApplyHostInfo(ctx, s.vps, i, h)
				return
			}
			if h.State != 2 && h.State != 3 {
				return
			}
			if t.Action == "create" && h.RemoteIP == "" {
				t.LastError = "等待分配远程地址"
				return
			}
			if t.Action == "reinstall" && state != "succeeded" {
				t.Status = "unknown"
				t.LastError = "无法确认重装结果，请核对上游任务"
				return
			}
		}
		if ApplyHostInfo(ctx, s.vps, i, h) != nil {
			return
		}
	default:
		// A ready snapshot or a running VM does not prove a restore or reboot succeeded.
		if state != "succeeded" {
			t.Status = "unknown"
			t.LastError = "缺少可查询的任务结果，请核对上游记录"
			return
		}
	}
	t.Status = "done"
	t.LastError = ""
}

// TrackCreation follows an already accepted, manually created host without storing its credentials.
func TrackCreation(ctx context.Context, repo ports.VPSRepository, i domain.VPSInstance, receipt shared.TaskReceipt) error {
	r, ok := repo.(ports.AutomationTaskRepository)
	if !ok {
		return nil
	}
	t := domain.InstanceOperation{AutomationTask: domain.AutomationTask{Kind: "operation", UserID: i.UserID, VPSID: i.ID, Action: "create", RequestID: receipt.RequestID, Controller: receipt.Controller, UpstreamTaskID: receipt.ID}, HostID: parseHostID(i.AutomationInstanceID), GoodsTypeID: i.GoodsTypeID}
	wait(&t, "等待开通和远程地址")
	return r.BeginOperation(ctx, &t)
}
