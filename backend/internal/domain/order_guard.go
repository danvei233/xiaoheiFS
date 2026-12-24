package domain

import (
	"strings"
	"time"
)

const (
	MaxPendingPurchases = 10
	MaxPurchaseUnits    = 100
	PurchaseLifetime    = 24 * time.Hour
)

func (o Order) PurchaseExpired(now time.Time) bool {
	return o.Status == OrderStatusPendingPayment && o.TotalAmount > 0 && strings.HasPrefix(o.OrderNo, "ORD-") && !o.CreatedAt.IsZero() && !o.CreatedAt.Add(PurchaseLifetime).After(now)
}
