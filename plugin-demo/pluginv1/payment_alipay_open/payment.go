package main

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"xiaoheiplay/internal/pkg/money"
	"xiaoheiplay/pkg/paymentstatus"
	pluginv1 "xiaoheiplay/plugin/v1"
)

const maxCents = 100_000_000 * 100 // Alipay limits total_amount to 100,000,000 yuan.

var (
	yuanPattern     = regexp.MustCompile(`^[0-9]{1,9}(\.[0-9]{1,2})?$`)
	merchantPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	beijing         = time.FixedZone("UTC+8", 8*3600)
)

// The shared parser rounds excess precision. Reject such inputs before parsing.
func parseCents(raw string) (int64, error) {
	if !yuanPattern.MatchString(raw) {
		return 0, money.ErrInvalidAmount
	}
	amount, err := money.ParseAmountToCents(raw)
	if err != nil || amount > maxCents {
		return 0, money.ErrInvalidAmount
	}
	return amount, nil
}

func gatewayError(op string, err error) error {
	// Never expose SDK response dumps, signatures or customer information to callers.
	if _, ok := alipay.IsBizError(err); ok {
		return status.Errorf(codes.FailedPrecondition, "alipay %s rejected", op)
	}
	return status.Errorf(codes.Unavailable, "alipay %s unavailable", op)
}

func (cfg config) verifyResponse(data, sign string) error {
	ok, err := alipay.VerifySyncSign(cfg.AliPublicKey, data, sign)
	if err != nil || !ok || data == "" {
		return status.Error(codes.Unauthenticated, "invalid alipay response signature")
	}
	return nil
}

func (p *payServer) CreatePayment(ctx context.Context, req *pluginv1.CreatePaymentRpcRequest) (*pluginv1.PaymentCreateResponse, error) {
	cfg, client, err := p.snapshot(req.GetMethod())
	if err != nil {
		return nil, err
	}
	in := req.GetRequest()
	if !merchantPattern.MatchString(in.GetOrderNo()) || strings.TrimSpace(in.GetSubject()) == "" || len(in.GetSubject()) > 256 {
		return nil, status.Error(codes.InvalidArgument, "invalid order_no or subject")
	}
	if in.Amount <= 0 || in.Amount > maxCents || (in.Currency != "" && !strings.EqualFold(in.Currency, "CNY")) {
		return nil, status.Error(codes.InvalidArgument, "invalid CNY amount")
	}
	notifyURL := firstNonEmpty(in.NotifyUrl, cfg.DefaultNotify)
	returnURL := firstNonEmpty(in.ReturnUrl, cfg.DefaultReturn)
	if !validURL(notifyURL) || returnURL != "" && !validURL(returnURL) {
		return nil, status.Error(codes.InvalidArgument, "invalid callback URL")
	}

	now := time.Now().Unix()
	expires := now + 15*60
	if raw, ok := in.Extra["expires_at"]; ok {
		expires, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || expires <= now || expires > now+15*24*3600 {
			return nil, status.Error(codes.InvalidArgument, "invalid expires_at")
		}
	}
	// URL setters mutate the SDK client. Each order or wallet recharge needs its
	// own public parameters, separate from biz_content and concurrent requests.
	c := *client
	c.SetNotifyUrl(notifyURL)
	total := money.FormatCents(in.Amount)
	bm := gopay.BodyMap{
		"out_trade_no": in.OrderNo,
		"subject":      in.Subject,
		"total_amount": total,
		"time_expire":  time.Unix(expires, 0).In(beijing).Format(time.DateTime),
	}
	if cfg.SellerID != "" {
		bm.Set("seller_id", cfg.SellerID)
	}
	extra := map[string]string{
		"amount_yuan": total, "expires_at": strconv.FormatInt(expires, 10),
		"pay_kind": "redirect", "instructions": "跳转到支付宝完成支付",
	}
	var payURL string
	switch req.Method {
	case "alipay_wap":
		payURL, err = c.SetReturnUrl(returnURL).TradeWapPay(ctx, bm)
	case "alipay_page":
		payURL, err = c.SetReturnUrl(returnURL).TradePagePay(ctx, bm)
	case "alipay_precreate":
		bm.Set("timeout_express", strconv.FormatInt((expires-now+59)/60, 10)+"m")
		res, e := c.TradePrecreate(ctx, bm)
		if e != nil {
			return nil, gatewayError("precreate", e)
		}
		if e = cfg.verifyResponse(res.SignData, res.Sign); e != nil {
			return nil, e
		}
		if res.Response.OutTradeNo != in.OrderNo || !validURL(res.Response.QrCode) {
			return nil, status.Error(codes.DataLoss, "invalid alipay QR response")
		}
		payURL = res.Response.QrCode
		extra["qr_code"] = payURL
		extra["pay_kind"], extra["instructions"] = "qr", "请使用支付宝扫码支付"
	}
	if err != nil {
		return nil, gatewayError("create", err)
	}
	extra["pay_type"] = extra["pay_kind"]
	return &pluginv1.PaymentCreateResponse{Ok: true, PayUrl: payURL, Extra: extra}, nil
}

func firstNonEmpty(v, fallback string) string {
	if trimmed := strings.TrimSpace(v); trimmed != "" {
		return trimmed
	}
	return fallback
}

func tradeParams(orderNo, tradeNo string) (gopay.BodyMap, error) {
	if orderNo != "" {
		if !merchantPattern.MatchString(orderNo) {
			return nil, status.Error(codes.InvalidArgument, "invalid order_no")
		}
		return gopay.BodyMap{"out_trade_no": orderNo}, nil
	}
	if strings.TrimSpace(tradeNo) == "" {
		return nil, status.Error(codes.InvalidArgument, "order_no or trade_no required")
	}
	return gopay.BodyMap{"trade_no": tradeNo}, nil
}

func matchTrade(order, trade, gotOrder, gotTrade string) bool {
	return merchantPattern.MatchString(gotOrder) && strings.TrimSpace(gotTrade) != "" && (order == "" || order == gotOrder) && (trade == "" || trade == gotTrade)
}

func (p *payServer) QueryPayment(ctx context.Context, req *pluginv1.QueryPaymentRpcRequest) (*pluginv1.PaymentQueryResponse, error) {
	cfg, c, err := p.snapshot(req.GetMethod())
	if err != nil {
		return nil, err
	}
	bm, err := tradeParams(req.GetOrderNo(), req.GetTradeNo())
	if err != nil {
		return nil, err
	}
	res, err := c.TradeQuery(ctx, bm)
	if err != nil {
		return nil, gatewayError("query", err)
	}
	if err = cfg.verifyResponse(res.SignData, res.Sign); err != nil {
		return nil, err
	}
	r := res.Response
	amount, err := parseCents(r.TotalAmount)
	ps := paymentstatus.AlipayTradeStatusToStatus(r.TradeStatus)
	if err != nil || amount <= 0 || ps == pluginv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED ||
		!matchTrade(req.OrderNo, req.TradeNo, r.OutTradeNo, r.TradeNo) ||
		(r.TransCurrency != "" && r.TransCurrency != "CNY") {
		return nil, status.Error(codes.DataLoss, "invalid alipay query response")
	}
	return &pluginv1.PaymentQueryResponse{Ok: true, Status: ps, TradeNo: r.TradeNo, Amount: amount, RawJson: tradeJSON(r.OutTradeNo, r.TradeNo, r.TradeStatus)}, nil
}

func (p *payServer) ClosePayment(ctx context.Context, req *pluginv1.QueryPaymentRpcRequest) (*pluginv1.PaymentQueryResponse, error) {
	cfg, c, err := p.snapshot(req.GetMethod())
	if err != nil {
		return nil, err
	}
	bm, err := tradeParams(req.GetOrderNo(), req.GetTradeNo())
	if err != nil {
		return nil, err
	}
	res, err := c.TradeClose(ctx, bm)
	if err != nil {
		return nil, gatewayError("close", err)
	}
	if err = cfg.verifyResponse(res.SignData, res.Sign); err != nil {
		return nil, err
	}
	r := res.Response
	if !matchTrade(req.OrderNo, req.TradeNo, r.OutTradeNo, r.TradeNo) {
		return nil, status.Error(codes.DataLoss, "invalid alipay close response")
	}
	return &pluginv1.PaymentQueryResponse{Ok: true, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED, TradeNo: r.TradeNo, RawJson: tradeJSON(r.OutTradeNo, r.TradeNo, "TRADE_CLOSED")}, nil
}

func tradeJSON(order, trade, state string) string {
	b, _ := json.Marshal(map[string]string{"out_trade_no": order, "trade_no": trade, "trade_status": state})
	return string(b)
}

func (p *payServer) Refund(ctx context.Context, req *pluginv1.RefundRpcRequest) (*pluginv1.RefundResponse, error) {
	cfg, c, err := p.snapshot(req.GetMethod())
	if err != nil {
		return nil, err
	}
	bm, err := tradeParams(req.GetOrderNo(), req.GetTradeNo())
	if err != nil {
		return nil, err
	}
	if !merchantPattern.MatchString(req.RefundNo) || req.Amount <= 0 || req.Amount > maxCents || (req.TotalAmount != 0 && req.Amount > req.TotalAmount) {
		return nil, status.Error(codes.InvalidArgument, "invalid refund_no or refund amount")
	}
	bm.Set("out_request_no", req.RefundNo).Set("refund_amount", money.FormatCents(req.Amount))
	if reason := strings.TrimSpace(req.Reason); reason != "" {
		bm.Set("refund_reason", reason)
	}
	res, err := c.TradeRefund(ctx, bm)
	if err != nil {
		return nil, gatewayError("refund", err)
	}
	if err = cfg.verifyResponse(res.SignData, res.Sign); err != nil {
		return nil, err
	}
	r := res.Response
	if !matchTrade(req.OrderNo, req.TradeNo, r.OutTradeNo, r.TradeNo) || (r.RefundCurrency != "" && r.RefundCurrency != "CNY") {
		return nil, status.Error(codes.DataLoss, "invalid alipay refund response")
	}
	// A replay may have fund_change=N and refund_fee can be cumulative for partial
	// refunds. Confirm the individual refund by its original idempotency key.
	fee, feeErr := parseCents(r.RefundFee)
	if r.FundChange == "N" || (r.FundChange == "Y" && feeErr == nil && fee > req.Amount) {
		query, err := c.TradeFastPayRefundQuery(ctx, gopay.BodyMap{"out_trade_no": r.OutTradeNo, "out_request_no": req.RefundNo})
		if err != nil {
			return nil, gatewayError("refund query", err)
		}
		if err = cfg.verifyResponse(query.SignData, query.Sign); err != nil {
			return nil, err
		}
		q := query.Response
		amount, err := parseCents(q.RefundAmount)
		if err != nil || amount != req.Amount || q.OutRequestNo != req.RefundNo ||
			q.RefundStatus != "REFUND_SUCCESS" || !matchTrade(r.OutTradeNo, r.TradeNo, q.OutTradeNo, q.TradeNo) {
			return nil, status.Error(codes.FailedPrecondition, "alipay refund unconfirmed")
		}
	} else if r.FundChange != "Y" || feeErr != nil || fee != req.Amount {
		return nil, status.Error(codes.DataLoss, "invalid alipay refund amount")
	}
	raw, _ := json.Marshal(map[string]string{"trade_no": r.TradeNo, "out_trade_no": r.OutTradeNo, "out_request_no": req.RefundNo, "refund_amount": money.FormatCents(req.Amount)})
	return &pluginv1.RefundResponse{Ok: true, RefundNo: req.RefundNo, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED, RawJson: string(raw)}, nil
}
