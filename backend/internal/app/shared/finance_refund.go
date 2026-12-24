package shared

import (
	"context"
	"encoding/json"
	"strings"
)

// FinanceRefundStatement requires an exact match, including the final punctuation.
const FinanceRefundStatement = "我已确认魔方退款行为可能会带来资源和财产损失，我愿承担所有后果且此行为和小黑财务无关。"
const FinanceRefundDisabled = "魔方财务默认禁用退款，请先在售卖目录的商品类型中确认退款风险"

// FinanceRefundConsent belongs to a single upstream finance installation.
type FinanceRefundConsent struct {
	ForceEnableRefund  bool   `json:"force_enable_refund"`
	RefundConfirmation string `json:"refund_confirmation"`
}

// Confirmed never normalizes punctuation, spaces, or line endings.
func (c FinanceRefundConsent) Confirmed() bool {
	return c.ForceEnableRefund && c.RefundConfirmation == FinanceRefundStatement
}

// FinanceRefundAllowed fails closed when the stored configuration cannot be read.
func FinanceRefundAllowed(raw string) bool {
	var c FinanceRefundConsent
	return json.Unmarshal([]byte(raw), &c) == nil && c.Confirmed()
}

// CheckVPSRefund consults the active upstream binding for both requests and approvals.
func CheckVPSRefund(ctx context.Context, resolver interface {
	ClientForGoodsType(context.Context, int64) (AutomationClient, error)
}, goodsTypeID int64) error {
	if resolver == nil {
		return ErrForbidden
	}
	cli, err := resolver.ClientForGoodsType(ctx, goodsTypeID)
	if err != nil {
		return err
	}
	if cli == nil {
		return ErrForbidden
	}
	policy, ok := cli.(interface{ VPSRefundAllowed(context.Context) bool })
	if ok && !policy.VPSRefundAllowed(ctx) || !ok && strings.HasPrefix(Controller(cli), "mofang_openapi/") {
		return ErrForbidden
	}
	return nil
}
