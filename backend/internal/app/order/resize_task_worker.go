package order

import (
	"context"
	"errors"
	"time"
	scheduling "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

func (s *OrderService) ProcessResizeTasks(ctx context.Context, limit int) error {
	if s.resizeTasks == nil {
		return ErrInvalidInput
	}
	if limit <= 0 {
		limit = 20
	}
	tasks, err := s.resizeTasks.ListDueResizeTasks(ctx, limit)
	if err != nil {
		return err
	}
	var firstErr error
	for _, task := range tasks {
		if err := s.executeResizeTask(ctx, task); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// verifyResize never writes to the provider during reconciliation.
func (s *OrderService) verifyResize(ctx context.Context, t *domain.ResizeTask, cli AutomationClient, req AutomationElasticUpdateRequest, submit bool) error {
	var receipt scheduling.TaskReceipt
	if t != nil {
		if t.Controller != "" && t.Controller != scheduling.Controller(cli) {
			return ErrProvisioning
		}
		ctx = scheduling.WithRequest(ctx, t.RequestID)
	}
	if submit {
		call, received := scheduling.CaptureReceipt(ctx)
		err := cli.ElasticUpdate(call, req)
		receipt = *received
		if t != nil {
			t.UpstreamTaskID = receipt.ID
			if err == nil && receipt.ID != "" {
				return ErrProvisioning
			}
		}
		if err != nil {
			if scheduling.UncertainDelivery(err) {
				return ErrProvisioning
			}
			return err
		}
	} else if t != nil {
		receipt.ID = t.UpstreamTaskID
	}
	if t != nil && (!submit || receipt.ID != "") {
		receipt.RequestID = t.RequestID
		receipt.Controller = t.Controller
		receipt.Action = "elastic_update"
	}
	result, err := scheduling.ResolveTask(ctx, cli, req.HostID, receipt)
	if t != nil && result.ID != "" {
		t.UpstreamTaskID = result.ID
	}
	state := result.Status
	if err != nil {
		return ErrProvisioning
	}
	switch state {
	case "failed":
		if t != nil {
			t.LastError = scheduling.SafeFailure(result.FailureReason)
		}
		return domain.ErrAutomationTaskFailed
	case "", "succeeded":
	default:
		return ErrProvisioning
	}
	if a := result.Actual; a != nil && a.Source == "controller" && !a.Matches(req) {
		return ErrProvisioning
	}
	h, err := cli.GetHostInfo(ctx, req.HostID)
	if err != nil || h.HostID != req.HostID || !isReadyState(h.State) || h.CPU != *req.CPU || h.MemoryGB != *req.MemoryGB || h.DiskGB != *req.DiskGB || h.Bandwidth != scheduling.EffectiveBandwidth(req.ProviderValuesJSON, *req.Bandwidth) {
		return ErrProvisioning
	}
	return nil
}

func (s *OrderService) executeResizeTask(ctx context.Context, t domain.ResizeTask) error {
	if s.resizeTasks == nil || s.items == nil || s.vps == nil || s.automation == nil || s.catalog == nil {
		return ErrInvalidInput
	}
	submit := t.Status == domain.ResizeTaskStatusPending && t.StartedAt == nil
	item, err := s.items.GetOrderItem(ctx, t.OrderItemID)
	if err != nil {
		return err
	}
	inst, err := s.vps.GetInstance(ctx, t.VPSID)
	if err != nil {
		return err
	}
	order, err := s.orders.GetOrder(ctx, t.OrderID)
	if err != nil {
		return err
	}
	if submit {
		t.HostID = parseHostID(inst.AutomationInstanceID)
		cli, e := s.client(ctx, inst.GoodsTypeID)
		if e != nil {
			return e
		}
		t.Controller = scheduling.Controller(cli)
		t.RequestID = scheduling.NewRequestID()
	}
	if claim, ok := s.resizeTasks.(interface {
		ClaimResizeTask(context.Context, *domain.ResizeTask) (bool, error)
	}); ok {
		won, err := claim.ClaimResizeTask(ctx, &t)
		if err != nil || !won {
			return err
		}
	} else {
		now := time.Now()
		t.StartedAt = &now
		t.Status = domain.ResizeTaskStatusRunning
		t.Attempts++
		if err := s.resizeTasks.UpdateResizeTask(ctx, t); err != nil {
			return err
		}
	}
	// A cancelled request may already have reached the controller.
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
	defer cancel()
	if inst.UserID != order.UserID || item.OrderID != order.ID || item.Action != "resize" || t.HostID <= 0 || parseHostID(inst.AutomationInstanceID) != t.HostID || order.Status == domain.OrderStatusCanceled || order.Status == domain.OrderStatusRejected {
		t.Status = domain.ResizeTaskStatusUnknown
		t.LastError = "订单或实例绑定已变化，请人工核对"
		return s.resizeTasks.UpdateResizeTask(save, t)
	}
	if err := s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusProvisioning); err != nil {
		return err
	}
	err = s.handleResize(ctx, item, &t, submit)
	now := time.Now()
	if errors.Is(err, ErrProvisioning) || (!submit && err != nil && !errors.Is(err, domain.ErrAutomationTaskFailed)) {
		next := now.Add(15 * time.Second)
		t.NextCheckAt = &next
		t.Status = domain.ResizeTaskStatusVerifying
		t.LastError = "等待上游结果、目标配置或结算确认"
		if t.Attempts >= 30 {
			t.Status = domain.ResizeTaskStatusUnknown
			t.NextCheckAt = nil
			t.LastError = "多次核对未确认，请人工核对"
		}
		s.refreshOrderStatus(save, t.OrderID)
		return s.resizeTasks.UpdateResizeTask(save, t)
	}
	t.FinishedAt = &now
	t.NextCheckAt = nil
	t.Status = domain.ResizeTaskStatusDone
	if err == nil {
		t.LastError = ""
	}
	status := domain.OrderItemStatusActive
	event := "order.item.active"
	if err != nil {
		t.Status = domain.ResizeTaskStatusFailed
		if !errors.Is(err, domain.ErrAutomationTaskFailed) || t.LastError == "" {
			t.LastError = "变更未完成，请检查自动化日志"
		}
		status = domain.OrderItemStatusFailed
		event = "order.item.failed"
	}
	if e := s.items.UpdateOrderItemStatus(save, item.ID, status); e != nil {
		return e
	}
	s.refreshOrderStatus(save, t.OrderID)
	if e := s.resizeTasks.UpdateResizeTask(save, t); e != nil {
		return e
	}
	if s.events != nil {
		_, _ = s.events.Publish(save, t.OrderID, event, map[string]any{"item_id": item.ID, "reason": t.LastError})
	}
	return err
}
