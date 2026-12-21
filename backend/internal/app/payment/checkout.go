package payment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

const checkoutLifetime = 15 * time.Minute

func merchantID(prefix string) string {
	var b [14]byte
	rand.Read(b[:])
	return prefix + hex.EncodeToString(b[:])
}

// SetRechargeApprover routes confirmed receipts to the existing recharge workflow.
func (s *Service) SetRechargeApprover(approver ports.RechargeApprover) { s.recharge = approver }

func (s *Service) settlementProvider(ctx context.Context, key string) (shared.PaymentProvider, error) {
	if s.registry == nil {
		return nil, domain.ErrInvalidInput
	}
	if lookup, ok := s.registry.(interface {
		GetSettlementProvider(context.Context, string) (shared.PaymentProvider, error)
	}); ok {
		return lookup.GetSettlementProvider(ctx, key)
	}
	return s.registry.GetProvider(ctx, key)
}

func checkoutResult(a domain.PaymentAttempt) PaymentSelectResult {
	var data PaymentCreateResult
	if a.Payload != "" {
		_ = json.Unmarshal([]byte(a.Payload), &data)
	}
	status := a.Status
	if status == "pending" && a.ExpiresAt <= time.Now().Unix() {
		status = "expired"
	}
	if status == "applying" {
		status = "pending"
	}
	trade := a.TradeNo
	if trade == "" {
		trade = a.MerchantNo
	}
	return PaymentSelectResult{Method: a.Method, TradeNo: trade, MerchantNo: a.MerchantNo, ExpiresAt: a.ExpiresAt, Status: status, PayURL: data.PayURL, Extra: data.Extra, Paid: status == "paid"}
}

// CheckoutRecharge validates the parent in storage, never an amount provided by the browser.
func (s *Service) CheckoutRecharge(ctx context.Context, user, id int64, in PaymentSelectInput) (PaymentSelectResult, error) {
	if id <= 0 || s.walletOrders == nil || s.recharge == nil || in.Method == "" || in.Method == "balance" || in.Method == "approval" {
		return PaymentSelectResult{}, domain.ErrInvalidInput
	}
	lock := &s.locks[id%int64(len(s.locks))]
	lock.Lock()
	defer lock.Unlock()
	o, err := s.walletOrders.GetWalletOrder(ctx, id)
	if err != nil {
		return PaymentSelectResult{}, err
	}
	if o.UserID != user || !s.sceneEnabled(ctx, in.Method, SceneWallet) {
		return PaymentSelectResult{}, domain.ErrForbidden
	}
	if o.Amount <= 0 || o.Type != domain.WalletOrderRecharge || o.Status != domain.WalletOrderPendingReview {
		return PaymentSelectResult{}, domain.ErrConflict
	}
	return s.checkoutTarget(ctx, SceneWallet, user, id, o.Amount, o.Currency, fmt.Sprintf("Wallet Recharge %d", id), in)
}

func (s *Service) checkoutTarget(ctx context.Context, scene string, user, id, amount int64, currency, subject string, in PaymentSelectInput) (PaymentSelectResult, error) {
	var none PaymentSelectResult
	if s.registry == nil || s.checkout == nil {
		return none, domain.ErrPaymentDisabled
	}
	p, err := s.registry.GetProvider(ctx, in.Method)
	if err != nil {
		return none, err
	}
	if strings.HasSuffix(in.Method, ".wechat_jsapi") && strings.TrimSpace(in.Extra["openid"]) == "" {
		return none, domain.ErrInvalidInput
	}
	if currency == "" {
		currency = "CNY"
	}
	if currency != "CNY" && (strings.HasPrefix(in.Method, "alipay_open.") || strings.HasPrefix(in.Method, "wechatpay_v3.") || strings.HasPrefix(in.Method, "ezpay.")) {
		return none, domain.ErrInvalidInput
	}
	if current, ok, e := s.prepare(ctx, scene, id, user, amount, currency, in.Method); ok || e != nil {
		return current, e
	}
	now := time.Now()
	a := domain.PaymentAttempt{Scene: scene, TargetID: id, UserID: user, Amount: amount, Currency: currency, Method: in.Method, MerchantNo: merchantID("XHP"), Status: "creating", Created: now.Unix(), ExpiresAt: now.Add(checkoutLifetime).Unix(), NextCheck: now.Unix() + 120}
	// Reserve before the network call. Even an interrupted request now has a
	// stable reference for notification, query and manual reconciliation.
	if err = s.checkout.ReserveCheckout(ctx, &a); err != nil {
		if active, e := s.checkout.CurrentCheckout(ctx, scene, id); e == nil && active.UserID == user && active.Status != "closed" {
			return none, domain.ErrPaymentUnconfirmed
		}
		return none, err
	}
	extras := map[string]string{"expires_at": strconv.FormatInt(a.ExpiresAt, 10)}
	for _, key := range []string{"openid", "device", "client_ip"} {
		if v := strings.TrimSpace(in.Extra[key]); v != "" {
			extras[key] = v
		}
	}
	data, createErr := p.CreatePayment(ctx, PaymentCreateRequest{OrderID: id, OrderNo: a.MerchantNo, UserID: user, Amount: amount, Currency: currency, Subject: subject, ReturnURL: in.ReturnURL, NotifyURL: in.NotifyURL, Extra: extras})
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
	defer cancel()
	a.Status = "pending"
	a.NextCheck = time.Now().Unix() + 30
	// A typed input rejection happens before the gateway request. Timeouts,
	// errors after submission, and mismatched references stay reserved.
	if errors.Is(createErr, domain.ErrCheckoutRejected) {
		if err := s.checkout.CloseCheckout(saveCtx, a.ID); err != nil {
			return none, domain.ErrPaymentUnconfirmed
		}
		return none, domain.ErrCheckoutRejected
	}
	if createErr != nil {
		a.Status = "unknown"
		log.Warn().Int64("attempt", a.ID).Str("channel", a.Method).Msg("checkout creation unconfirmed")
	} else {
		if data.TradeNo != a.MerchantNo {
			a.TradeNo = data.TradeNo
		}
		if expiry, e := strconv.ParseInt(data.Extra["expires_at"], 10, 64); e == nil && expiry > 0 {
			a.ExpiresAt = expiry
		}
		b, _ := json.Marshal(data)
		a.Payload = string(b)
	}
	if err = s.checkout.SaveCheckout(saveCtx, a); err != nil {
		if active, e := s.checkout.FindCheckout(saveCtx, a.Method, a.MerchantNo, ""); e == nil && active.Status == "paid" {
			return checkoutResult(active), nil
		}
		return none, domain.ErrPaymentUnconfirmed
	}
	if createErr != nil {
		return none, domain.ErrPaymentUnconfirmed
	}
	if scene == SceneOrder && s.events != nil {
		_, _ = s.events.Publish(saveCtx, id, "payment.created", map[string]any{"method": a.Method, "trade_no": checkoutResult(a).TradeNo})
	}
	res := checkoutResult(a)
	if res.Status == "pending" {
		res.Status = "pending_payment"
	}
	return res, nil
}

// prepare returns a reusable checkout or requires definitive upstream closure.
// A local timer, a timeout or a failed lookup never proves that a code is void.
func (s *Service) prepare(ctx context.Context, scene string, id, user, amount int64, currency, method string) (PaymentSelectResult, bool, error) {
	var none PaymentSelectResult
	if s.checkout == nil {
		return none, false, domain.ErrPaymentDisabled
	}
	a, e := s.checkout.CurrentCheckout(ctx, scene, id)
	if errors.Is(e, domain.ErrNotFound) {
		a, e = s.adoptLegacy(ctx, scene, id)
		if errors.Is(e, domain.ErrNotFound) {
			return none, false, nil
		}
	}
	if e != nil {
		return none, false, e
	}
	if a.UserID != user {
		return none, false, domain.ErrForbidden
	}
	switch a.Status {
	case "closed":
		return none, false, nil
	case "review":
		return none, false, domain.ErrPaymentReview
	case "paid":
		return checkoutResult(a), true, nil
	case "creating", "applying":
		return none, false, domain.ErrPaymentUnconfirmed
	}
	if a.Amount != amount || currency != "" && a.Currency != "" && a.Currency != currency {
		return none, false, domain.ErrPaymentReview
	}
	if a.Status == "pending" && a.Method == method && a.ExpiresAt > time.Now().Unix() && a.Payload != "" {
		res := checkoutResult(a)
		res.Status = "pending_payment"
		return res, true, nil
	}
	next, e := s.probe(ctx, a, true)
	if e != nil {
		return none, false, domain.ErrPaymentUnconfirmed
	}
	if next.Status == "paid" {
		return checkoutResult(next), true, nil
	}
	if next.Status != "closed" {
		return none, false, domain.ErrPaymentUnconfirmed
	}
	return none, false, nil
}

func (s *Service) probe(ctx context.Context, a domain.PaymentAttempt, replace bool) (domain.PaymentAttempt, error) {
	p, e := s.settlementProvider(ctx, a.Method)
	if e != nil {
		return a, e
	}
	provider, ok := p.(shared.SettlementProvider)
	if !ok || !provider.Capabilities().Query {
		return a, domain.ErrNotSupported
	}
	req := shared.PaymentQueryRequest{OrderNo: a.MerchantNo, TradeNo: a.TradeNo}
	result, e := provider.QueryPayment(ctx, req)
	if e != nil {
		return a, e
	}
	if result.Status == "pending" && replace && provider.Capabilities().Close {
		result, e = provider.ClosePayment(ctx, req)
		if e != nil {
			return a, e
		}
	}
	switch result.Status {
	case "closed":
		if e = s.checkout.CloseCheckout(ctx, a.ID); e != nil {
			return a, e
		}
	case "paid":
		if result.TradeNo == "" {
			return a, domain.ErrPaymentUnconfirmed
		}
		if e = s.receive(ctx, a, PaymentNotifyResult{OrderNo: a.MerchantNo, TradeNo: result.TradeNo, Amount: result.Amount, Paid: true}); e != nil {
			return a, e
		}
	case "pending":
		return a, nil
	default:
		return a, domain.ErrPaymentUnconfirmed
	}
	return s.checkout.FindCheckout(ctx, a.Method, a.MerchantNo, "")
}

// CheckoutStatus performs a read-only channel query; polling never creates or closes a checkout.
func (s *Service) CheckoutStatus(ctx context.Context, user int64, scene string, id int64) (PaymentSelectResult, error) {
	if id <= 0 || user <= 0 || s.checkout == nil || (scene != SceneOrder && scene != SceneWallet) {
		return PaymentSelectResult{}, domain.ErrInvalidInput
	}
	a, e := s.checkout.CurrentCheckout(ctx, scene, id)
	if e != nil {
		return PaymentSelectResult{}, e
	}
	if a.UserID != user {
		return PaymentSelectResult{}, domain.ErrForbidden
	}
	if a.Status == "pending" || a.Status == "unknown" {
		now := time.Now().Unix()
		if a.NextCheck <= now+25 {
			if win, _ := s.checkout.ScheduleCheck(ctx, a.ID, a.NextCheck, now+30); win {
				if latest, err := s.probe(ctx, a, false); err == nil {
					a = latest
				}
			}
		}
	}
	res := checkoutResult(a)
	res.PayURL = ""
	res.Extra = nil
	return res, nil
}

// CheckManualSubmission prevents the old proof endpoint from bypassing an
// outstanding checkout. Only a confirmed close permits a channel switch.
func (s *Service) CheckManualSubmission(ctx context.Context, user, id int64) error {
	if s.checkout == nil {
		return domain.ErrPaymentDisabled
	}
	a, err := s.checkout.CurrentCheckout(ctx, SceneOrder, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if a.UserID != user {
		return domain.ErrForbidden
	}
	if a.Status != "closed" {
		return domain.ErrPaymentUnconfirmed
	}
	return nil
}
