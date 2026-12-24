package main

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"xiaoheiplay/pkg/paymentstatus"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func (p *payServer) VerifyNotify(_ context.Context, req *pluginv1.VerifyNotifyRequest) (*pluginv1.NotifyVerifyResult, error) {
	cfg, _, err := p.snapshot(req.GetMethod())
	if err != nil {
		return nil, err
	}
	raw := req.GetRaw()
	// Alipay posts the signed form. Legacy GET callbacks can only use the query.
	// Never merge an unsigned query into the signed body.
	var form string
	switch raw.GetMethod() {
	case http.MethodPost:
		form = string(raw.GetBody())
	case http.MethodGet:
		form = raw.GetRawQuery()
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid alipay notify method")
	}
	values, err := url.ParseQuery(form)
	if err != nil || values.Get("sign_type") != alipay.RSA2 || values.Get("sign") == "" {
		return nil, status.Error(codes.InvalidArgument, "invalid alipay notify form")
	}
	bm := gopay.BodyMap{}
	for k, v := range values {
		if k == "" || strings.ContainsAny(k, "&=") || len(v) != 1 {
			return nil, status.Error(codes.InvalidArgument, "invalid alipay notify fields")
		}
		bm.Set(k, v[0])
	}
	if ok, err := alipay.VerifySign(cfg.AliPublicKey, bm); err != nil || !ok {
		return nil, status.Error(codes.Unauthenticated, "invalid alipay notify signature")
	}
	if values.Get("app_id") != cfg.AppID || (cfg.SellerID != "" && values.Get("seller_id") != cfg.SellerID) {
		return nil, status.Error(codes.InvalidArgument, "alipay merchant mismatch")
	}
	orderNo, tradeNo := values.Get("out_trade_no"), values.Get("trade_no")
	ps := paymentstatus.AlipayTradeStatusToStatus(values.Get("trade_status"))
	amount, err := parseCents(values.Get("total_amount"))
	if err != nil || amount <= 0 || !matchTrade("", "", orderNo, tradeNo) ||
		ps == pluginv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED ||
		(values.Get("trans_currency") != "" && values.Get("trans_currency") != "CNY") {
		return nil, status.Error(codes.InvalidArgument, "invalid alipay trade")
	}
	// Partial refund notifications may still carry TRADE_SUCCESS.
	var refundFee int64
	if fee := values.Get("refund_fee"); fee != "" {
		refundFee, err = parseCents(fee)
		if err != nil || refundFee > amount {
			return nil, status.Error(codes.InvalidArgument, "invalid alipay refund fee")
		}
	}
	if values.Get("gmt_refund") != "" || refundFee > 0 {
		ps = pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED
	}
	var paidAt int64
	if v := values.Get("gmt_payment"); v != "" {
		when, err := time.ParseInLocation(time.DateTime, v, beijing)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid gmt_payment")
		}
		paidAt = when.Unix()
	}
	return &pluginv1.NotifyVerifyResult{
		Ok: true, OrderNo: orderNo, TradeNo: tradeNo, Amount: amount, Status: ps, PaidAtUnix: paidAt,
		Payer:   firstNonEmpty(values.Get("buyer_logon_id"), values.Get("buyer_id")),
		AckBody: "success", RawJson: tradeJSON(orderNo, tradeNo, values.Get("trade_status")),
	}, nil
}
