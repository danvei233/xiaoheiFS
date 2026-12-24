package repo_test

import (
	"errors"
	"fmt"
	"testing"
	"time"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestOrderGuard(t *testing.T) {
	ctx := t.Context()
	db, r := testutil.NewTestDB(t, false)
	user := testutil.CreateUser(t, r, "guard", "guard@example.invalid", "testpass")
	create := func(i int, status domain.OrderStatus) (domain.Order, error) {
		o := domain.Order{OrderNo: fmt.Sprintf("ORD-test-%d", i), UserID: user.ID, Status: status, TotalAmount: 100, Currency: "CNY"}
		o, _, err := r.CreatePurchaseAtomic(ctx, o, []domain.OrderItem{{Action: "create", Qty: 1, Status: domain.OrderItemStatusPendingPayment}}, false)
		return o, err
	}
	var orders []domain.Order
	for i := 0; i < domain.MaxPendingPurchases; i++ {
		status := domain.OrderStatusPendingPayment
		if i%2 == 1 {
			status = domain.OrderStatusPendingReview
		}
		o, err := create(i, status)
		if err != nil {
			t.Fatal(err)
		}
		orders = append(orders, o)
	}
	if _, err := create(99, domain.OrderStatusPendingPayment); !errors.Is(err, domain.ErrPendingOrderLimit) {
		t.Fatalf("quota: %v", err)
	}
	p := domain.OrderPayment{OrderID: orders[0].ID, UserID: user.ID, Status: domain.PaymentStatusPendingReview, Amount: 100, Method: "approval"}
	if err := r.SubmitOrderProof(ctx, &p); err != nil {
		t.Fatal(err)
	}
	p.ID = 0
	if err := r.SubmitOrderProof(ctx, &p); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate proof: %v", err)
	}
	run := func(q string, args ...any) {
		t.Helper()
		if _, e := db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	run("UPDATE orders SET created_at=? WHERE id<>?", time.Now().Add(-25*time.Hour), orders[4].ID)
	run("INSERT INTO coupon_redemptions(coupon_id,order_id,user_id,status,discount_amount,created_at,updated_at) VALUES (1,?,?,'applied',1,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)", orders[1].ID, user.ID)
	run("INSERT INTO payment_attempts(scene,target_id,status,merchant_no) VALUES ('order',?,'unknown','guard')", orders[2].ID)
	run("INSERT INTO wallet_transactions(user_id,amount,type,ref_type,ref_id,note,created_at) VALUES (?,100,'debit','order',?,'test',CURRENT_TIMESTAMP)", user.ID, orders[3].ID)
	run("UPDATE order_items SET action='refund' WHERE order_id=?", orders[5].ID)
	ids, err := r.ExpireUnpaidPurchases(ctx, time.Now().Add(-24*time.Hour), 100)
	if err != nil || len(ids) != len(orders)-5 {
		t.Fatalf("expired %v %v", ids, err)
	}
	for i, o := range orders {
		fresh, err := r.GetOrder(ctx, o.ID)
		wantCanceled := i == 1 || i >= 6
		if err != nil || (fresh.Status == domain.OrderStatusCanceled) != wantCanceled {
			t.Errorf("%d status %s: %v", i, fresh.Status, err)
		}
	}
	var value string
	for _, table := range []string{"order_items", "coupon_redemptions"} {
		if e := db.QueryRow("SELECT status FROM "+table+" WHERE order_id=?", orders[1].ID).Scan(&value); e != nil || value != "canceled" {
			t.Fatalf("%s status %q %v", table, value, e)
		}
	}
	if ids, e := r.ExpireUnpaidPurchases(ctx, time.Now().Add(-24*time.Hour), 100); e != nil || len(ids) != 0 {
		t.Fatalf("repeat %v %v", ids, e)
	}
	if _, err := create(100, domain.OrderStatusPendingPayment); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentOrderDecisionsAndEvents(t *testing.T) {
	ctx := t.Context()
	_, r := testutil.NewTestDB(t, false)
	o := domain.Order{OrderNo: "ORD-cas", UserID: 1, Status: domain.OrderStatusPendingReview, Currency: "CNY"}
	if err := r.CreateOrder(ctx, &o); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 32)
	for _, status := range []domain.OrderStatus{domain.OrderStatusApproved, domain.OrderStatusCanceled, domain.OrderStatusRejected} {
		go func(next domain.Order) { next.Status = status; results <- r.TransitionOrder(ctx, next, o.Status) }(o)
	}
	won := 0
	for range 3 {
		if err := <-results; err == nil {
			won++
		} else if !errors.Is(err, domain.ErrConflict) {
			t.Fatal(err)
		}
	}
	if won != 1 {
		t.Fatal("winning transitions", won)
	}
	for range 24 {
		go func() { _, err := r.AppendEvent(ctx, o.ID, "test", "{}"); results <- err }()
	}
	for range 24 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	events, err := r.ListEventsAfter(ctx, o.ID, 0, 30)
	if err != nil || len(events) != 24 {
		t.Fatal(len(events), err)
	}
	for idx, e := range events {
		if e.Seq != int64(idx+1) {
			t.Fatal(e.Seq)
		}
	}
}
