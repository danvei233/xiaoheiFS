package order_test

import (
	"context"
	"testing"
	"time"

	appcart "xiaoheiplay/internal/app/cart"
	apporder "xiaoheiplay/internal/app/order"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestOrderService_CreateOrderFromItems(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	seed := testutil.SeedCatalog(t, repo)
	user := testutil.CreateUser(t, repo, "buyer", "buyer@example.com", "pass")

	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, nil, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
	order, items, err := svc.CreateOrderFromItems(context.Background(), user.ID, "CNY", []appshared.OrderItemInput{
		{PackageID: seed.Package.ID, SystemID: seed.SystemImage.ID, Qty: 1},
	}, "idem-1", "")
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if order.ID == 0 || len(items) != 1 {
		t.Fatalf("expected order and one item")
	}
	if order.Status != domain.OrderStatusPendingPayment {
		t.Fatalf("expected pending payment")
	}
}

func TestOrderService_SubmitPaymentIdempotent(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	user := testutil.CreateUser(t, repo, "pay", "pay@example.com", "pass")
	order := domain.Order{
		UserID:      user.ID,
		OrderNo:     "ORD-100",
		Status:      domain.OrderStatusPendingPayment,
		TotalAmount: 1000,
		Currency:    "CNY",
	}
	if err := repo.CreateOrder(context.Background(), &order); err != nil {
		t.Fatalf("create order: %v", err)
	}
	item := domain.OrderItem{
		OrderID:  order.ID,
		Amount:   1000,
		Status:   domain.OrderItemStatusPendingPayment,
		Action:   "create",
		SpecJSON: "{}",
	}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{item}); err != nil {
		t.Fatalf("create items: %v", err)
	}

	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, nil, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
	payment, err := svc.SubmitPayment(context.Background(), user.ID, order.ID, appshared.PaymentInput{
		Method:   "manual",
		Amount:   1000,
		Currency: "CNY",
		TradeNo:  "T-1",
	}, "idem-1")
	if err != nil {
		t.Fatalf("submit payment: %v", err)
	}
	payment2, err := svc.SubmitPayment(context.Background(), user.ID, order.ID, appshared.PaymentInput{
		Method:   "manual",
		Amount:   1000,
		Currency: "CNY",
		TradeNo:  "T-1",
	}, "idem-1")
	if err != nil {
		t.Fatalf("submit payment 2: %v", err)
	}
	if payment.ID != payment2.ID {
		t.Fatalf("expected idempotent payment")
	}
}

func TestOrderService_SubmitPayment_RejectsCrossOrderTradeNoReuse(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	user := testutil.CreateUser(t, repo, "pay2", "pay2@example.com", "pass")
	orderA := domain.Order{UserID: user.ID, OrderNo: "ORD-A", Status: domain.OrderStatusPendingPayment, TotalAmount: 1000, Currency: "CNY"}
	orderB := domain.Order{UserID: user.ID, OrderNo: "ORD-B", Status: domain.OrderStatusPendingPayment, TotalAmount: 2000, Currency: "CNY"}
	if err := repo.CreateOrder(context.Background(), &orderA); err != nil {
		t.Fatalf("create order a: %v", err)
	}
	if err := repo.CreateOrder(context.Background(), &orderB); err != nil {
		t.Fatalf("create order b: %v", err)
	}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{{OrderID: orderA.ID, Amount: 1000, Status: domain.OrderItemStatusPendingPayment, Action: "create", SpecJSON: "{}"}}); err != nil {
		t.Fatalf("create items a: %v", err)
	}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{{OrderID: orderB.ID, Amount: 2000, Status: domain.OrderItemStatusPendingPayment, Action: "create", SpecJSON: "{}"}}); err != nil {
		t.Fatalf("create items b: %v", err)
	}
	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, nil, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
	if _, err := svc.SubmitPayment(context.Background(), user.ID, orderA.ID, appshared.PaymentInput{
		Method:   "approval",
		Amount:   1000,
		Currency: "CNY",
		TradeNo:  "TN-CROSS",
	}, "idem-a"); err != nil {
		t.Fatalf("submit payment a: %v", err)
	}
	if _, err := svc.SubmitPayment(context.Background(), user.ID, orderB.ID, appshared.PaymentInput{
		Method:   "approval",
		Amount:   2000,
		Currency: "CNY",
		TradeNo:  "TN-CROSS",
	}, "idem-b"); err != appshared.ErrConflict {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestOrderService_CreateOrderFromCartAndCancel(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	seed := testutil.SeedCatalog(t, repo)
	user := testutil.CreateUser(t, repo, "cartuser", "cartuser@example.com", "pass")

	cartSvc := appcart.NewService(repo, repo, repo)
	if _, err := cartSvc.Add(context.Background(), user.ID, seed.Package.ID, seed.SystemImage.ID, appshared.CartSpec{}, 1); err != nil {
		t.Fatalf("add cart: %v", err)
	}

	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, nil, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
	order, items, err := svc.CreateOrderFromCart(context.Background(), user.ID, "CNY", "idem-cart", "")
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if len(items) == 0 {
		t.Fatalf("expected items")
	}

	if err := svc.CancelOrder(context.Background(), user.ID, order.ID); err != nil {
		t.Fatalf("cancel order: %v", err)
	}
	updated, err := repo.GetOrder(context.Background(), order.ID)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if updated.Status != domain.OrderStatusCanceled {
		t.Fatalf("expected canceled")
	}
}

func TestOrderService_CreateRefundOrder_UsesInstanceMonthlyPrice(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	seed := testutil.SeedCatalog(t, repo)
	user := testutil.CreateUser(t, repo, "refundbase", "refundbase@example.com", "pass")

	baseOrder := domain.Order{
		UserID:      user.ID,
		OrderNo:     "ORD-REFUND-BASE-MP",
		Status:      domain.OrderStatusActive,
		TotalAmount: 200000,
		Currency:    "CNY",
	}
	if err := repo.CreateOrder(context.Background(), &baseOrder); err != nil {
		t.Fatalf("create base order: %v", err)
	}
	baseItem := domain.OrderItem{
		OrderID:   baseOrder.ID,
		PackageID: seed.Package.ID,
		SystemID:  seed.SystemImage.ID,
		Amount:    200000,
		Status:    domain.OrderItemStatusActive,
		Action:    "create",
		SpecJSON:  "{}",
	}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{baseItem}); err != nil {
		t.Fatalf("create base item: %v", err)
	}
	items, err := repo.ListOrderItems(context.Background(), baseOrder.ID)
	if err != nil || len(items) == 0 {
		t.Fatalf("list base items: %v", err)
	}
	inst := domain.VPSInstance{
		UserID:               user.ID,
		OrderItemID:          items[0].ID,
		AutomationInstanceID: "999",
		Name:                 "vm-refund-base",
		PackageID:            seed.Package.ID,
		PackageName:          seed.Package.Name,
		MonthlyPrice:         3000,
		SpecJSON:             "{}",
		Status:               domain.VPSStatusRunning,
		CreatedAt:            time.Now(),
	}
	expire := time.Now().Add(30 * 24 * time.Hour)
	inst.ExpireAt = &expire
	if err := repo.CreateInstance(context.Background(), &inst); err != nil {
		t.Fatalf("create instance: %v", err)
	}

	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, &testutil.FakeAutomationResolver{Client: &testutil.FakeAutomationClient{}}, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
	refundOrder, amount, err := svc.CreateRefundOrder(context.Background(), user.ID, inst.ID, "test")
	if err != nil {
		t.Fatalf("create refund order: %v", err)
	}
	if amount != 3000 {
		t.Fatalf("expected refund amount based on monthly price 3000, got %d", amount)
	}
	if refundOrder.TotalAmount != -3000 {
		t.Fatalf("expected refund order total -3000, got %d", refundOrder.TotalAmount)
	}
}

func TestOrderService_CreateRenewOrder_UsesInstanceMonthlyPrice(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	seed := testutil.SeedCatalog(t, repo)
	user := testutil.CreateUser(t, repo, "renewprice", "renewprice@example.com", "pass")

	baseOrder := domain.Order{
		UserID:      user.ID,
		OrderNo:     "ORD-RENEW-BASE-MP",
		Status:      domain.OrderStatusActive,
		TotalAmount: seed.Package.Monthly,
		Currency:    "CNY",
	}
	if err := repo.CreateOrder(context.Background(), &baseOrder); err != nil {
		t.Fatalf("create base order: %v", err)
	}
	baseItem := domain.OrderItem{
		OrderID:   baseOrder.ID,
		PackageID: seed.Package.ID,
		SystemID:  seed.SystemImage.ID,
		Amount:    seed.Package.Monthly,
		Status:    domain.OrderItemStatusActive,
		Action:    "create",
		SpecJSON:  "{}",
	}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{baseItem}); err != nil {
		t.Fatalf("create base item: %v", err)
	}
	items, err := repo.ListOrderItems(context.Background(), baseOrder.ID)
	if err != nil || len(items) == 0 {
		t.Fatalf("list base items: %v", err)
	}

	inst := domain.VPSInstance{
		UserID:               user.ID,
		OrderItemID:          items[0].ID,
		AutomationInstanceID: "1009",
		Name:                 "vm-renew-price",
		PackageID:            seed.Package.ID,
		PackageName:          seed.Package.Name,
		MonthlyPrice:         1234,
		SpecJSON:             "{}",
		Status:               domain.VPSStatusRunning,
		CreatedAt:            time.Now(),
	}
	expire := time.Now().Add(30 * 24 * time.Hour)
	inst.ExpireAt = &expire
	if err := repo.CreateInstance(context.Background(), &inst); err != nil {
		t.Fatalf("create instance: %v", err)
	}

	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, nil, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
	order, err := svc.CreateRenewOrder(context.Background(), user.ID, inst.ID, 0, 2)
	if err != nil {
		t.Fatalf("create renew order: %v", err)
	}
	if order.TotalAmount != 2468 {
		t.Fatalf("expected renew order total 2468 from instance monthly price, got %d", order.TotalAmount)
	}
	if order.Status != domain.OrderStatusPendingPayment {
		t.Fatalf("expected pending payment renew order, got %s", order.Status)
	}

	renewItems, err := repo.ListOrderItems(context.Background(), order.ID)
	if err != nil || len(renewItems) != 1 {
		t.Fatalf("list renew items: %v", err)
	}
	if renewItems[0].Amount != 2468 {
		t.Fatalf("expected renew item amount 2468, got %d", renewItems[0].Amount)
	}
}

func TestOrderService_CreateRenewOrder_RejectsOverflowInputs(t *testing.T) {
	tests := []struct {
		name           string
		monthlyPrice   int64
		durationMonths int
	}{
		{
			name:           "amount overflow",
			monthlyPrice:   31,
			durationMonths: int((int64(^uint64(0)>>1) / 31) + 1),
		},
		{
			name:           "renew days overflow",
			monthlyPrice:   1,
			durationMonths: int((int(^uint(0)>>1) / 30) + 1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, repo := testutil.NewTestDB(t, false)
			seed := testutil.SeedCatalog(t, repo)
			user := testutil.CreateUser(t, repo, "renewoverflow", "renewoverflow@example.com", "pass")

			baseOrder := domain.Order{
				UserID:      user.ID,
				OrderNo:     "ORD-RENEW-OVERFLOW",
				Status:      domain.OrderStatusActive,
				TotalAmount: seed.Package.Monthly,
				Currency:    "CNY",
			}
			if err := repo.CreateOrder(context.Background(), &baseOrder); err != nil {
				t.Fatalf("create base order: %v", err)
			}
			baseItem := domain.OrderItem{
				OrderID:   baseOrder.ID,
				PackageID: seed.Package.ID,
				SystemID:  seed.SystemImage.ID,
				Amount:    seed.Package.Monthly,
				Status:    domain.OrderItemStatusActive,
				Action:    "create",
				SpecJSON:  "{}",
			}
			if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{baseItem}); err != nil {
				t.Fatalf("create base item: %v", err)
			}
			items, err := repo.ListOrderItems(context.Background(), baseOrder.ID)
			if err != nil || len(items) == 0 {
				t.Fatalf("list base items: %v", err)
			}

			inst := domain.VPSInstance{
				UserID:               user.ID,
				OrderItemID:          items[0].ID,
				AutomationInstanceID: "1010",
				Name:                 "vm-renew-overflow",
				PackageID:            seed.Package.ID,
				PackageName:          seed.Package.Name,
				MonthlyPrice:         tt.monthlyPrice,
				SpecJSON:             "{}",
				Status:               domain.VPSStatusRunning,
				CreatedAt:            time.Now(),
			}
			expire := time.Now().Add(30 * 24 * time.Hour)
			inst.ExpireAt = &expire
			if err := repo.CreateInstance(context.Background(), &inst); err != nil {
				t.Fatalf("create instance: %v", err)
			}

			svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, nil, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
			if _, err := svc.CreateRenewOrder(context.Background(), user.ID, inst.ID, 0, tt.durationMonths); err != appshared.ErrInvalidInput {
				t.Fatalf("expected invalid input, got %v", err)
			}
		})
	}
}

func TestOrderService_CreateRefundOrder_UserAPIKeySourceAutoApprove(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	seed := testutil.SeedCatalog(t, repo)
	user := testutil.CreateUser(t, repo, "refundapikey", "refundapikey@example.com", "pass")
	_ = repo.UpsertSetting(context.Background(), domain.Setting{Key: "refund_requires_approval", ValueJSON: "true"})

	baseOrder := domain.Order{
		UserID:      user.ID,
		OrderNo:     "ORD-REFUND-APIKEY-BASE",
		Status:      domain.OrderStatusActive,
		TotalAmount: 200000,
		Currency:    "CNY",
	}
	if err := repo.CreateOrder(context.Background(), &baseOrder); err != nil {
		t.Fatalf("create base order: %v", err)
	}
	baseItem := domain.OrderItem{
		OrderID:   baseOrder.ID,
		PackageID: seed.Package.ID,
		SystemID:  seed.SystemImage.ID,
		Amount:    200000,
		Status:    domain.OrderItemStatusActive,
		Action:    "create",
		SpecJSON:  "{}",
	}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{baseItem}); err != nil {
		t.Fatalf("create base item: %v", err)
	}
	items, err := repo.ListOrderItems(context.Background(), baseOrder.ID)
	if err != nil || len(items) == 0 {
		t.Fatalf("list base items: %v", err)
	}
	inst := domain.VPSInstance{
		UserID:               user.ID,
		OrderItemID:          items[0].ID,
		GoodsTypeID:          1,
		AutomationInstanceID: "1001",
		Name:                 "vm-refund-apikey",
		PackageID:            seed.Package.ID,
		PackageName:          seed.Package.Name,
		MonthlyPrice:         3000,
		SpecJSON:             "{}",
		Status:               domain.VPSStatusRunning,
		CreatedAt:            time.Now(),
	}
	expire := time.Now().Add(30 * 24 * time.Hour)
	inst.ExpireAt = &expire
	if err := repo.CreateInstance(context.Background(), &inst); err != nil {
		t.Fatalf("create instance: %v", err)
	}

	wBefore, err := repo.GetWallet(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("wallet before: %v", err)
	}

	automationResolver := &testutil.FakeAutomationResolver{Client: &testutil.FakeAutomationClient{}}
	svc := apporder.NewService(repo, repo, repo, repo, repo, repo, repo, repo, repo, nil, automationResolver, nil, repo, repo, nil, repo, repo, repo, nil, nil, nil)
	ctx := apporder.WithOrderSource(context.Background(), apporder.OrderSourceUserAPIKey)
	refundOrder, amount, err := svc.CreateRefundOrder(ctx, user.ID, inst.ID, "apikey refund")
	if err != nil {
		t.Fatalf("create refund order: %v", err)
	}
	if amount != 3000 {
		t.Fatalf("expected refund amount 3000, got %d", amount)
	}
	if refundOrder.Status == domain.OrderStatusPendingReview {
		t.Fatalf("expected user_apikey source auto-approved, got pending_review")
	}

	wAfter, err := repo.GetWallet(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("wallet after: %v", err)
	}
	if wAfter.Balance-wBefore.Balance != 3000 {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
			wAfter, err = repo.GetWallet(context.Background(), user.ID)
			if err == nil && wAfter.Balance-wBefore.Balance == 3000 {
				break
			}
		}
	}
	if wAfter.Balance-wBefore.Balance != 3000 {
		t.Fatalf("expected wallet credited 3000, delta=%d", wAfter.Balance-wBefore.Balance)
	}
}
