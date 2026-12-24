package coupon

import (
	"errors"
	"fmt"
	"testing"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestBatchAndLimits(t *testing.T) {
	ctx := t.Context()
	_, r := testutil.NewTestDB(t, false)
	s := NewService(r, nil)
	g := domain.CouponProductGroup{Name: "items", Scope: domain.CouponGroupScopeAll}
	if e := r.CreateCouponProductGroup(ctx, &g); e != nil {
		t.Fatal(e)
	}
	c := domain.Coupon{ProductGroupID: g.ID, DiscountPermille: 100, TotalLimit: 0, PerUserLimit: 0, Active: false}
	items, e := s.BatchGenerateCoupons(ctx, 1, "ABC", 2, 8, c)
	if e != nil || len(items) != 2 {
		t.Fatalf("generated %d, %v", len(items), e)
	}
	for _, item := range items {
		got, e := r.GetCoupon(ctx, item.ID)
		if e != nil || got.Active || got.TotalLimit != 0 || got.PerUserLimit != 0 {
			t.Fatalf("zero fields lost: %+v %v", got, e)
		}
	}
}

func TestCheckoutReservation(t *testing.T) {
	ctx := t.Context()
	_, r := testutil.NewTestDB(t, false)
	g := domain.CouponProductGroup{Name: "all", Scope: domain.CouponGroupScopeAll}
	if err := r.CreateCouponProductGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	c := domain.Coupon{Code: "ABC", ProductGroupID: g.ID, DiscountPermille: 100, TotalLimit: 1, PerUserLimit: 1, Active: true}
	if err := r.CreateCoupon(ctx, &c); err != nil {
		t.Fatal(err)
	}
	s := NewService(r, nil)
	quote, err := s.PreviewDiscount(ctx, 1, "abc", []QuoteItem{{UnitBaseAmount: 1000, UnitTotalAmount: 1000, Qty: 1}})
	if err != nil || quote.TotalDiscount != 100 {
		t.Fatal(err, quote.TotalDiscount)
	}
	if err = r.AddCartItem(ctx, &domain.CartItem{UserID: 1, PackageID: 3, Qty: 1}); err != nil {
		t.Fatal(err)
	}
	create := func(no string, cart bool) (domain.Order, error) {
		o := domain.Order{UserID: 1, OrderNo: no, CouponID: &c.ID, CouponCode: c.Code, CouponDiscount: 100, TotalAmount: 900, Status: domain.OrderStatusPendingPayment}
		got, _, e := r.CreateCouponOrderAtomic(ctx, o, []domain.OrderItem{{PackageID: 3, Qty: 1, Amount: 900}}, cart, quote.Coupon, quote.Group)
		return got, e
	}
	first, e := create("one", false)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = create("two", true); e != domain.ErrConflict {
		t.Fatalf("second claim: %v", e)
	}
	if items, e := r.ListCartItems(ctx, 1); e != nil || len(items) != 1 {
		t.Fatal("cart consumed on conflict")
	}
	if e = s.MarkOrderCanceled(ctx, first.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = create("two", true); e != nil {
		t.Fatal(e)
	}
	if items, e := r.ListCartItems(ctx, 1); e != nil || len(items) != 0 {
		t.Fatal("cart not cleared")
	}
}

func TestConcurrentLastCoupon(t *testing.T) {
	ctx := t.Context()
	db, r := testutil.NewTestDB(t, false)
	group := domain.CouponProductGroup{Name: "all", Scope: domain.CouponGroupScopeAll}
	if err := r.CreateCouponProductGroup(ctx, &group); err != nil {
		t.Fatal(err)
	}
	c := domain.Coupon{Code: "LAST", ProductGroupID: group.ID, DiscountPermille: 100, TotalLimit: 1, PerUserLimit: 1, Active: true}
	if err := r.CreateCoupon(ctx, &c); err != nil {
		t.Fatal(err)
	}
	quote, err := NewService(r, nil).PreviewDiscount(ctx, 1, c.Code, []QuoteItem{{UnitBaseAmount: 1000, UnitTotalAmount: 1000, Qty: 1}})
	if err != nil {
		t.Fatal(err)
	}
	// Let separate SQLite writers wait for the lock instead of returning SQLITE_BUSY immediately.
	const clients = 8
	db.SetMaxOpenConns(clients)
	db.SetMaxIdleConns(clients)
	func() {
		for i := 0; i < clients; i++ {
			conn, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err = conn.ExecContext(ctx, "PRAGMA busy_timeout=5000"); err != nil {
				t.Fatal(err)
			}
		}
	}()
	start := make(chan struct{})
	results := make(chan error, clients)
	for i := 1; i <= clients; i++ {
		go func(userID int64) {
			<-start
			o := domain.Order{UserID: userID, OrderNo: fmt.Sprintf("last-%d", userID), CouponID: &c.ID, CouponCode: c.Code, CouponDiscount: 100, TotalAmount: 900, Status: domain.OrderStatusPendingPayment}
			_, _, err := r.CreateCouponOrderAtomic(ctx, o, []domain.OrderItem{{PackageID: 3, Qty: 1, Amount: 900}}, false, quote.Coupon, quote.Group)
			results <- err
		}(int64(i))
	}
	close(start)
	success := 0
	for i := 0; i < clients; i++ {
		if err := <-results; err == nil {
			success++
		} else if !errors.Is(err, domain.ErrConflict) {
			t.Errorf("unexpected error: %v", err)
		}
	}
	var orders int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM orders WHERE coupon_id = ?", c.ID).Scan(&orders); err != nil {
		t.Fatal(err)
	}
	if success != 1 || orders != 1 {
		t.Fatalf("successful checkouts: %d, persisted orders: %d", success, orders)
	}
}
