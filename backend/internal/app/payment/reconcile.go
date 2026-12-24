package payment

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

// StartReconciliation also picks up interrupted checkouts on startup. No worker
// may create a payment or retry a previously claimed business approval.
func (s *Service) StartReconciliation(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if err := s.ReconcileDue(ctx); err != nil && ctx.Err() == nil {
			log.Error().Msg("payment reconciliation batch failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (s *Service) ReconcileDue(ctx context.Context) error {
	if s.checkout == nil {
		return domain.ErrPaymentDisabled
	}
	now := time.Now().Unix()
	due, err := s.checkout.DueCheckouts(ctx, now, 50)
	if err != nil {
		return err
	}
	for _, a := range due {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		next := now + 60
		if now-a.Created > 1800 {
			next = now + 900
		}
		if now-a.Created > 86400 {
			next = now + 21600
		}
		win, e := s.checkout.ScheduleCheck(ctx, a.ID, a.NextCheck, next)
		if e != nil {
			return e
		}
		if !win {
			continue
		}
		if a.Status == "applying" {
			if e = s.exception(ctx, a, PaymentNotifyResult{TradeNo: a.TradeNo, Amount: a.Amount}, "approval_unknown"); e != nil {
				return e
			}
			if e = s.checkout.FinishReceipt(ctx, a.ID, "review"); e != nil {
				return e
			}
			continue
		}
		probeCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		current, probeErr := s.probe(probeCtx, a, false)
		cancel()
		if probeErr != nil {
			log.Warn().Int64("attempt", a.ID).Str("channel", a.Method).Msg("payment status unresolved")
		}
		if current.Status == "closed" || current.Status == "paid" || current.Status == "review" {
			continue
		}
		if now-a.Created > 7*86400 || ((a.Status == "unknown" || a.Status == "creating") && now-a.Created > 1800) {
			if e = s.exception(ctx, a, PaymentNotifyResult{TradeNo: a.TradeNo, Amount: a.Amount}, "unconfirmed"); e != nil {
				return e
			}
			// Keep the unique reservation in place. Late callbacks remain valid.
			if now-a.Created > 7*86400 {
				if _, e = s.checkout.ScheduleCheck(ctx, a.ID, next, 253402300799); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

type PaymentReview struct {
	domain.PaymentException
	CanRefund bool `json:"can_refund"`
}

// Only a proven extra receipt can be reversed. Normal orders, wallets and
// uncertain approvals must stay in the existing business refund workflow.
func (s *Service) reversalProvider(ctx context.Context, e domain.PaymentException) (shared.SettlementProvider, error) {
	if e.Status != "manual" || e.Amount <= 0 || e.TradeNo == "" || (e.Reason != "late_payment" && e.Reason != "duplicate_payment") {
		return nil, domain.ErrConflict
	}
	a, err := s.checkout.FindCheckout(ctx, e.Method, e.MerchantNo, "")
	if err != nil {
		return nil, err
	}
	if a.Scene != e.Scene || a.TargetID != e.TargetID || a.Amount != e.Amount || a.Method != e.Method {
		return nil, domain.ErrConflict
	}
	if !(e.Reason == "late_payment" && a.Status == "closed" || e.Reason == "duplicate_payment" && a.Status == "paid" && a.TradeNo != "" && a.TradeNo != e.TradeNo) {
		return nil, domain.ErrConflict
	}
	p, err := s.settlementProvider(ctx, e.Method)
	if err != nil {
		return nil, err
	}
	provider, ok := p.(shared.SettlementProvider)
	if !ok || !provider.Capabilities().Query || !provider.Capabilities().Refund {
		return nil, domain.ErrNotSupported
	}
	return provider, nil
}
func (s *Service) ListPaymentExceptions(ctx context.Context, limit, offset int) ([]PaymentReview, error) {
	if s.checkout == nil {
		return nil, domain.ErrPaymentDisabled
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		return nil, domain.ErrInvalidInput
	}
	rows, err := s.checkout.ListPaymentExceptions(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]PaymentReview, 0, len(rows))
	for _, row := range rows {
		_, e := s.reversalProvider(ctx, row)
		out = append(out, PaymentReview{row, e == nil})
	}
	return out, nil
}
func (s *Service) RefundException(ctx context.Context, admin, id int64, confirm string) error {
	if s.checkout == nil || admin <= 0 || id <= 0 || confirm == "" {
		return domain.ErrInvalidInput
	}
	e, err := s.checkout.PaymentException(ctx, id)
	if err != nil {
		return err
	}
	if confirm != e.TradeNo {
		return domain.ErrInvalidInput
	}
	provider, err := s.reversalProvider(ctx, e)
	if err != nil {
		return err
	}
	check, err := provider.QueryPayment(ctx, shared.PaymentQueryRequest{OrderNo: e.MerchantNo, TradeNo: e.TradeNo})
	if err != nil || check.Status != "paid" || check.Amount != e.Amount || check.TradeNo != e.TradeNo {
		return domain.ErrPaymentReview
	}
	no := merchantID("XRF")
	if err = s.checkout.SetReversalState(ctx, id, "manual", "refunding", no, admin); err != nil {
		return err
	}
	res, err := provider.Refund(ctx, shared.PaymentRefundRequest{OrderNo: e.MerchantNo, TradeNo: e.TradeNo, RefundNo: no, Amount: e.Amount, TotalAmount: e.Amount, Reason: "重复或延迟付款原路退回"})
	state := res.Status
	if err != nil || res.RefundNo != no || (state != "refunded" && state != "refunding") {
		state = "refund_unknown"
	}
	log.Info().Int64("exception", id).Int64("admin", admin).Str("status", state).Msg("payment reversal submitted")
	if state == "refunding" {
		return nil
	}
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err = s.checkout.SetReversalState(save, id, "refunding", state, no, admin); err != nil {
		return err
	}
	if state == "refund_unknown" {
		return domain.ErrPaymentReview
	}
	return nil
}
