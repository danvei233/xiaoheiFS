package order_test

import (
	"context"
	"testing"
	"time"
	apporder "xiaoheiplay/internal/app/order"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestOrderService_ApproveProvisionCreatesVPS(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	seed := testutil.SeedCatalog(t, repo)
	user := testutil.CreateUser(t, repo, "prov", "prov@example.com", "pass")

	order := domain.Order{UserID: user.ID, OrderNo: "ORD-PROV", Status: domain.OrderStatusPendingPayment, TotalAmount: 1000, Currency: "CNY"}
	if err := repo.CreateOrder(context.Background(), &order); err != nil {
		t.Fatalf("create order: %v", err)
	}
	item := domain.OrderItem{
		OrderID:   order.ID,
		PackageID: seed.Package.ID,
		SystemID:  seed.SystemImage.ID,
		Amount:    1000,
		Status:    domain.OrderItemStatusPendingPayment,
		Action:    "create",
		SpecJSON:  "{}",
	}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{item}); err != nil {
		t.Fatalf("create item: %v", err)
	}

	fakeAuto := &testutil.FakeAutomationClient{
		CreateHostResult: appshared.AutomationCreateHostResult{HostID: 1001},
		HostInfo: map[int64]appshared.AutomationHostInfo{
			1001: {HostID: 1001, HostName: "host", State: 2, RemoteIP: "1.1.1.1"},
		},
	}
	autoResolver := &testutil.FakeAutomationResolver{Client: fakeAuto}
	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, autoResolver, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)

	if err := svc.ApproveOrder(context.Background(), 1, order.ID); err != nil {
		t.Fatalf("approve order: %v", err)
	}

	var inst domain.VPSInstance
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		itemRow, err := repo.ListOrderItems(context.Background(), order.ID)
		if err == nil && len(itemRow) > 0 {
			inst, err = repo.GetInstanceByOrderItem(context.Background(), itemRow[0].ID)
			if err == nil && inst.ID > 0 {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	if inst.ID == 0 {
		t.Fatalf("expected vps instance created")
	}
}

func TestOrderService_ApproveProvisionFailure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status domain.OrderItemStatus
		task   string
	}{
		{"rejected", domain.ErrInvalidInput, domain.OrderItemStatusFailed, "failed"},
		{"unconfirmed", context.DeadlineExceeded, domain.OrderItemStatusProvisioning, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, repo := testutil.NewTestDB(t, false)
			seed := testutil.SeedCatalog(t, repo)
			user := testutil.CreateUser(t, repo, "prov2", "prov2@example.com", "pass")

			order := domain.Order{UserID: user.ID, OrderNo: "ORD-PROV-FAIL", Status: domain.OrderStatusPendingPayment, TotalAmount: 1000, Currency: "CNY"}
			if err := repo.CreateOrder(context.Background(), &order); err != nil {
				t.Fatalf("create order: %v", err)
			}
			item := domain.OrderItem{
				OrderID:   order.ID,
				PackageID: seed.Package.ID,
				SystemID:  seed.SystemImage.ID,
				Amount:    1000,
				Status:    domain.OrderItemStatusPendingPayment,
				Action:    "create",
				SpecJSON:  "{}",
			}
			if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{item}); err != nil {
				t.Fatalf("create item: %v", err)
			}

			fakeAuto := &testutil.FakeAutomationClient{
				CreateHostErr: tc.err,
			}
			autoResolver := &testutil.FakeAutomationResolver{Client: fakeAuto}
			svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, autoResolver, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)

			if err := svc.ApproveOrder(context.Background(), 1, order.ID); err != nil {
				t.Fatalf("approve order: %v", err)
			}

			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				items, err := repo.ListOrderItems(context.Background(), order.ID)
				if err == nil && len(items) > 0 {
					if items[0].Status == tc.status {
						rows, _, e := repo.ListAutomationTasks(context.Background(), domain.TaskFilter{OrderID: order.ID, Kind: "provision"})
						if e != nil {
							t.Fatal(e)
						}
						if len(rows) == 1 && rows[0].Status == tc.task {
							if tc.task == "unknown" && svc.RetryProvision(order.ID) != appshared.ErrConflict {
								t.Fatal("unconfirmed creation accepted for retry")
							}
							return
						}
					}
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Fatalf("expected item %s and task %s", tc.status, tc.task)
		})
	}
}
