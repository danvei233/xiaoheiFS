package domain

import "errors"

var (
	ErrPaymentUnconfirmed = errors.New("原支付单状态尚未确认，请稍后查单，勿重复付款")
	ErrPaymentReview      = errors.New("该笔交易需要人工核对，请联系管理员")
	ErrCheckoutRejected   = errors.New("支付参数不完整，请检查站点地址和渠道配置")
)

// PaymentAttempt tracks a single provider checkout, independent of the
// commercial order, wallet ledger, and provisioning workflow.
type PaymentAttempt struct {
	ID         int64
	Scene      string
	TargetID   int64
	UserID     int64
	PaymentID  int64
	Method     string
	MerchantNo string
	TradeNo    string
	Amount     int64
	Currency   string
	Status     string
	Payload    string
	ExpiresAt  int64
	NextCheck  int64
	Created    int64
}

// PaymentException is a receipt that cannot safely be applied automatically.
// Amount is in minor units. The payload never contains a checkout URL or keys.
type PaymentException struct {
	ID         int64  `json:"id"`
	Scene      string `json:"scene"`
	TargetID   int64  `json:"target_id"`
	Method     string `json:"method"`
	MerchantNo string `json:"merchant_no"`
	TradeNo    string `json:"trade_no"`
	Amount     int64  `json:"amount_cents"`
	Reason     string `json:"reason"`
	Status     string `json:"status"`
	RefundNo   string `json:"refund_no"`
	AdminID    int64  `json:"admin_id"`
	Created    int64  `json:"created_at"`
}
