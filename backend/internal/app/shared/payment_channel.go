package shared

import "context"

// PaymentCapabilities reports operations supported by the configured channel.
type PaymentCapabilities struct {
	Query  bool `json:"query"`
	Close  bool `json:"close"`
	Refund bool `json:"refund"`
}

// PaymentQueryRequest identifies a single attempt, not the parent order.
type PaymentQueryRequest struct{ OrderNo, TradeNo string }
type PaymentQueryResult struct {
	Status, TradeNo string
	Amount          int64
}
type PaymentRefundRequest struct {
	OrderNo, TradeNo, RefundNo, Reason string
	Amount, TotalAmount                int64
}
type PaymentRefundResult struct{ RefundNo, Status string }

// SettlementProvider is optional so existing payment adapters still work.
type SettlementProvider interface {
	PaymentProvider
	Capabilities() PaymentCapabilities
	QueryPayment(context.Context, PaymentQueryRequest) (PaymentQueryResult, error)
	ClosePayment(context.Context, PaymentQueryRequest) (PaymentQueryResult, error)
	Refund(context.Context, PaymentRefundRequest) (PaymentRefundResult, error)
}
