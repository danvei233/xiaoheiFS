package repo

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
	"xiaoheiplay/internal/domain"
)

func (r *GormRepo) CreatePurchaseAtomic(ctx context.Context, o domain.Order, items []domain.OrderItem, cart bool) (domain.Order, []domain.OrderItem, error) {
	return r.createCheckout(ctx, o, items, cart, nil, nil)
}

// Serialize purchases on the owning account before observing the quota. A
// concurrent insert at a different endpoint must see the same remaining slots.
func checkPurchaseQuota(tx *gorm.DB, uid int64) error {
	if tx.Dialector.Name() == "sqlite" {
		if err := tx.Model(&userRow{}).Where("id = ?", uid).UpdateColumn("id", gorm.Expr("id")).Error; err != nil {
			return err
		}
	} else {
		var u userRow
		if err := tx.Select("id").Clauses(clause.Locking{Strength: "UPDATE"}).Take(&u, uid).Error; err != nil {
			return err
		}
	}
	var count int64
	if err := tx.Model(&orderRow{}).Where("user_id = ? AND status IN ?", uid, []domain.OrderStatus{domain.OrderStatusPendingPayment, domain.OrderStatusPendingReview}).Count(&count).Error; err != nil {
		return err
	}
	if count >= domain.MaxPendingPurchases {
		return domain.ErrPendingOrderLimit
	}
	return nil
}

// Never expire a claim with unresolved money or approval evidence. The item
// condition also excludes renewals, refunds, upgrades and emergency renewals.
func stalePurchases(tx *gorm.DB, before time.Time) *gorm.DB {
	return tx.Model(&orderRow{}).
		Where("orders.created_at <= ? AND orders.status IN ? AND orders.total_amount > 0 AND orders.approved_at IS NULL", before, []domain.OrderStatus{domain.OrderStatusPendingPayment, domain.OrderStatusPendingReview}).
		Where("EXISTS (SELECT 1 FROM order_items i WHERE i.order_id = orders.id AND i.action = 'create')").
		Where("NOT EXISTS (SELECT 1 FROM order_items i WHERE i.order_id = orders.id AND i.action <> 'create')").
		Where("NOT EXISTS (SELECT 1 FROM order_payments p WHERE p.order_id = orders.id AND p.status <> ?)", domain.PaymentStatusRejected).
		Where("NOT EXISTS (SELECT 1 FROM payment_attempts a WHERE a.scene='order' AND a.target_id=orders.id AND a.status <> 'closed')").
		Where("NOT EXISTS (SELECT 1 FROM wallet_transactions w WHERE w.user_id=orders.user_id AND w.ref_type='order' AND w.ref_id=orders.id)")
}

func (r *GormRepo) ExpireUnpaidPurchases(ctx context.Context, before time.Time, limit int) ([]int64, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	db := r.gdb.WithContext(ctx)
	var candidates []int64
	if err := stalePurchases(db, before).Order("orders.created_at,orders.id").Limit(limit).Pluck("orders.id", &candidates).Error; err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	var expired []int64
	err := db.Transaction(func(tx *gorm.DB) error {
		// Lock parents first on row-locking engines, then recheck all predicates.
		if tx.Dialector.Name() != "sqlite" {
			var locked []orderRow
			if err := tx.Select("id").Where("id IN ?", candidates).Order("id").Clauses(clause.Locking{Strength: "UPDATE"}).Find(&locked).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&orderRow{}).Where("id IN ?", candidates).UpdateColumn("id", gorm.Expr("id")).Error; err != nil {
			return err
		}
		if err := stalePurchases(tx, before).Where("orders.id IN ?", candidates).Pluck("orders.id", &expired).Error; err != nil {
			return err
		}
		if len(expired) == 0 {
			return nil
		}
		if err := tx.Model(&orderRow{}).Where("id IN ?", expired).Updates(map[string]any{"status": domain.OrderStatusCanceled, "pending_reason": "超时未付款"}).Error; err != nil {
			return err
		}
		if err := tx.Model(&orderItemRow{}).Where("order_id IN ?", expired).Update("status", domain.OrderItemStatusCanceled).Error; err != nil {
			return err
		}
		return tx.Model(&couponRedemptionRow{}).Where("order_id IN ? AND status = ?", expired, domain.CouponRedemptionStatusApplied).Update("status", domain.CouponRedemptionStatusCanceled).Error
	})
	if err != nil {
		return nil, err
	}
	return expired, nil
}

// Claim the state transition before creating any proof or sending notifications.
func (r *GormRepo) SubmitOrderProof(ctx context.Context, p *domain.OrderPayment) error {
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&orderRow{}).Where("id=? AND user_id=? AND status=? AND total_amount=?", p.OrderID, p.UserID, domain.OrderStatusPendingPayment, p.Amount).
			Where("NOT EXISTS (SELECT 1 FROM payment_attempts a WHERE a.scene='order' AND a.target_id=orders.id AND a.status <> 'closed')").
			Updates(map[string]any{"status": domain.OrderStatusPendingReview, "pending_reason": ""})
		if err := checkedUpdate(q); err != nil {
			return err
		}
		if err := NewGormRepo(tx).CreatePayment(ctx, p); err != nil {
			return err
		}
		return tx.Model(&orderItemRow{}).Where("order_id = ?", p.OrderID).Update("status", domain.OrderItemStatusPendingReview).Error
	})
}
