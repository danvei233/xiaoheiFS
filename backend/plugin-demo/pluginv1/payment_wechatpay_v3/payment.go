package main

import (
	"cmp"
	"context"
	"encoding/json"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-pay/gopay"
	wechat "github.com/go-pay/gopay/wechat/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"xiaoheiplay/internal/pkg/money"
	"xiaoheiplay/pkg/paymentstatus"
	pluginv1 "xiaoheiplay/plugin/v1"
)

var (
	orderNumber  = regexp.MustCompile(`^[A-Za-z0-9_*-]{1,32}$`)
	refundNumber = regexp.MustCompile(`^[A-Za-z0-9_*-]{1,64}$`)
	tradeTypes   = map[string]string{"wechat_native": "NATIVE", "wechat_jsapi": "JSAPI", "wechat_h5": "MWEB"}
)

// GoPay returns non-2xx gateway failures with a nil error. Check the status
// and the signature of the original response before trusting any result.
func (g *gateway) validResponse(code int, si *wechat.SignInfo) bool {
	return code == wechat.Success && g.validSignature(si)
}

func (g *gateway) validSignature(si *wechat.SignInfo) bool {
	if si == nil || si.HeaderNonce == "" || si.HeaderSignature == "" || g.keys[si.HeaderSerial] == nil {
		return false
	}
	ts, err := strconv.ParseInt(si.HeaderTimestamp, 10, 64)
	now := time.Now().Unix()
	if err != nil || ts < now-300 || ts > now+300 {
		return false
	}
	return wechat.V3VerifySignByPK(si.HeaderTimestamp, si.HeaderNonce, si.SignBody, si.HeaderSignature, g.keys[si.HeaderSerial]) == nil
}

func expiryTime(raw string) (time.Time, error) {
	now := time.Now()
	if raw == "" {
		return now.Add(15 * time.Minute).Truncate(time.Second), nil
	}
	ts, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || ts <= now.Unix() || ts > now.Add(15*24*time.Hour).Unix() {
		return time.Time{}, status.Error(codes.InvalidArgument, "invalid expires_at")
	}
	return time.Unix(ts, 0), nil
}

func (p *payServer) CreatePayment(ctx context.Context, req *pluginv1.CreatePaymentRpcRequest) (*pluginv1.PaymentCreateResponse, error) {
	method := req.GetMethod()
	g, err := p.gateway(method)
	if err != nil {
		return nil, err
	}
	in := req.GetRequest()
	// Enforce the prepay minimum only on new orders. Keep historical
	// transaction lookups and settlement compatible with existing identifiers.
	if len(in.GetOrderNo()) < 6 || !orderNumber.MatchString(in.GetOrderNo()) {
		return nil, status.Error(codes.InvalidArgument, "WeChat merchant order number must be 6-32 valid characters")
	}
	if in.GetAmount() <= 0 || cmp.Or(in.GetCurrency(), "CNY") != "CNY" {
		return nil, status.Error(codes.InvalidArgument, "positive CNY amount required")
	}
	notifyURL := cmp.Or(strings.TrimSpace(in.NotifyUrl), g.cfg.DefaultNotifyURL)
	returnURL := cmp.Or(strings.TrimSpace(in.ReturnUrl), g.cfg.DefaultReturnURL)
	if !validURL(notifyURL) || returnURL != "" && !validURL(returnURL) {
		return nil, status.Error(codes.InvalidArgument, "invalid notify_url or return_url")
	}
	expires, err := expiryTime(in.Extra["expires_at"])
	if err != nil {
		return nil, err
	}
	// The cashier reuses the URL until expires_at. WeChat H5 URLs last only five minutes.
	if method == "wechat_h5" {
		if limit := time.Now().Add(5 * time.Minute).Truncate(time.Second); expires.After(limit) {
			expires = limit
		}
	}
	bm := gopay.BodyMap{
		"appid": g.cfg.AppID, "mchid": g.cfg.MchID, "out_trade_no": in.OrderNo,
		"description": cmp.Or(strings.TrimSpace(in.Subject), in.OrderNo), "attach": in.OrderNo,
		"notify_url": notifyURL, "time_expire": expires.In(time.FixedZone("CST", 8*3600)).Format(time.RFC3339),
		"amount": gopay.BodyMap{"total": in.Amount, "currency": "CNY"},
	}
	extra := map[string]string{"amount_yuan": money.FormatCents(in.Amount), "return_url": returnURL, "expires_at": strconv.FormatInt(expires.Unix(), 10)}
	result := &pluginv1.PaymentCreateResponse{Ok: true, Extra: extra}
	switch method {
	case "wechat_native":
		r, err := g.client.V3TransactionNative(ctx, bm)
		if err != nil || !g.validResponse(r.Code, r.SignInfo) || r.Response.CodeUrl == "" {
			return nil, status.Error(codes.Unavailable, "WeChat Native prepay failed")
		}
		result.PayUrl = r.Response.CodeUrl
		extra["code_url"] = result.PayUrl
		extra["qr_code"] = result.PayUrl
		extra["pay_kind"] = "qr"
		extra["instructions"] = "请使用微信扫码支付"
	case "wechat_jsapi":
		openID := strings.TrimSpace(in.Extra["openid"])
		if openID == "" {
			return nil, status.Error(codes.InvalidArgument, "extra.openid required for wechat_jsapi")
		}
		bm.Set("payer", gopay.BodyMap{"openid": openID})
		r, err := g.client.V3TransactionJsapi(ctx, bm)
		if err != nil || !g.validResponse(r.Code, r.SignInfo) || r.Response.PrepayId == "" {
			return nil, status.Error(codes.Unavailable, "WeChat JSAPI prepay failed")
		}
		params, err := g.client.PaySignOfJSAPI(g.cfg.AppID, r.Response.PrepayId)
		if err != nil {
			return nil, status.Error(codes.Internal, "WeChat JSAPI signing failed")
		}
		encoded, _ := json.Marshal(params)
		extra["jsapi"] = string(encoded)
		extra["jsapi_params_json"] = string(encoded)
		extra["pay_kind"] = "jsapi"
		extra["instructions"] = "请在微信中发起支付"
	case "wechat_h5":
		ip := net.ParseIP(cmp.Or(in.Extra["client_ip"], in.Extra["payer_client_ip"]))
		if ip == nil {
			return nil, status.Error(codes.InvalidArgument, "valid extra.client_ip required for wechat_h5")
		}
		bm.Set("scene_info", gopay.BodyMap{"payer_client_ip": ip.String(), "h5_info": gopay.BodyMap{"type": "Wap"}})
		r, err := g.client.V3TransactionH5(ctx, bm)
		if err != nil || !g.validResponse(r.Code, r.SignInfo) || !validURL(r.Response.H5Url) || !strings.HasPrefix(r.Response.H5Url, "https://") {
			return nil, status.Error(codes.Unavailable, "WeChat H5 prepay failed")
		}
		result.PayUrl = r.Response.H5Url
		if returnURL != "" {
			sep := "?"
			if strings.Contains(result.PayUrl, "?") {
				sep = "&"
			}
			result.PayUrl += sep + "redirect_url=" + url.QueryEscape(returnURL)
		}
		extra["pay_kind"] = "redirect"
		extra["instructions"] = "请在手机浏览器中打开微信支付"
	}
	extra["pay_type"] = extra["pay_kind"]
	return result, nil
}

// WeChat may omit amount and trade_type on an unpaid order.
func (g *gateway) validTransaction(tx *wechat.QueryOrder, method string) bool {
	if tx.TradeState != strings.ToUpper(strings.TrimSpace(tx.TradeState)) {
		return false
	}
	if tx.Appid != g.cfg.AppID || tx.Mchid != g.cfg.MchID || !orderNumber.MatchString(tx.OutTradeNo) {
		return false
	}
	if tx.TradeType != "" && tx.TradeType != tradeTypes[method] {
		return false
	}
	if tx.Amount != nil && (tx.Amount.Total <= 0 || tx.Amount.Currency != "CNY") {
		return false
	}
	return tx.TradeState != "SUCCESS" || (tx.Amount != nil && strings.TrimSpace(tx.TransactionId) != "" && tx.TradeType != "")
}

func (p *payServer) QueryPayment(ctx context.Context, req *pluginv1.QueryPaymentRpcRequest) (*pluginv1.PaymentQueryResponse, error) {
	g, err := p.gateway(req.GetMethod())
	if err != nil {
		return nil, err
	}
	if !orderNumber.MatchString(req.GetOrderNo()) {
		return nil, status.Error(codes.InvalidArgument, "valid order_no required")
	}
	r, err := g.client.V3TransactionQueryOrder(ctx, wechat.OutTradeNo, req.OrderNo)
	if err != nil || !g.validResponse(r.Code, r.SignInfo) {
		return nil, status.Error(codes.Unavailable, "WeChat query failed")
	}
	tx := r.Response
	if !g.validTransaction(tx, req.Method) || tx.OutTradeNo != req.OrderNo || req.TradeNo != "" && tx.TransactionId != req.TradeNo {
		return nil, status.Error(codes.FailedPrecondition, "WeChat query transaction mismatch")
	}
	ps := paymentstatus.WeChatTradeStateToStatus(tx.TradeState)
	if ps == pluginv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED {
		return nil, status.Error(codes.FailedPrecondition, "unknown WeChat trade state")
	}
	result := &pluginv1.PaymentQueryResponse{Ok: true, Status: ps, TradeNo: tx.TransactionId, RawJson: r.SignInfo.SignBody}
	if tx.Amount != nil {
		result.Amount = int64(tx.Amount.Total)
	}
	return result, nil
}

func (p *payServer) ClosePayment(ctx context.Context, req *pluginv1.QueryPaymentRpcRequest) (*pluginv1.PaymentQueryResponse, error) {
	g, err := p.gateway(req.GetMethod())
	if err != nil {
		return nil, err
	}
	if !orderNumber.MatchString(req.GetOrderNo()) {
		return nil, status.Error(codes.InvalidArgument, "valid order_no required")
	}
	r, err := g.client.V3TransactionCloseOrder(ctx, req.OrderNo)
	if err != nil || !g.validResponse(r.Code, r.SignInfo) {
		return nil, status.Error(codes.Unavailable, "WeChat close failed, query the order before retrying")
	}
	return &pluginv1.PaymentQueryResponse{Ok: true, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED}, nil
}

func (p *payServer) Refund(ctx context.Context, req *pluginv1.RefundRpcRequest) (*pluginv1.RefundResponse, error) {
	g, err := p.gateway(req.GetMethod())
	if err != nil {
		return nil, err
	}
	if !refundNumber.MatchString(req.GetRefundNo()) || req.Amount <= 0 || req.TotalAmount < req.Amount {
		return nil, status.Error(codes.InvalidArgument, "valid refund_no, amount and original total_amount required")
	}
	bm := gopay.BodyMap{
		"out_refund_no": req.RefundNo,
		"amount":        gopay.BodyMap{"total": req.TotalAmount, "refund": req.Amount, "currency": "CNY"},
	}
	if req.TradeNo != "" {
		bm.Set("transaction_id", req.TradeNo)
	} else if orderNumber.MatchString(req.OrderNo) {
		bm.Set("out_trade_no", req.OrderNo)
	} else {
		return nil, status.Error(codes.InvalidArgument, "trade_no or order_no required")
	}
	if reason := strings.TrimSpace(req.Reason); reason != "" {
		bm.Set("reason", reason)
	}
	r, err := g.client.V3Refund(ctx, bm)
	if err != nil || !g.validResponse(r.Code, r.SignInfo) {
		return nil, status.Error(codes.Unavailable, "WeChat refund failed")
	}
	rf := r.Response
	if rf.RefundId == "" || rf.OutRefundNo != req.RefundNo ||
		(req.TradeNo != "" && rf.TransactionId != req.TradeNo) ||
		(req.OrderNo != "" && rf.OutTradeNo != req.OrderNo) ||
		rf.Amount == nil || rf.Amount.Currency != "CNY" ||
		int64(rf.Amount.Total) != req.TotalAmount || int64(rf.Amount.Refund) != req.Amount {
		return nil, status.Error(codes.FailedPrecondition, "WeChat refund transaction mismatch")
	}
	res := &pluginv1.RefundResponse{Ok: true, RefundNo: rf.OutRefundNo, RawJson: r.SignInfo.SignBody}
	switch rf.Status {
	case "SUCCESS":
		res.Status = pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED
	case "PROCESSING":
		res.Status = pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDING
	default:
		return nil, status.Error(codes.FailedPrecondition, "unexpected WeChat refund status")
	}
	return res, nil
}
