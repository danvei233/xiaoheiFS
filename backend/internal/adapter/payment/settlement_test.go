package payment

import (
	"context"
	"errors"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	plugins "xiaoheiplay/internal/adapter/plugins/core"
	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type fixturePayments struct {
	pluginv1.PaymentServiceClient
	ports.PluginPaymentMethodRepository
	disabled bool
	query    *pluginv1.QueryPaymentRpcRequest
	refund   *pluginv1.RefundRpcRequest
	closed   bool
	result   *pluginv1.PaymentQueryResponse
	notify   *pluginv1.NotifyVerifyResult
	err      error
}

func (f *fixturePayments) List(context.Context) ([]plugins.ListItem, error) {
	item := plugins.ListItem{Category: "payment", PluginID: "wechatpay_v3", InstanceID: plugins.DefaultInstanceID, Enabled: true, Loaded: true}
	item.Capabilities.Capabilities.Payment = &shared.PluginPaymentCapability{Methods: []string{"wechat_jsapi"}, Query: true, Close: true, Refund: true}
	return []plugins.ListItem{item}, nil
}
func (f *fixturePayments) GetPaymentClient(category, id, instance string) (pluginv1.PaymentServiceClient, bool) {
	return f, category == "payment" && id == "wechatpay_v3" && instance == plugins.DefaultInstanceID
}
func (f *fixturePayments) ListPluginPaymentMethods(context.Context, string, string, string) ([]domain.PluginPaymentMethod, error) {
	return []domain.PluginPaymentMethod{{Method: "wechat_jsapi", Enabled: !f.disabled}}, nil
}
func (f *fixturePayments) QueryPayment(_ context.Context, req *pluginv1.QueryPaymentRpcRequest, _ ...grpc.CallOption) (*pluginv1.PaymentQueryResponse, error) {
	f.query = req
	return f.result, f.err
}
func (f *fixturePayments) ClosePayment(_ context.Context, req *pluginv1.QueryPaymentRpcRequest, _ ...grpc.CallOption) (*pluginv1.PaymentQueryResponse, error) {
	f.query = req
	f.closed = true
	return f.result, f.err
}
func (f *fixturePayments) Refund(_ context.Context, req *pluginv1.RefundRpcRequest, _ ...grpc.CallOption) (*pluginv1.RefundResponse, error) {
	f.refund = req
	return &pluginv1.RefundResponse{Ok: true, RefundNo: req.RefundNo, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDING}, f.err
}
func (f *fixturePayments) VerifyNotify(_ context.Context, req *pluginv1.VerifyNotifyRequest, _ ...grpc.CallOption) (*pluginv1.NotifyVerifyResult, error) {
	return f.notify, f.err
}

func TestSettlementRoutesOnlyToConfiguredMethod(t *testing.T) {
	ctx := t.Context()
	f := &fixturePayments{}
	r := &Registry{grpcPlugins: f, methodRepo: f}
	key := "wechatpay_v3.wechat_jsapi"
	p, err := r.GetProvider(ctx, key)
	if err != nil || !strings.Contains(p.SchemaJSON(), "openid") {
		t.Fatalf("missing checkout fields %v", err)
	}
	if _, err := r.GetProvider(ctx, "wechatpay_v3.unlisted"); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("unknown method %v", err)
	}
	f.disabled = true
	if _, err := r.GetProvider(ctx, key); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("disabled method %v", err)
	}
	p, err = r.GetSettlementProvider(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.CreatePayment(ctx, shared.PaymentCreateRequest{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("settlement must not allow creation %v", err)
	}
	channel := p.(shared.SettlementProvider)
	if caps := channel.Capabilities(); !caps.Query || !caps.Close || !caps.Refund {
		t.Fatalf("missing capabilities %v", caps)
	}
	req := shared.PaymentQueryRequest{OrderNo: "M1", TradeNo: "T1"}
	f.result = &pluginv1.PaymentQueryResponse{Ok: true, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_PAID, TradeNo: "T1", Amount: 321}
	got, err := channel.QueryPayment(ctx, req)
	if err != nil || got.Status != "paid" || got.Amount != 321 || got.TradeNo != "T1" || f.query.OrderNo != "M1" || f.query.TradeNo != "T1" || f.query.Method != "wechat_jsapi" {
		t.Fatalf("query %v %v %v", got, f.query, err)
	}
	f.result.Status = pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED
	got, err = channel.ClosePayment(ctx, req)
	if err != nil || got.Status != "closed" || !f.closed || f.query.OrderNo != "M1" || f.query.TradeNo != "T1" || f.query.Method != "wechat_jsapi" {
		t.Fatalf("close %v %v %v", got, f.query, err)
	}
	result, err := channel.Refund(ctx, shared.PaymentRefundRequest{OrderNo: "M1", TradeNo: "T1", RefundNo: "R1", TotalAmount: 321, Amount: 123, Reason: "test"})
	if err != nil || result.Status != "refunding" || result.RefundNo != "R1" || f.refund.TotalAmount != 321 || f.refund.Amount != 123 || f.refund.OrderNo != "M1" || f.refund.TradeNo != "T1" || f.refund.Method != "wechat_jsapi" {
		t.Fatalf("refund %v %v %v", result, f.refund, err)
	}
}

func TestSettlementFailsClosed(t *testing.T) {
	ctx := t.Context()
	f := &fixturePayments{}
	r := &Registry{grpcPlugins: f}
	p, err := r.GetProvider(ctx, "wechatpay_v3.wechat_jsapi")
	if err != nil {
		t.Fatal(err)
	}
	channel := p.(shared.SettlementProvider)
	req := shared.PaymentQueryRequest{OrderNo: "M1", TradeNo: "T1"}
	for _, v := range []*pluginv1.PaymentQueryResponse{nil, {Ok: false, Error: "fake-secret"}, {Ok: true}, {Ok: true, TradeNo: "T2", Amount: 100, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_PAID}, {Ok: true, TradeNo: "T1", Amount: 0, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_PAID}} {
		f.result = v
		if _, err := channel.QueryPayment(ctx, req); err == nil || strings.Contains(err.Error(), "fake-secret") {
			t.Fatalf("query failure %v %v", v, err)
		}
	}
	f.err = status.Error(codes.Unimplemented, "fake-secret")
	if _, err := channel.ClosePayment(ctx, req); !errors.Is(err, shared.ErrNotSupported) {
		t.Fatalf("unsupported close %v", err)
	}
	f.notify = &pluginv1.NotifyVerifyResult{Ok: true, OrderNo: "M1", TradeNo: "T1", Amount: 100, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_PAID, AckBody: "success"}
	if got, err := p.VerifyNotify(ctx, shared.RawHTTPRequest{}); err == nil || got.AckBody != "" || strings.Contains(err.Error(), "fake-secret") {
		t.Fatalf("failure ack %v %v", got, err)
	}
	f.err = nil
	if got, err := p.VerifyNotify(ctx, shared.RawHTTPRequest{}); err != nil || got.AckBody != "success" || !got.Paid {
		t.Fatalf("notify %v %v", got, err)
	}
}

func (f *fixturePayments) CreatePayment(_ context.Context, req *pluginv1.CreatePaymentRpcRequest, _ ...grpc.CallOption) (*pluginv1.PaymentCreateResponse, error) {
	return &pluginv1.PaymentCreateResponse{Ok: true, TradeNo: "G1", Extra: map[string]string{"out_trade_no": "M1", "pay_kind": req.Method}}, nil
}

func TestMerchantIdentityAndAuthenticatedNonpayment(t *testing.T) {
	f := &fixturePayments{}
	r := &Registry{grpcPlugins: f}
	p, err := r.GetProvider(t.Context(), "wechatpay_v3.wechat_jsapi")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.CreatePayment(t.Context(), shared.PaymentCreateRequest{OrderNo: "M2"}); err == nil {
		t.Fatal("accepted changed merchant reference")
	}
	created, err := p.CreatePayment(t.Context(), shared.PaymentCreateRequest{OrderNo: "M1"})
	if err != nil || created.TradeNo != "G1" || created.Extra["pay_kind"] != "wechat_jsapi" {
		t.Fatalf("created %v %v", created, err)
	}
	f.notify = &pluginv1.NotifyVerifyResult{Ok: true, OrderNo: "M1", TradeNo: "G1", Amount: 123, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED, AckBody: "success"}
	got, err := p.VerifyNotify(t.Context(), shared.RawHTTPRequest{})
	if err != nil || got.Paid || got.AckBody != "success" || got.Status != "refunded" {
		t.Fatalf("refund notice %v %v", got, err)
	}
	f.notify.Status = pluginv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED
	if got, err := p.VerifyNotify(t.Context(), shared.RawHTTPRequest{}); err == nil || got.AckBody != "" {
		t.Fatalf("invalid status ack %v %v", got, err)
	}
}
