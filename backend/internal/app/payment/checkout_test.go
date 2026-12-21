package payment_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	payment "xiaoheiplay/internal/app/payment"
	s "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

type channel struct {
	refunds int
	testutil.FakePaymentProvider
	count, queries, closes atomic.Int32
	req                    s.PaymentCreateRequest
	query                  s.PaymentQueryResult
	close                  bool
}

func (p *channel) CreatePayment(_ context.Context, r s.PaymentCreateRequest) (s.PaymentCreateResult, error) {
	p.count.Add(1)
	p.req = r
	if p.CreateErr != nil {
		return s.PaymentCreateResult{}, p.CreateErr
	}
	return s.PaymentCreateResult{PayURL: "https://pay.example.test/" + r.OrderNo, Extra: map[string]string{"expires_at": r.Extra["expires_at"]}}, nil
}
func (p *channel) Capabilities() s.PaymentCapabilities {
	return s.PaymentCapabilities{Query: true, Close: p.close, Refund: true}
}
func (p *channel) QueryPayment(_ context.Context, r s.PaymentQueryRequest) (s.PaymentQueryResult, error) {
	p.queries.Add(1)
	if r.OrderNo != p.req.OrderNo {
		return s.PaymentQueryResult{}, s.ErrInvalidInput
	}
	return p.query, nil
}
func (p *channel) ClosePayment(_ context.Context, r s.PaymentQueryRequest) (s.PaymentQueryResult, error) {
	p.closes.Add(1)
	if !p.close || r.OrderNo != p.req.OrderNo {
		return s.PaymentQueryResult{}, s.ErrNotSupported
	}
	return s.PaymentQueryResult{Status: "closed"}, nil
}
func (p *channel) Refund(_ context.Context, req s.PaymentRefundRequest) (s.PaymentRefundResult, error) {
	p.refunds++
	return s.PaymentRefundResult{RefundNo: req.RefundNo, Status: "refunded"}, nil
}

func TestChannelAttemptReusesMerchantIDAcrossRestart(t *testing.T) {
	db, r := testutil.NewTestDB(t, false)
	ctx := t.Context()
	u := testutil.CreateUser(t, r, "channel", "channel@example.com", "pass")
	p := &channel{FakePaymentProvider: testutil.FakePaymentProvider{KeyVal: "test.pay"}, query: s.PaymentQueryResult{Status: "pending"}}
	reg := testutil.NewFakePaymentRegistry()
	reg.RegisterProvider(p, true, `{"secret":"never send to user"}`)
	a := &fakeApprover{}
	service := func() *payment.Service { return payment.NewService(r, r, r, reg, r, a, nil) }
	order := domain.Order{UserID: u.ID, OrderNo: "parent-order", TotalAmount: 1234, Currency: "CNY", Status: domain.OrderStatusPendingPayment}
	if err := r.CreateOrder(ctx, &order); err != nil {
		t.Fatal(err)
	}
	pay := func() (s.PaymentSelectResult, error) {
		return service().SelectPayment(ctx, u.ID, order.ID, s.PaymentSelectInput{Method: "test.pay"})
	}
	first, err := pay()
	if err != nil {
		t.Fatal(err)
	}
	old := p.req.OrderNo
	next, err := pay()
	if err != nil || p.count.Load() != 1 || next.PayURL != first.PayURL || old == "" || old == order.OrderNo || p.req.Extra["expires_at"] == "" {
		t.Fatal("expected the same durable checkout", p.count.Load(), err)
	}
	if _, err = db.Exec("UPDATE payment_attempts SET expires_at=?", time.Now().Unix()-10); err != nil {
		t.Fatal(err)
	}
	if _, err = pay(); err == nil || p.count.Load() != 1 || p.queries.Load() < 1 {
		t.Fatal("issued second payment before proving closure")
	}
	p.close = true
	fresh, err := pay()
	if err != nil || p.closes.Load() != 1 || p.count.Load() != 2 || fresh.PayURL == first.PayURL {
		t.Fatal("must close before replacement", err)
	}
	notify := func(no, trade string, amount int64) error {
		p.VerifyRes = s.PaymentNotifyResult{Paid: true, OrderNo: no, TradeNo: trade, Amount: amount}
		_, err := service().HandleNotify(ctx, p.Key(), s.RawHTTPRequest{})
		return err
	}
	_ = notify(old, "old-receipt", 1234)
	if a.count != 0 {
		t.Fatal("late payment for closed order credited")
	}
	if err = notify(p.req.OrderNo, "new-receipt", 1233); err == nil || a.count != 0 {
		t.Fatal("wrong amount accepted")
	}
	if err = notify(p.req.OrderNo, "new-receipt", 1234); err != nil || a.count != 1 {
		t.Fatal("payment not applied", err, a.count)
	}
	if err = notify(p.req.OrderNo, "new-receipt", 1234); err != nil || a.count != 1 {
		t.Fatal("replayed payment", err)
	}
	_ = notify(p.req.OrderNo, "different-receipt", 1234)
	var n int
	if err = db.QueryRow("SELECT COUNT(*) FROM payment_exceptions").Scan(&n); err != nil || n < 2 || a.count != 1 {
		t.Fatal("missing manual review", err, n)
	}
	methods, _ := service().ListUserMethods(ctx, u.ID)
	if len(methods) != 1 || methods[0].ConfigJSON == `{"secret":"never send to user"}` {
		t.Fatal("config leaked")
	}
}

func TestConcurrentVerifiedNotificationsOnlyApproveOnce(t *testing.T) {
	_, r := testutil.NewTestDB(t, false)
	ctx := t.Context()
	u := testutil.CreateUser(t, r, "multi", "multi@example.com", "pass")
	p := &channel{FakePaymentProvider: testutil.FakePaymentProvider{KeyVal: "pay"}}
	reg := testutil.NewFakePaymentRegistry()
	reg.RegisterProvider(p, true, "")
	o := domain.Order{UserID: u.ID, OrderNo: "parent", TotalAmount: 200, Currency: "CNY", Status: domain.OrderStatusPendingPayment}
	if e := r.CreateOrder(ctx, &o); e != nil {
		t.Fatal(e)
	}
	a := &counterApprover{}
	svc := func() *payment.Service { return payment.NewService(r, r, r, reg, r, a, nil) }
	if _, e := svc().SelectPayment(ctx, u.ID, o.ID, s.PaymentSelectInput{Method: "pay"}); e != nil {
		t.Fatal(e)
	}
	p.VerifyRes = s.PaymentNotifyResult{Paid: true, OrderNo: p.req.OrderNo, TradeNo: "receipt", Amount: 200}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() { _, _ = svc().HandleNotify(ctx, "pay", s.RawHTTPRequest{}) })
	}
	wg.Wait()
	if _, e := svc().HandleNotify(ctx, "pay", s.RawHTTPRequest{}); e != nil || a.Load() != 1 {
		t.Fatal(a.Load(), e)
	}
}

type counterApprover struct{ atomic.Int32 }

func (a *counterApprover) ApproveOrder(context.Context, int64, int64) error { a.Add(1); return nil }

type rechargeCounter struct{ calls int }

func (r *rechargeCounter) Approve(context.Context, int64, int64) (domain.WalletOrder, *domain.Wallet, error) {
	r.calls++
	return domain.WalletOrder{}, nil, nil
}
func TestReconcileRechargeAndLateRefund(t *testing.T) {
	db, r := testutil.NewTestDB(t, false)
	ctx := t.Context()
	u := testutil.CreateUser(t, r, "reconcile", "reconcile@example.com", "pass")
	p := &channel{FakePaymentProvider: testutil.FakePaymentProvider{KeyVal: "test.pay"}}
	reg := testutil.NewFakePaymentRegistry()
	reg.RegisterProvider(p, true, "")
	svc := payment.NewService(r, r, r, reg, r, nil, nil)
	counter := &rechargeCounter{}
	svc.SetRechargeApprover(counter)
	create := func() string {
		w := domain.WalletOrder{UserID: u.ID, Type: domain.WalletOrderRecharge, Status: domain.WalletOrderPendingReview, Amount: 456, Currency: "CNY", MetaJSON: "{}"}
		if e := r.CreateWalletOrder(ctx, &w); e != nil {
			t.Fatal(e)
		}
		res, e := svc.CheckoutRecharge(ctx, u.ID, w.ID, s.PaymentSelectInput{Method: p.Key()})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = svc.CheckoutStatus(ctx, u.ID+1, "wallet", w.ID); e == nil {
			t.Fatal("leaked status")
		}
		return res.MerchantNo
	}
	no := create()
	p.VerifyRes = s.PaymentNotifyResult{Paid: true, OrderNo: no, TradeNo: "wx001", Amount: 123}
	if _, e := svc.HandleSceneNotify(ctx, "wallet", p.Key(), s.RawHTTPRequest{}); e == nil || counter.calls > 0 {
		t.Fatal("accepted bad amount")
	}
	p.VerifyRes.Amount = 456
	if _, e := svc.HandleNotify(ctx, p.Key(), s.RawHTTPRequest{}); e == nil {
		t.Fatal("accepted wallet on wrong endpoint")
	}
	p.query = s.PaymentQueryResult{Status: "paid", TradeNo: "wx001", Amount: 456}
	if _, e := db.Exec("UPDATE payment_attempts SET next_check=0"); e != nil {
		t.Fatal(e)
	}
	if e := svc.ReconcileDue(ctx); e != nil || counter.calls != 1 {
		t.Fatal(e, counter.calls)
	}
	if _, e := svc.HandleSceneNotify(ctx, "wallet", p.Key(), s.RawHTTPRequest{}); e != nil || counter.calls != 1 {
		t.Fatal(e, counter.calls)
	}
	no = create()
	a, e := r.FindCheckout(ctx, p.Key(), no, "")
	if e != nil {
		t.Fatal(e)
	}
	if e = r.CloseCheckout(ctx, a.ID); e != nil {
		t.Fatal(e)
	}
	p.VerifyRes = s.PaymentNotifyResult{Paid: true, OrderNo: no, TradeNo: "wx002", Amount: 456}
	for i := 0; i < 2; i++ {
		if _, e = svc.HandleSceneNotify(ctx, "wallet", p.Key(), s.RawHTTPRequest{}); e != nil {
			t.Fatal(e)
		}
	}
	ex, e := svc.ListPaymentExceptions(ctx, 20, 0)
	if e != nil || len(ex) != 2 || !ex[0].CanRefund || ex[1].CanRefund {
		t.Fatal(e, ex)
	}
	id := ex[0].ID
	if svc.RefundException(ctx, 10, id, "wx001") == nil || svc.RefundException(ctx, 10, id, "wx002") == nil {
		t.Fatal("must verify receipt with channel before refund")
	}
	p.query.TradeNo = "wx002"
	if err := svc.RefundException(ctx, 10, id, "wx002"); err != nil {
		t.Fatal(err)
	}
	if svc.RefundException(ctx, 10, id, "wx002") == nil || p.refunds != 1 || counter.calls != 1 {
		t.Fatal("duplicate reversal or approval")
	}
}

// A local timeout or display expiry cannot invalidate a previously issued code.
func TestSwitchRequiresEvidenceAndLostApprovalIsNotRetried(t *testing.T) {
	db, r := testutil.NewTestDB(t, false)
	u := testutil.CreateUser(t, r, "switch", "switch@example.test", "pass")
	ctx := t.Context()
	reg := testutil.NewFakePaymentRegistry()
	a := &channel{FakePaymentProvider: testutil.FakePaymentProvider{KeyVal: "test.a"}, query: s.PaymentQueryResult{Status: "pending"}}
	b := &channel{FakePaymentProvider: testutil.FakePaymentProvider{KeyVal: "test.b"}}
	reg.RegisterProvider(a, true, "")
	reg.RegisterProvider(b, true, "")
	approval := &counterApprover{}
	svc := payment.NewService(r, r, r, reg, r, approval, nil)
	o := domain.Order{UserID: u.ID, OrderNo: "switch-parent", TotalAmount: 100, Status: domain.OrderStatusPendingPayment, Currency: "CNY"}
	if err := r.CreateOrder(ctx, &o); err != nil {
		t.Fatal(err)
	}
	pay := func(p *channel) (s.PaymentSelectResult, error) {
		return svc.SelectPayment(ctx, u.ID, o.ID, s.PaymentSelectInput{Method: p.Key()})
	}
	start, err := pay(a)
	if err != nil {
		t.Fatal(err)
	}
	if _, e := pay(b); e == nil || b.count.Load() != 0 || a.queries.Load() != 1 {
		t.Fatal("switched before closure", e)
	}
	a.query = s.PaymentQueryResult{Status: "closed"}
	next, e := pay(b)
	if e != nil || b.count.Load() != 1 || start.MerchantNo == next.MerchantNo {
		t.Fatal("failed to switch after closure", e)
	}
	a.VerifyRes = s.PaymentNotifyResult{Paid: true, TradeNo: "unrelated", Amount: 100, OrderNo: next.MerchantNo}
	if _, e := svc.HandleNotify(ctx, a.Key(), s.RawHTTPRequest{}); e == nil {
		t.Fatal("wrong channel accepted")
	}
	open, e := r.FindCheckout(ctx, b.Key(), next.MerchantNo, "")
	if e != nil {
		t.Fatal(e)
	}
	if e = r.ClaimReceipt(ctx, open, "real"); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("UPDATE payment_attempts SET next_check=0 WHERE id=?", open.ID); e != nil {
		t.Fatal(e)
	}
	if e = svc.ReconcileDue(ctx); e != nil {
		t.Fatal(e)
	}
	b.VerifyRes = s.PaymentNotifyResult{Paid: true, TradeNo: "real", Amount: 100, OrderNo: next.MerchantNo}
	if _, e = svc.HandleNotify(ctx, b.Key(), s.RawHTTPRequest{}); e != nil {
		t.Fatal(e)
	}
	status, e := svc.CheckoutStatus(ctx, u.ID, "order", o.ID)
	if e != nil || status.Status != "review" || approval.Load() != 0 {
		t.Fatal("ambiguous approval must not replay", e, status)
	}
}

func TestTimeoutReconcilesOriginalInsteadOfCreatingASecondCharge(t *testing.T) {
	_, r := testutil.NewTestDB(t, false)
	u := testutil.CreateUser(t, r, "timeout", "timeout@example.test", "pass")
	ctx := t.Context()
	reg := testutil.NewFakePaymentRegistry()
	p := &channel{FakePaymentProvider: testutil.FakePaymentProvider{KeyVal: "test.pay", CreateErr: context.DeadlineExceeded}}
	reg.RegisterProvider(p, true, "")
	approval := &counterApprover{}
	svc := payment.NewService(r, r, r, reg, r, approval, nil)
	o := domain.Order{UserID: u.ID, OrderNo: "timeout-order", TotalAmount: 500, Status: domain.OrderStatusPendingPayment, Currency: "CNY"}
	if e := r.CreateOrder(ctx, &o); e != nil {
		t.Fatal(e)
	}
	pay := func() (s.PaymentSelectResult, error) {
		return svc.SelectPayment(ctx, u.ID, o.ID, s.PaymentSelectInput{Method: p.Key()})
	}
	if _, e := pay(); e != domain.ErrPaymentUnconfirmed {
		t.Fatal("request timeout should be unconfirmed", e)
	}
	original := p.req.OrderNo
	if _, e := pay(); e == nil || p.count.Load() != 1 {
		t.Fatal("blind retry")
	}
	p.query = s.PaymentQueryResult{Status: "paid", Amount: 500, TradeNo: "confirmed"}
	got, e := pay()
	if e != nil || !got.Paid || original != got.MerchantNo || p.count.Load() != 1 || approval.Load() != 1 {
		t.Fatal("lost real charge", got, e)
	}
}

// A cancelled parent must never still present a payable code after a real receipt.
func TestPaidAfterCancellationRequiresReview(t *testing.T) {
	_, r := testutil.NewTestDB(t, false)
	ctx := t.Context()
	u := testutil.CreateUser(t, r, "canceled", "canceled@example.test", "pass")
	reg := testutil.NewFakePaymentRegistry()
	p := &channel{FakePaymentProvider: testutil.FakePaymentProvider{KeyVal: "test.pay"}}
	reg.RegisterProvider(p, true, "")
	approve := &counterApprover{}
	svc := payment.NewService(r, r, r, reg, r, approve, nil)
	o := domain.Order{UserID: u.ID, OrderNo: "cancel-parent", TotalAmount: 321, Status: domain.OrderStatusPendingPayment, Currency: "CNY"}
	if e := r.CreateOrder(ctx, &o); e != nil {
		t.Fatal(e)
	}
	res, e := svc.SelectPayment(ctx, u.ID, o.ID, s.PaymentSelectInput{Method: p.Key()})
	if e != nil {
		t.Fatal(e)
	}
	o.Status = domain.OrderStatusCanceled
	if e = r.UpdateOrderMeta(ctx, o); e != nil {
		t.Fatal(e)
	}
	p.VerifyRes = s.PaymentNotifyResult{OrderNo: res.MerchantNo, TradeNo: "received", Paid: true, Amount: o.TotalAmount}
	for range 2 {
		if _, e = svc.HandleNotify(ctx, p.Key(), s.RawHTTPRequest{}); e != nil {
			t.Fatal(e)
		}
	}
	check, e := svc.CheckoutStatus(ctx, u.ID, "order", o.ID)
	if e != nil || approve.Load() != 0 || check.Status != "review" || check.Paid || check.PayURL != "" {
		t.Fatal("late charge was not isolated", check.Status, e)
	}
	exceptions, e := svc.ListPaymentExceptions(ctx, 20, 0)
	if e != nil || len(exceptions) != 1 || exceptions[0].Reason != "late_payment" || exceptions[0].CanRefund {
		t.Fatal("expected one manual review", exceptions, e)
	}
}
