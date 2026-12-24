package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func validMethod(method string) bool {
	return method == "wxpay" || method == "alipay" || method == "qqpay"
}

// The legacy merchant API transmits a key. Only permit HTTPS or a local
// loopback test gateway, and never forward credentials across redirects.
func gatewayURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback())) {
		return nil, status.Error(codes.FailedPrecondition, "invalid EZPay gateway URL")
	}
	return u, nil
}

func callGateway(ctx context.Context, cfg config, endpoint string, form url.Values, out any) error {
	u, err := gatewayURL(endpoint)
	if err != nil {
		return err
	}
	timeout := cfg.TimeoutSec
	if timeout <= 0 || timeout > 60 {
		timeout = 10
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()
	method := http.MethodGet
	var body io.Reader
	if form != nil {
		method = http.MethodPost
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid gateway request")
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return status.FromContextError(ctx.Err()).Err()
		}
		// URL errors can contain the merchant key.
		return status.Error(codes.Unavailable, "EZPay request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return status.Errorf(codes.Unavailable, "EZPay HTTP %d", resp.StatusCode)
	}
	const maxBody = 1 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(data) > maxBody || json.Unmarshal(data, out) != nil {
		return status.Error(codes.FailedPrecondition, "invalid EZPay response")
	}
	return nil
}

func apiURL(cfg config) (*url.URL, error) {
	if cfg.QueryAPIURL != "" {
		return gatewayURL(cfg.QueryAPIURL)
	}
	submit, err := resolveSubmitURL(cfg)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "missing gateway URL")
	}
	u, err := gatewayURL(submit)
	if err != nil {
		return nil, err
	}
	return u.Parse("api.php")
}

type gatewayOrder struct {
	PID         json.Number    `json:"pid"`
	Type        string         `json:"type"`
	OrderNo     string         `json:"out_trade_no"`
	TradeNo     string         `json:"trade_no"`
	Money       json.Number    `json:"money"`
	Status      stringOrNumber `json:"status"`
	TradeStatus string         `json:"trade_status"`
}

// Some EZPay variants encode status as an integer, others as text.
type stringOrNumber string

func (v *stringOrNumber) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, (*string)(v))
	}
	*v = stringOrNumber(data)
	return nil
}

func (p *payServer) QueryPayment(ctx context.Context, req *pluginv1.QueryPaymentRpcRequest) (*pluginv1.PaymentQueryResponse, error) {
	if !validMethod(req.GetMethod()) || strings.TrimSpace(req.GetOrderNo()) == "" {
		return nil, status.Error(codes.InvalidArgument, "method and merchant order required")
	}
	cfg := p.core.config()
	if cfg.MerchantKey == "" || cfg.PID == "" {
		return nil, status.Error(codes.FailedPrecondition, "missing credentials")
	}
	u, err := apiURL(cfg)
	if err != nil {
		return nil, err
	}
	var order gatewayOrder
	switch {
	case path.Base(u.Path) == "api.php":
		query := url.Values{"act": {"order"}, "pid": {cfg.PID}, "key": {cfg.MerchantKey}}
		if req.TradeNo != "" {
			query.Set("trade_no", req.TradeNo)
		} else {
			query.Set("out_trade_no", req.OrderNo)
		}
		u.RawQuery = query.Encode()
		var result struct {
			Code json.Number `json:"code"`
			gatewayOrder
		}
		if err := callGateway(ctx, cfg, u.String(), nil, &result); err != nil {
			return nil, err
		}
		if result.Code != "1" {
			return nil, status.Error(codes.FailedPrecondition, "order query rejected")
		}
		order = result.gatewayOrder
	case strings.HasSuffix(u.Path, "/api/findorder"):
		form := url.Values{"type": {"1"}, "order_no": {req.OrderNo}}
		var result struct {
			Code json.Number    `json:"code"`
			Data []gatewayOrder `json:"data"`
		}
		if err := callGateway(ctx, cfg, u.String(), form, &result); err != nil {
			return nil, err
		}
		if result.Code != "200" || len(result.Data) != 1 {
			return nil, status.Error(codes.FailedPrecondition, "ambiguous order query")
		}
		order = result.Data[0]
	default:
		return nil, status.Error(codes.FailedPrecondition, "unsupported query URL")
	}
	if order.PID.String() != cfg.PID || order.Type != req.Method || order.OrderNo != req.OrderNo || strings.TrimSpace(order.TradeNo) == "" || (req.TradeNo != "" && order.TradeNo != req.TradeNo) {
		return nil, status.Error(codes.FailedPrecondition, "EZPay order mismatch")
	}
	amount, err := parseMoneyToCentsStrict(order.Money.String())
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "invalid EZPay order amount")
	}
	state := pluginv1.PaymentStatus_PAYMENT_STATUS_PENDING
	if order.Status == "" && order.TradeStatus == "TRADE_SUCCESS" {
		order.Status = "1"
	}
	switch order.Status {
	case "1", "TRADE_SUCCESS":
		state = pluginv1.PaymentStatus_PAYMENT_STATUS_PAID
	case "0":
	default:
		return nil, status.Error(codes.FailedPrecondition, "unrecognized EZPay status")
	}
	if order.TradeStatus != "" && (order.TradeStatus != "TRADE_SUCCESS" || state != pluginv1.PaymentStatus_PAYMENT_STATUS_PAID) {
		return nil, status.Error(codes.FailedPrecondition, "inconsistent EZPay status")
	}
	return &pluginv1.PaymentQueryResponse{Ok: true, TradeNo: order.TradeNo, Amount: amount, Status: state}, nil
}

func (p *payServer) Refund(ctx context.Context, req *pluginv1.RefundRpcRequest) (*pluginv1.RefundResponse, error) {
	cfg := p.core.config()
	if !cfg.RefundEnabled {
		return nil, status.Error(codes.Unimplemented, "EZPay refund disabled")
	}
	if !validMethod(req.GetMethod()) || strings.TrimSpace(req.GetRefundNo()) == "" || strings.TrimSpace(req.GetOrderNo()) == "" || req.Amount <= 0 || req.Amount > req.TotalAmount {
		return nil, status.Error(codes.InvalidArgument, "invalid refund")
	}
	if cfg.MerchantKey == "" || cfg.PID == "" {
		return nil, status.Error(codes.FailedPrecondition, "missing credentials")
	}
	// Refund uses the merchant PHP API, independent of optional findorder.
	cfg.QueryAPIURL = ""
	u, err := apiURL(cfg)
	if err != nil {
		return nil, err
	}
	u.RawQuery = "act=refund"
	money, _ := centsToYuanString(req.Amount)
	form := url.Values{"pid": {cfg.PID}, "key": {cfg.MerchantKey}, "money": {money}}
	if req.TradeNo != "" {
		form.Set("trade_no", req.TradeNo)
	} else {
		form.Set("out_trade_no", req.OrderNo)
	}
	// This endpoint does not accept an idempotency key. Never retry on timeout.
	var result struct {
		Code    json.Number `json:"code"`
		UID     json.Number `json:"uid"`
		PID     json.Number `json:"pid"`
		TradeNo *string     `json:"trade_no"`
		OrderNo *string     `json:"out_trade_no"`
		Money   json.Number `json:"money"`
	}
	if err := callGateway(ctx, cfg, u.String(), form, &result); err != nil {
		return nil, err
	}
	if result.Code != "0" {
		return nil, status.Error(codes.FailedPrecondition, "EZPay refund rejected")
	}
	// Legacy gateways return only code/msg. Check all echoed payment data
	// when present. The gateway generates its own refund_no for this API.
	if (result.UID != "" && result.UID.String() != cfg.PID) ||
		(result.PID != "" && result.PID.String() != cfg.PID) ||
		(result.OrderNo != nil && *result.OrderNo != req.OrderNo) ||
		(result.TradeNo != nil && req.TradeNo != "" && *result.TradeNo != req.TradeNo) {
		return nil, status.Error(codes.FailedPrecondition, "EZPay refund order mismatch, reconcile before retrying")
	}
	if result.Money != "" {
		amount, err := parseMoneyToCentsStrict(result.Money.String())
		if err != nil || amount != req.Amount {
			return nil, status.Error(codes.FailedPrecondition, "EZPay refund amount mismatch, reconcile before retrying")
		}
	}
	return &pluginv1.RefundResponse{Ok: true, RefundNo: req.RefundNo, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED}, nil
}
