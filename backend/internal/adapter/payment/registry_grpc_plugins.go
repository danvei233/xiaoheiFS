package payment

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	plugins "xiaoheiplay/internal/adapter/plugins/core"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type paymentPluginManager interface {
	List(context.Context) ([]plugins.ListItem, error)
	GetPaymentClient(category, pluginID, instanceID string) (pluginv1.PaymentServiceClient, bool)
}

type grpcPaymentProvider struct {
	client         pluginv1.PaymentServiceClient
	pluginID       string
	method         string
	name           string
	caps           appshared.PaymentCapabilities
	settlementOnly bool
}

var _ appshared.SettlementProvider = (*grpcPaymentProvider)(nil)

func (p *grpcPaymentProvider) Key() string { return p.pluginID + "." + p.method }
func (p *grpcPaymentProvider) Name() string {
	switch p.Key() {
	case "ezpay.alipay":
		return "支付宝（易支付）"
	case "ezpay.wxpay":
		return "微信支付（易支付）"
	case "ezpay.qqpay":
		return "QQ 钱包（易支付）"
	case "alipay_open.alipay_wap":
		return "支付宝（手机网站）"
	case "alipay_open.alipay_page":
		return "支付宝（电脑网站）"
	case "alipay_open.alipay_precreate":
		return "支付宝扫码"
	case "wechatpay_v3.wechat_native":
		return "微信扫码"
	case "wechatpay_v3.wechat_jsapi":
		return "微信内支付"
	case "wechatpay_v3.wechat_h5":
		return "微信支付（手机网站）"
	}
	if p.name == "" {
		return p.Key()
	}
	return p.name + " / " + p.method
}
func (p *grpcPaymentProvider) SchemaJSON() string {
	if p.Key() == "wechatpay_v3.wechat_jsapi" {
		return `{"type":"object","properties":{"openid":{"type":"string","title":"微信 OpenID"}},"required":["openid"]}`
	}
	return ""
}
func (p *grpcPaymentProvider) Capabilities() appshared.PaymentCapabilities { return p.caps }

// Plugin messages may contain gateway URLs, credentials or raw HTTP responses.
// Propagate the error class without exposing the vendor's payload.
func paymentRPCError(op string, err error) error {
	switch status.Code(err) {
	case codes.Unimplemented:
		return appshared.ErrNotSupported
	case codes.InvalidArgument:
		return fmt.Errorf("payment %s: %w", op, appshared.ErrInvalidInput)
	case codes.Canceled:
		return fmt.Errorf("payment %s: %w", op, context.Canceled)
	case codes.DeadlineExceeded:
		return fmt.Errorf("payment %s: %w", op, context.DeadlineExceeded)
	case codes.OK:
		return fmt.Errorf("payment %s rejected by plugin", op)
	default:
		return fmt.Errorf("payment %s failed (%s)", op, status.Code(err))
	}
}

func (p *grpcPaymentProvider) CreatePayment(ctx context.Context, req appshared.PaymentCreateRequest) (appshared.PaymentCreateResult, error) {
	if p.settlementOnly {
		return appshared.PaymentCreateResult{}, appshared.ErrForbidden
	}
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	resp, err := p.client.CreatePayment(cctx, &pluginv1.CreatePaymentRpcRequest{Method: p.method, Request: &pluginv1.PaymentCreateRequest{
		OrderNo:   req.OrderNo,
		UserId:    fmt.Sprintf("%d", req.UserID),
		Amount:    req.Amount,
		Currency:  req.Currency,
		Subject:   req.Subject,
		ReturnUrl: req.ReturnURL,
		NotifyUrl: req.NotifyURL,
		Extra:     req.Extra,
	}})
	// The bundled plugins return InvalidArgument only for local validation,
	// before transmitting a payment. Third-party errors remain indeterminate.
	if status.Code(err) == codes.InvalidArgument && (p.pluginID == "alipay_open" || p.pluginID == "wechatpay_v3" || p.pluginID == "ezpay") {
		return appshared.PaymentCreateResult{}, domain.ErrCheckoutRejected
	}
	if err != nil || !resp.GetOk() {
		return appshared.PaymentCreateResult{}, paymentRPCError("create", err)
	}
	if merchantNo := resp.Extra["out_trade_no"]; merchantNo != "" && merchantNo != req.OrderNo {
		return appshared.PaymentCreateResult{}, fmt.Errorf("payment reference mismatch: %w", appshared.ErrInvalidInput)
	}
	return appshared.PaymentCreateResult{TradeNo: resp.TradeNo, PayURL: resp.PayUrl, Extra: resp.Extra}, nil
}

func (p *grpcPaymentProvider) VerifyNotify(ctx context.Context, req appshared.RawHTTPRequest) (appshared.PaymentNotifyResult, error) {
	headers := map[string]*pluginv1.StringList{}
	for k, v := range req.Headers {
		headers[k] = &pluginv1.StringList{Values: slices.Clone(v)}
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := p.client.VerifyNotify(cctx, &pluginv1.VerifyNotifyRequest{Method: p.method, Raw: &pluginv1.RawHttpRequest{
		Method: req.Method, Path: req.Path, RawQuery: req.RawQuery, Headers: headers, Body: req.Body,
	}})
	if err != nil || !resp.GetOk() {
		return appshared.PaymentNotifyResult{}, paymentRPCError("notify", err)
	}
	state := paymentStatus(resp.Status)
	if state == "" || strings.TrimSpace(resp.OrderNo) == "" || strings.TrimSpace(resp.TradeNo) == "" || resp.Amount <= 0 {
		return appshared.PaymentNotifyResult{}, appshared.ErrInvalidInput
	}
	return appshared.PaymentNotifyResult{
		OrderNo: resp.OrderNo, TradeNo: resp.TradeNo, Amount: resp.Amount,
		Status: state, Paid: state == "paid", AckBody: resp.AckBody,
		Raw: map[string]string{"order_no": resp.OrderNo},
	}, nil
}

func (p *grpcPaymentProvider) QueryPayment(ctx context.Context, req appshared.PaymentQueryRequest) (appshared.PaymentQueryResult, error) {
	if !p.caps.Query {
		return appshared.PaymentQueryResult{}, appshared.ErrNotSupported
	}
	return p.paymentState(ctx, "query", req)
}

func (p *grpcPaymentProvider) ClosePayment(ctx context.Context, req appshared.PaymentQueryRequest) (appshared.PaymentQueryResult, error) {
	if !p.caps.Close {
		return appshared.PaymentQueryResult{}, appshared.ErrNotSupported
	}
	return p.paymentState(ctx, "close", req)
}

func (p *grpcPaymentProvider) paymentState(ctx context.Context, op string, req appshared.PaymentQueryRequest) (appshared.PaymentQueryResult, error) {
	if strings.TrimSpace(req.OrderNo) == "" {
		return appshared.PaymentQueryResult{}, appshared.ErrInvalidInput
	}
	call := p.client.QueryPayment
	if op == "close" {
		call = p.client.ClosePayment
	}
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	resp, err := call(cctx, &pluginv1.QueryPaymentRpcRequest{Method: p.method, OrderNo: req.OrderNo, TradeNo: req.TradeNo})
	if err != nil || !resp.GetOk() {
		return appshared.PaymentQueryResult{}, paymentRPCError(op, err)
	}
	state := paymentStatus(resp.Status)
	if state == "" || (req.TradeNo != "" && resp.TradeNo != "" && req.TradeNo != resp.TradeNo) || (state == "paid" && (resp.Amount <= 0 || strings.TrimSpace(resp.TradeNo) == "")) {
		return appshared.PaymentQueryResult{}, appshared.ErrInvalidInput
	}
	return appshared.PaymentQueryResult{Status: state, TradeNo: resp.TradeNo, Amount: resp.Amount}, nil
}

func (p *grpcPaymentProvider) Refund(ctx context.Context, req appshared.PaymentRefundRequest) (appshared.PaymentRefundResult, error) {
	if !p.caps.Refund {
		return appshared.PaymentRefundResult{}, appshared.ErrNotSupported
	}
	if strings.TrimSpace(req.OrderNo) == "" || strings.TrimSpace(req.RefundNo) == "" || req.Amount <= 0 || req.Amount > req.TotalAmount {
		return appshared.PaymentRefundResult{}, appshared.ErrInvalidInput
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	resp, err := p.client.Refund(cctx, &pluginv1.RefundRpcRequest{
		Method: p.method, OrderNo: req.OrderNo, TradeNo: req.TradeNo,
		RefundNo: req.RefundNo, Amount: req.Amount, TotalAmount: req.TotalAmount, Reason: req.Reason,
	})
	if err != nil || !resp.GetOk() {
		return appshared.PaymentRefundResult{}, paymentRPCError("refund", err)
	}
	state := paymentStatus(resp.Status)
	if resp.RefundNo != req.RefundNo || (state != "refunded" && state != "refunding") {
		return appshared.PaymentRefundResult{}, appshared.ErrInvalidInput
	}
	return appshared.PaymentRefundResult{RefundNo: resp.RefundNo, Status: state}, nil
}

func paymentStatus(s pluginv1.PaymentStatus) string {
	switch s {
	case pluginv1.PaymentStatus_PAYMENT_STATUS_PENDING:
		return "pending"
	case pluginv1.PaymentStatus_PAYMENT_STATUS_PAID:
		return "paid"
	case pluginv1.PaymentStatus_PAYMENT_STATUS_FAILED:
		return "failed"
	case pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED:
		return "closed"
	case pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDING:
		return "refunding"
	case pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED:
		return "refunded"
	default:
		return ""
	}
}

func (r *Registry) grpcProviders(ctx context.Context, includeDisabled bool) []appshared.PaymentProvider {
	items, err := r.grpcPlugins.List(ctx)
	if err != nil {
		return nil
	}
	var out []appshared.PaymentProvider
	for _, it := range items {
		cap := it.Capabilities.Capabilities.Payment
		if it.Category != "payment" || !it.Enabled || !it.Loaded || it.InstanceID != plugins.DefaultInstanceID || cap == nil {
			continue
		}
		states, err := r.pluginPaymentMethodEnabledMap(ctx, it)
		if err != nil {
			continue
		}
		client, ok := r.grpcPlugins.GetPaymentClient(it.Category, it.PluginID, it.InstanceID)
		if !ok {
			continue
		}
		for _, m := range cap.Methods {
			if m == "" || strings.TrimSpace(m) != m || strings.Contains(m, ".") {
				continue
			}
			enabled, known := states[m]
			if known && !enabled && !includeDisabled {
				continue
			}
			out = append(out, newGRPCPaymentProvider(it, client, m, known && !enabled))
		}
	}
	return out
}

func (r *Registry) grpcProviderByKey(ctx context.Context, key string, settlement bool) (appshared.PaymentProvider, error) {
	pluginID, method, found := strings.Cut(key, ".")
	if !found || method == "" || pluginID == "" || strings.Contains(method, ".") {
		return nil, appshared.ErrNotFound
	}
	items, err := r.grpcPlugins.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list payment plugins: %w", err)
	}
	for _, it := range items {
		cap := it.Capabilities.Capabilities.Payment
		if it.Category != "payment" || !it.Enabled || it.InstanceID != plugins.DefaultInstanceID || it.PluginID != pluginID || cap == nil || !slices.Contains(cap.Methods, method) {
			continue
		}
		if !settlement {
			states, err := r.pluginPaymentMethodEnabledMap(ctx, it)
			if err != nil {
				return nil, fmt.Errorf("load payment methods: %w", err)
			}
			if enabled, known := states[method]; known && !enabled {
				return nil, appshared.ErrForbidden
			}
		}
		if !it.Loaded {
			return nil, appshared.ErrForbidden
		}
		client, ok := r.grpcPlugins.GetPaymentClient(it.Category, it.PluginID, it.InstanceID)
		if !ok {
			return nil, appshared.ErrForbidden
		}
		return newGRPCPaymentProvider(it, client, method, settlement), nil
	}
	return nil, appshared.ErrNotFound
}

func newGRPCPaymentProvider(it plugins.ListItem, client pluginv1.PaymentServiceClient, method string, settlement bool) *grpcPaymentProvider {
	cap := it.Capabilities.Capabilities.Payment
	return &grpcPaymentProvider{
		client: client, pluginID: it.PluginID, method: method, name: it.Name, settlementOnly: settlement,
		caps: appshared.PaymentCapabilities{Query: cap.Query, Close: cap.Close, Refund: cap.Refund},
	}
}

func (r *Registry) pluginPaymentMethodEnabledMap(ctx context.Context, it plugins.ListItem) (map[string]bool, error) {
	if r.methodRepo == nil {
		return nil, nil
	}
	items, err := r.methodRepo.ListPluginPaymentMethods(ctx, it.Category, it.PluginID, it.InstanceID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(items))
	for _, state := range items {
		out[state.Method] = state.Enabled
	}
	return out, nil
}
