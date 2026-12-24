package order_test

import (
	"context"
	"fmt"
	"testing"
	apporder "xiaoheiplay/internal/app/order"
	s "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

type pendingResize struct {
	testutil.FakeAutomationClient
	submits int
	state   string
}

func (p *pendingResize) ElasticUpdate(ctx context.Context, req s.AutomationElasticUpdateRequest) error {
	p.submits++
	if p.state == "timeout" {
		return context.DeadlineExceeded
	}
	s.RecordReceipt(ctx, "991", "pending")
	return nil
}
func (p *pendingResize) QueryTask(_ context.Context, host int64, id string) (s.TaskReceipt, error) {
	if host != 123 || id != "991" {
		panic("unexpected query")
	}
	return s.TaskReceipt{ID: id, Status: p.state}, nil
}
func TestVerifyBeforeResizeRefund(t *testing.T) {
	for _, state := range []string{"pending", "timeout", "failed", "lost"} {
		t.Run(state, func(t *testing.T) {
			db, r := testutil.NewTestDB(t, false)
			ctx := context.Background()
			seed := testutil.SeedCatalog(t, r)
			u := testutil.CreateUser(t, r, "verify", "verify@example.com", "secret")
			inst := domain.VPSInstance{UserID: u.ID, Name: "v", AutomationInstanceID: "123", PackageID: seed.Package.ID, CPU: 4, Status: domain.VPSStatusRunning}
			if err := r.CreateInstance(ctx, &inst); err != nil {
				t.Fatal(err)
			}
			o := domain.Order{UserID: u.ID, OrderNo: "resize", Currency: "CNY", Status: domain.OrderStatusApproved}
			if err := r.CreateOrder(ctx, &o); err != nil {
				t.Fatal(err)
			}
			item := domain.OrderItem{OrderID: o.ID, Action: "resize", Status: domain.OrderItemStatusApproved, SpecJSON: fmt.Sprintf(`{"vps_id":%d,"target_cpu":2,"target_mem_gb":4,"target_disk_gb":40,"target_bw_mbps":10,"refund_amount":123,"refund_to_wallet":true}`, inst.ID)}
			if err := r.CreateOrderItems(ctx, []domain.OrderItem{item}); err != nil {
				t.Fatal(err)
			}
			items, _ := r.ListOrderItems(ctx, o.ID)
			task := domain.ResizeTask{OrderID: o.ID, OrderItemID: items[0].ID, VPSID: inst.ID, Status: domain.ResizeTaskStatusPending}
			if err := r.CreateResizeTask(ctx, &task); err != nil {
				t.Fatal(err)
			}
			c := &pendingResize{state: state}
			c.HostInfo = map[int64]s.AutomationHostInfo{123: {HostID: 123, State: 2, CPU: 4, MemoryGB: 4, DiskGB: 40, Bandwidth: 10}}
			var client s.AutomationClient = c
			if state == "lost" {
				c.HostInfo[123] = s.AutomationHostInfo{HostID: 123, State: 3, CPU: 2, MemoryGB: 4, DiskGB: 40, Bandwidth: 10}
				client = &lostResize{pendingResize: c}
			}
			svc := apporder.NewService(r, r, r, r, r, r, r, r, r, nil, &testutil.FakeAutomationResolver{Client: client}, nil, r, r, nil, r, r, r, r, nil, nil)
			check := func() {
				t.Helper()
				if _, err := db.Exec("update resize_tasks set next_check_at=NULL"); err != nil {
					t.Fatal(err)
				}
				_ = svc.ProcessResizeTasks(ctx, 10)
			}
			check()
			mid, _ := r.GetResizeTask(ctx, task.ID)
			if mid.Status != "verifying" {
				t.Fatalf("must wait: %+v", mid)
			}
			if paid, _ := r.HasWalletTransaction(ctx, u.ID, "resize_refund", o.ID); paid {
				t.Fatal("early credit")
			}
			if state != "failed" {
				c.state = "succeeded"
			}
			check()
			if paid, _ := r.HasWalletTransaction(ctx, u.ID, "resize_refund", o.ID); paid {
				t.Fatal("mismatched config credited")
			}
			c.HostInfo[123] = s.AutomationHostInfo{HostID: 123, State: 2, CPU: 2, MemoryGB: 4, DiskGB: 40, Bandwidth: 10}
			check()
			check()
			got, _ := r.GetResizeTask(ctx, task.ID)
			if state == "lost" && (got.Controller != "lightboat/default" || got.UpstreamTaskID != "991" || got.RequestID == "") {
				t.Fatalf("lost identity: %+v", got)
			}
			if c.submits != 1 {
				t.Fatalf("duplicate submissions: %d", c.submits)
			}
			w, _ := r.GetWallet(ctx, u.ID)
			if state == "failed" {
				if got.Status != "failed" || w.Balance != 0 {
					t.Fatalf("failed task credited %+v", got)
				}
			} else if got.Status != "done" || w.Balance != 123 {
				t.Fatalf("task=%+v balance=%d", got, w.Balance)
			}
		})
	}
}

type lostResize struct {
	*pendingResize
	request string
	queries int
}

func (l *lostResize) ControllerID() string { return "lightboat/default" }
func (l *lostResize) ElasticUpdate(ctx context.Context, _ s.AutomationElasticUpdateRequest) error {
	l.submits++
	l.request = s.RequestID(ctx)
	return context.DeadlineExceeded
}
func (l *lostResize) LookupTask(_ context.Context, host int64, id, request string) (s.TaskReceipt, error) {
	if host != 123 || request == "" || request != l.request || l.queries == 0 && id != "" || l.queries > 0 && id != "991" {
		return s.TaskReceipt{}, fmt.Errorf("wrong task identity")
	}
	l.queries++
	r := s.TaskReceipt{ID: "991", HostID: 123, Status: "succeeded", Action: "elastic_update"}
	if l.queries == 1 {
		return r, r.DecodeActual(`{"source":"controller","cpu":4,"memory_mb":4096,"hard_disks":40,"bandwidth":10}`)
	}
	return r, r.DecodeActual(`{"source":"controller","cpu":2,"memory_mb":4096,"hard_disks":40,"bandwidth":10}`)
}
