package repo

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"xiaoheiplay/internal/domain"
)

// Nullable active_key allows many confirmed-closed attempts but only one
// potentially payable checkout for each parent across processes and restarts.
type checkoutRow struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	Scene      string `gorm:"size:12;index:idx_checkout_target"`
	TargetID   int64  `gorm:"index:idx_checkout_target"`
	UserID     int64
	PaymentID  int64
	Method     string `gorm:"size:64"`
	MerchantNo string `gorm:"size:191;uniqueIndex;not null"`
	TradeNo    string `gorm:"size:191;index"`
	Amount     int64
	Currency   string `gorm:"size:16"`
	Status     string `gorm:"size:24;index:idx_checkout_due"`
	Payload    string `gorm:"type:text"`
	ExpiresAt  int64
	NextCheck  int64 `gorm:"index:idx_checkout_due"`
	Created    int64
	ActiveKey  *string `gorm:"size:64;uniqueIndex"`
	ReceiptKey *string `gorm:"size:191;uniqueIndex"`
}

func (checkoutRow) TableName() string { return "payment_attempts" }
func (r checkoutRow) attempt() domain.PaymentAttempt {
	return domain.PaymentAttempt{ID: r.ID, Scene: r.Scene, TargetID: r.TargetID, UserID: r.UserID, PaymentID: r.PaymentID, Method: r.Method, MerchantNo: r.MerchantNo, TradeNo: r.TradeNo, Amount: r.Amount, Currency: r.Currency, Status: r.Status, Payload: r.Payload, ExpiresAt: r.ExpiresAt, NextCheck: r.NextCheck, Created: r.Created}
}

type exceptionRow struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	Scene      string `gorm:"size:12"`
	TargetID   int64
	Method     string `gorm:"size:64"`
	MerchantNo string `gorm:"size:191;uniqueIndex:idx_payment_exception"`
	TradeNo    string `gorm:"size:191;uniqueIndex:idx_payment_exception"`
	Amount     int64
	Reason     string `gorm:"size:48;uniqueIndex:idx_payment_exception"`
	Status     string `gorm:"size:32"`
	RefundNo   string `gorm:"size:64"`
	AdminID    int64
	Created    int64
}

func (exceptionRow) TableName() string          { return "payment_exceptions" }
func checkoutKey(scene string, id int64) string { return fmt.Sprintf("%s:%d", scene, id) }
func checkedUpdate(q *gorm.DB) error {
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected != 1 {
		return domain.ErrConflict
	}
	return nil
}
func (r *GormRepo) ReserveCheckout(ctx context.Context, a *domain.PaymentAttempt) error {
	key := checkoutKey(a.Scene, a.TargetID)
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row := checkoutRow{Scene: a.Scene, TargetID: a.TargetID, UserID: a.UserID, PaymentID: a.PaymentID, Method: a.Method, MerchantNo: a.MerchantNo, TradeNo: a.TradeNo, Amount: a.Amount, Currency: a.Currency, Status: a.Status, Payload: a.Payload, ExpiresAt: a.ExpiresAt, NextCheck: a.NextCheck, Created: a.Created, ActiveKey: &key}
		if a.Scene == "wallet" && a.Status == "creating" {
			var parent walletOrderRow
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ? AND amount = ? AND type = ? AND status = ?", a.TargetID, a.UserID, a.Amount, domain.WalletOrderRecharge, domain.WalletOrderPendingReview).Take(&parent).Error; err != nil {
				return r.ensure(err)
			}
		}
		if a.Scene == "order" && a.PaymentID == 0 {
			var parent orderRow
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ? AND total_amount = ? AND status = ?", a.TargetID, a.UserID, a.Amount, domain.OrderStatusPendingPayment).Take(&parent).Error; err != nil {
				return r.ensure(err)
			}
			pay := toOrderPaymentRow(domain.OrderPayment{OrderID: a.TargetID, UserID: a.UserID, Amount: a.Amount, Currency: a.Currency, TradeNo: a.MerchantNo, Method: a.Method, Status: domain.PaymentStatusPendingPayment})
			if err := tx.Create(&pay).Error; err != nil {
				return err
			}
			row.PaymentID = pay.ID
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		*a = row.attempt()
		return nil
	})
}
func (r *GormRepo) CurrentCheckout(ctx context.Context, scene string, id int64) (domain.PaymentAttempt, error) {
	var row checkoutRow
	err := r.gdb.WithContext(ctx).Where("scene = ? AND target_id = ?", scene, id).Order("id DESC").Take(&row).Error
	return row.attempt(), r.ensure(err)
}
func (r *GormRepo) FindCheckout(ctx context.Context, method, no, trade string) (domain.PaymentAttempt, error) {
	var row checkoutRow
	q := r.gdb.WithContext(ctx)
	if no != "" {
		q = q.Where("merchant_no = ?", no)
	} else if trade != "" {
		q = q.Where("method = ? AND trade_no = ?", method, trade)
	} else {
		return domain.PaymentAttempt{}, domain.ErrInvalidInput
	}
	if err := q.Take(&row).Error; err != nil {
		return domain.PaymentAttempt{}, r.ensure(err)
	}
	if row.Method != method || no != "" && row.MerchantNo != no {
		return domain.PaymentAttempt{}, domain.ErrConflict
	}
	return row.attempt(), nil
}
func (r *GormRepo) SaveCheckout(ctx context.Context, a domain.PaymentAttempt) error {
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		values := map[string]any{"status": a.Status, "trade_no": a.TradeNo, "payload": a.Payload, "expires_at": a.ExpiresAt, "next_check": a.NextCheck}
		if err := checkedUpdate(tx.Model(&checkoutRow{}).Where("id = ? AND status = 'creating'", a.ID).Updates(values)); err != nil {
			return err
		}
		if a.PaymentID > 0 && a.TradeNo != "" && a.TradeNo != a.MerchantNo {
			return checkedUpdate(tx.Model(&orderPaymentRow{}).Where("id = ? AND status = ?", a.PaymentID, domain.PaymentStatusPendingPayment).Update("trade_no", a.TradeNo))
		}
		return nil
	})
}
func (r *GormRepo) CloseCheckout(ctx context.Context, id int64) error {
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := checkedUpdate(tx.Model(&checkoutRow{}).Where("id = ? AND status IN ?", id, []string{"pending", "unknown", "creating"}).Updates(map[string]any{"status": "closed", "active_key": nil, "payload": ""})); err != nil {
			return err
		}
		var a checkoutRow
		if err := tx.First(&a, id).Error; err != nil {
			return err
		}
		if a.PaymentID > 0 {
			return checkedUpdate(tx.Model(&orderPaymentRow{}).Where("id = ? AND status = ?", a.PaymentID, domain.PaymentStatusPendingPayment).Updates(map[string]any{"status": domain.PaymentStatusRejected, "review_reason": "channel_closed"}))
		}
		return nil
	})
}

// ClaimReceipt reserves the receipt and advances the existing payment records
// atomically. Only the winner may call the pre-existing approval hooks.
func (r *GormRepo) ClaimReceipt(ctx context.Context, a domain.PaymentAttempt, trade string) error {
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		key := trade
		if key == "" {
			key = a.MerchantNo
		}
		values := map[string]any{"status": "applying", "trade_no": trade, "receipt_key": key, "payload": "", "next_check": time.Now().Unix() + 600}
		if err := checkedUpdate(tx.Model(&checkoutRow{}).Where("id = ? AND status IN ? AND active_key IS NOT NULL", a.ID, []string{"pending", "unknown", "creating"}).Updates(values)); err != nil {
			return err
		}
		if a.Scene == "wallet" {
			var parent walletOrderRow
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ? AND amount = ? AND status = ? AND type = ?", a.TargetID, a.UserID, a.Amount, domain.WalletOrderPendingReview, domain.WalletOrderRecharge).Take(&parent).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return domain.ErrConflict
				}
				return err
			}
			return nil
		}
		if err := checkedUpdate(tx.Model(&orderRow{}).Where("id = ? AND user_id = ? AND total_amount = ? AND status = ?", a.TargetID, a.UserID, a.Amount, domain.OrderStatusPendingPayment).Updates(map[string]any{"status": domain.OrderStatusPendingReview, "pending_reason": ""})); err != nil {
			return err
		}
		if err := checkedUpdate(tx.Model(&orderPaymentRow{}).Where("id = ? AND order_id = ? AND status = ? AND amount = ?", a.PaymentID, a.TargetID, domain.PaymentStatusPendingPayment, a.Amount).Updates(map[string]any{"status": domain.PaymentStatusApproved, "trade_no": key})); err != nil {
			return err
		}
		return tx.Model(&orderItemRow{}).Where("order_id = ? AND status = ?", a.TargetID, domain.OrderItemStatusPendingPayment).Update("status", domain.OrderItemStatusPendingReview).Error
	})
}
func (r *GormRepo) FinishReceipt(ctx context.Context, id int64, status string) error {
	return checkedUpdate(r.gdb.WithContext(ctx).Model(&checkoutRow{}).Where("id = ? AND status = 'applying'", id).Update("status", status))
}
func (r *GormRepo) DueCheckouts(ctx context.Context, now int64, limit int) ([]domain.PaymentAttempt, error) {
	var rows []checkoutRow
	if err := r.gdb.WithContext(ctx).Where("status IN ? AND next_check <= ?", []string{"pending", "creating", "unknown", "applying"}, now).Order("next_check, id").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.PaymentAttempt, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.attempt())
	}
	return out, nil
}
func (r *GormRepo) ScheduleCheck(ctx context.Context, id, old, next int64) (bool, error) {
	q := r.gdb.WithContext(ctx).Model(&checkoutRow{}).Where("id = ? AND next_check = ?", id, old).Update("next_check", next)
	return q.RowsAffected == 1, q.Error
}
func (r *GormRepo) RecordPaymentException(ctx context.Context, e domain.PaymentException) error {
	row := exceptionRow(e)
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
			return err
		}
		// A real receipt that cannot claim its cancelled or already completed
		// parent is no longer payable. Preserve a definitive close (and any
		// different checkout replacing it) for the exception refund checks.
		if e.Reason != "late_payment" && e.Reason != "trade_mismatch" {
			return nil
		}
		values := map[string]any{"status": "review", "payload": ""}
		if e.Reason == "late_payment" && e.TradeNo != "" {
			values["trade_no"] = e.TradeNo
		}
		return tx.Model(&checkoutRow{}).Where("method = ? AND merchant_no = ? AND scene = ? AND target_id = ? AND status IN ?", e.Method, e.MerchantNo, e.Scene, e.TargetID, []string{"pending", "unknown", "creating"}).Updates(values).Error
	})
}
func (r *GormRepo) ListPaymentExceptions(ctx context.Context, limit, offset int) ([]domain.PaymentException, error) {
	var rows []exceptionRow
	if err := r.gdb.WithContext(ctx).Order("id DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.PaymentException, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.PaymentException(row))
	}
	return out, nil
}
func (r *GormRepo) PaymentException(ctx context.Context, id int64) (domain.PaymentException, error) {
	var e exceptionRow
	err := r.gdb.WithContext(ctx).First(&e, id).Error
	return domain.PaymentException(e), r.ensure(err)
}
func (r *GormRepo) SetReversalState(ctx context.Context, id int64, from, to, no string, admin int64) error {
	return checkedUpdate(r.gdb.WithContext(ctx).Model(&exceptionRow{}).Where("id = ? AND status = ?", id, from).Updates(map[string]any{"status": to, "refund_no": no, "admin_id": admin}))
}
