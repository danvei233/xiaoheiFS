package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"xiaoheiplay/internal/domain"
)

// Older EZPay installations sent a suffixed number. Only use the exact
// signed reference, never regenerate a suffix from the wall clock.
var oldEZNumber = regexp.MustCompile(`^(.+)-(wx|qq|zfb)(-[0-9a-z]+)?$`)

func legacyNo(method, merchant string) string {
	if strings.HasPrefix(method, "ezpay.") {
		parts := oldEZNumber.FindStringSubmatch(merchant)
		if len(parts) > 0 && map[string]string{"wx": "wxpay", "qq": "qqpay", "zfb": "alipay"}[parts[2]] == strings.TrimPrefix(method, "ezpay.") {
			return parts[1]
		}
	}
	return merchant
}

func (s *Service) legacyWallet(ctx context.Context, method, no, trade string) (domain.WalletOrder, error) {
	if s.walletOrders == nil {
		return domain.WalletOrder{}, domain.ErrNotFound
	}
	// Only legacy records need this lookup. The canonical deterministic ID
	// goes directly to the row, even if it has fallen off the first list page.
	match := func(o domain.WalletOrder) bool {
		var meta map[string]any
		if o.Type != domain.WalletOrderRecharge || json.Unmarshal([]byte(o.MetaJSON), &meta) != nil || meta["payment_method"] != method {
			return false
		}
		n, _ := meta["payment_order_no"].(string)
		t, _ := meta["payment_trade_no"].(string)
		if n == "" {
			n = fmt.Sprintf("WALLET-ORDER-%d", o.ID)
		}
		if no != "" {
			return no == n
		}
		return trade != "" && t == trade
	}
	if strings.HasPrefix(no, "WALLET-ORDER-") {
		id, err := strconv.ParseInt(strings.TrimPrefix(no, "WALLET-ORDER-"), 10, 64)
		if err != nil || id <= 0 {
			return domain.WalletOrder{}, domain.ErrInvalidInput
		}
		o, e := s.walletOrders.GetWalletOrder(ctx, id)
		if e != nil {
			return o, e
		}
		if !match(o) {
			return domain.WalletOrder{}, domain.ErrConflict
		}
		return o, nil
	}
	var found domain.WalletOrder
	for offset := 0; ; {
		rows, total, err := s.walletOrders.ListAllWalletOrders(ctx, "", 200, offset)
		if err != nil {
			return found, err
		}
		for _, row := range rows {
			if match(row) {
				if found.ID != 0 {
					return found, domain.ErrConflict
				}
				found = row
			}
		}
		offset += len(rows)
		if len(rows) == 0 || offset >= total {
			break
		}
	}
	if found.ID == 0 {
		return found, domain.ErrNotFound
	}
	return found, nil
}

// adoptLegacy blocks a second charge for an already-issued pre-upgrade code.
// An unrecoverable old EZPay number requires manual verification.
func (s *Service) adoptLegacy(ctx context.Context, scene string, id int64) (domain.PaymentAttempt, error) {
	a := domain.PaymentAttempt{Scene: scene, TargetID: id, Status: "unknown", Created: time.Now().Unix()}
	if scene == SceneOrder {
		payments, e := s.payments.ListPaymentsByOrder(ctx, id)
		if e != nil {
			return a, e
		}
		for _, pay := range payments {
			if pay.Method == "approval" || pay.Method == "balance" || pay.Status == domain.PaymentStatusRejected {
				continue
			}
			if a.PaymentID != 0 || pay.Status != domain.PaymentStatusPendingPayment || strings.HasPrefix(pay.Method, "ezpay.") {
				return a, domain.ErrPaymentReview
			}
			a.PaymentID = pay.ID
			a.Method = pay.Method
			a.UserID = pay.UserID
			a.Amount = pay.Amount
			a.Currency = pay.Currency
		}
		if a.PaymentID == 0 {
			return a, domain.ErrNotFound
		}
		o, e := s.orders.GetOrder(ctx, id)
		if e != nil {
			return a, e
		}
		a.MerchantNo = o.OrderNo
	} else {
		o, e := s.walletOrders.GetWalletOrder(ctx, id)
		if e != nil {
			return a, e
		}
		var meta map[string]any
		_ = json.Unmarshal([]byte(o.MetaJSON), &meta)
		a.MerchantNo, _ = meta["payment_order_no"].(string)
		a.Method, _ = meta["payment_method"].(string)
		if a.MerchantNo == "" {
			return a, domain.ErrNotFound
		}
		if strings.HasPrefix(a.Method, "ezpay.") {
			extra, _ := meta["payment_extra"].(map[string]any)
			n, _ := extra["out_trade_no"].(string)
			if n == "" {
				return a, domain.ErrPaymentReview
			}
			a.MerchantNo = n
		}
		a.UserID = o.UserID
		a.Amount = o.Amount
		a.Currency = o.Currency
	}
	if a.MerchantNo == "" || a.Method == "" {
		return a, domain.ErrPaymentReview
	}
	return a, s.checkout.ReserveCheckout(ctx, &a)
}

func (s *Service) legacyReceipt(ctx context.Context, scene, method string, result PaymentNotifyResult) (domain.PaymentAttempt, error) {
	no := legacyNo(method, result.OrderNo)
	a := domain.PaymentAttempt{Scene: scene, Method: method, MerchantNo: result.OrderNo, Created: time.Now().Unix(), Status: "pending"}
	if strings.HasPrefix(no, "XHP") {
		return a, domain.ErrNotFound
	}
	if scene == SceneOrder {
		var p domain.OrderPayment
		if no != "" {
			order, err := s.orders.GetOrderByNo(ctx, no)
			if err != nil {
				return a, err
			}
			if order.OrderNo != no {
				return a, domain.ErrConflict
			}
			payments, err := s.payments.ListPaymentsByOrder(ctx, order.ID)
			if err != nil {
				return a, err
			}
			for _, row := range payments {
				if row.Method != method {
					continue
				}
				if row.TradeNo == result.TradeNo && result.TradeNo != "" {
					p = row
					break
				}
				if p.ID != 0 {
					return a, domain.ErrConflict
				}
				p = row
			}
		} else {
			var err error
			p, err = s.payments.GetPaymentByTradeNo(ctx, result.TradeNo)
			if err != nil {
				return a, err
			}
			order, e := s.orders.GetOrder(ctx, p.OrderID)
			if e != nil {
				return a, e
			}
			a.MerchantNo = order.OrderNo
		}
		if p.ID == 0 || p.Method != method || p.Method == "approval" || p.Method == "balance" {
			return a, domain.ErrInvalidInput
		}
		a.PaymentID = p.ID
		a.TargetID = p.OrderID
		a.UserID = p.UserID
		a.Amount = p.Amount
		a.Currency = p.Currency
		if p.Status == domain.PaymentStatusApproved {
			a.Status = "paid"
			a.TradeNo = p.TradeNo
		}
	} else {
		o, e := s.legacyWallet(ctx, method, no, result.TradeNo)
		if e != nil {
			return a, e
		}
		a.TargetID = o.ID
		a.UserID = o.UserID
		a.Amount = o.Amount
		a.Currency = o.Currency
		if a.MerchantNo == "" {
			a.MerchantNo = fmt.Sprintf("WALLET-ORDER-%d", o.ID)
		}
		if o.Status == domain.WalletOrderApproved {
			a.Status = "paid"
			a.TradeNo = result.TradeNo
		}
	}
	if existing, e := s.checkout.CurrentCheckout(ctx, scene, a.TargetID); e == nil {
		if existing.Method == method && existing.MerchantNo == a.MerchantNo {
			return existing, nil
		}
		// A legacy receipt naming the parent must never claim a newer
		// checkout. Route the extra charge to a manual review.
		if result.TradeNo != "" && a.Amount == result.Amount && a.TargetID == existing.TargetID {
			a.Status = "closed"
			return a, nil
		}
		return a, domain.ErrConflict
	} else if !errors.Is(e, domain.ErrNotFound) {
		return a, e
	}
	if e := s.checkout.ReserveCheckout(ctx, &a); e != nil {
		return s.checkout.FindCheckout(ctx, method, a.MerchantNo, result.TradeNo)
	}
	return a, nil
}

// HandleSceneNotify authenticates before touching the payment journal. Signed
// non-payment events can be acknowledged, but never authorize a credit.
func (s *Service) HandleSceneNotify(ctx context.Context, scene, method string, req RawHTTPRequest) (PaymentNotifyResult, error) {
	if s.checkout == nil || s.registry == nil || (scene != SceneOrder && scene != SceneWallet) {
		return PaymentNotifyResult{}, domain.ErrInvalidInput
	}
	p, e := s.settlementProvider(ctx, method)
	if e != nil {
		return PaymentNotifyResult{}, e
	}
	v, e := p.VerifyNotify(ctx, req)
	if e != nil {
		return PaymentNotifyResult{}, e
	}
	if v.OrderNo == "" && v.TradeNo == "" || len(v.TradeNo) > 191 || len(v.OrderNo) > 191 {
		return v, domain.ErrInvalidInput
	}
	if !v.Paid && (v.AckBody == "" || v.Status == "") {
		return v, domain.ErrInvalidInput
	}
	a, e := s.checkout.FindCheckout(ctx, method, v.OrderNo, v.TradeNo)
	if errors.Is(e, domain.ErrNotFound) && v.Paid {
		a, e = s.legacyReceipt(ctx, scene, method, v)
	}
	if e != nil {
		return v, e
	}
	if a.Scene != scene || a.Method != method {
		return v, domain.ErrConflict
	}
	if !v.Paid {
		return v, nil
	}
	return v, s.receive(ctx, a, v)
}

func (s *Service) exception(ctx context.Context, a domain.PaymentAttempt, v PaymentNotifyResult, why string) error {
	log.Warn().Int64("attempt", a.ID).Str("reason", why).Str("channel", a.Method).Msg("payment requires reconciliation")
	return s.checkout.RecordPaymentException(ctx, domain.PaymentException{Scene: a.Scene, TargetID: a.TargetID, Method: a.Method, MerchantNo: a.MerchantNo, TradeNo: v.TradeNo, Amount: v.Amount, Reason: why, Status: "manual", Created: time.Now().Unix()})
}

func (s *Service) receive(ctx context.Context, a domain.PaymentAttempt, v PaymentNotifyResult) error {
	if v.Amount <= 0 || v.Amount != a.Amount {
		if err := s.exception(ctx, a, v, "amount_mismatch"); err != nil {
			return err
		}
		return domain.ErrInvalidAmount
	}
	if a.TradeNo != "" && a.TradeNo != v.TradeNo && v.TradeNo != "" {
		why := "trade_mismatch"
		if a.Status == "paid" {
			why = "duplicate_payment"
		}
		return s.exception(ctx, a, v, why)
	}
	switch a.Status {
	case "paid", "applying", "review":
		return nil
	case "closed":
		return s.exception(ctx, a, v, "late_payment")
	}
	if a.Scene == SceneWallet && s.recharge == nil {
		return domain.ErrWalletOrdersDisabled
	}
	if err := s.checkout.ClaimReceipt(ctx, a, v.TradeNo); err != nil {
		fresh, e := s.checkout.FindCheckout(ctx, a.Method, a.MerchantNo, "")
		if e != nil {
			return e
		}
		if fresh.Status != a.Status && (fresh.Status == "paid" || fresh.Status == "applying" || fresh.Status == "review" || fresh.Status == "closed") {
			return s.receive(ctx, fresh, v)
		}
		if errors.Is(err, domain.ErrConflict) {
			return s.exception(ctx, a, v, "late_payment")
		}
		return err
	}
	// The approval services are intentionally unchanged. A crash after the
	// durable claim is escalated for review instead of replaying side effects.
	apply, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()
	var err error
	if a.Scene == SceneWallet {
		_, _, err = s.recharge.Approve(apply, 0, a.TargetID)
	} else {
		if s.events != nil {
			_, _ = s.events.Publish(apply, a.TargetID, "order.pending_review", map[string]any{"status": domain.OrderStatusPendingReview})
		}
		if s.approver != nil {
			err = s.approver.ApproveOrder(apply, 0, a.TargetID)
		}
		if s.events != nil {
			_, _ = s.events.Publish(apply, a.TargetID, "payment.confirmed", map[string]any{"method": a.Method, "trade_no": v.TradeNo})
		}
	}
	if err != nil {
		if e := s.exception(apply, a, v, "approval_unknown"); e != nil {
			return e
		}
		return s.checkout.FinishReceipt(apply, a.ID, "review")
	}
	log.Info().Int64("attempt", a.ID).Str("scene", a.Scene).Msg("payment applied")
	return s.checkout.FinishReceipt(apply, a.ID, "paid")
}
