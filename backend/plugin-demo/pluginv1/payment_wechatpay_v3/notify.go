package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	wechat "github.com/go-pay/gopay/wechat/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pluginv1 "xiaoheiplay/plugin/v1"
)

func (p *payServer) VerifyNotify(_ context.Context, req *pluginv1.VerifyNotifyRequest) (*pluginv1.NotifyVerifyResult, error) {
	g, err := p.gateway(req.GetMethod())
	if err != nil {
		return nil, err
	}
	raw := req.GetRaw()
	if raw.GetMethod() != http.MethodPost || len(raw.GetBody()) == 0 || len(raw.GetBody()) > 5<<20 {
		return nil, status.Error(codes.InvalidArgument, "invalid WeChat notification")
	}
	h := make(http.Header)
	for k, values := range raw.Headers {
		for _, value := range values.GetValues() {
			h.Add(k, value)
		}
	}
	for _, name := range []string{wechat.HeaderTimestamp, wechat.HeaderSerial, wechat.HeaderNonce, wechat.HeaderSignature} {
		if len(h.Values(name)) != 1 {
			return nil, status.Error(codes.Unauthenticated, "missing or ambiguous WeChat signature headers")
		}
	}
	if algorithm := h.Get(wechat.HeaderSignatureType); algorithm != "" && algorithm != wechat.Authorization {
		return nil, status.Error(codes.Unauthenticated, "unsupported WeChat signature type")
	}
	note, err := wechat.V3ParseNotify(&http.Request{Method: raw.Method, Header: h, Body: io.NopCloser(bytes.NewReader(raw.Body))})
	if err != nil || !g.validSignature(note.SignInfo) {
		return nil, status.Error(codes.Unauthenticated, "invalid WeChat notification signature or timestamp")
	}
	r := note.Resource
	if note.EventType != "TRANSACTION.SUCCESS" || note.ResourceType != "encrypt-resource" || r == nil ||
		r.OriginalType != "transaction" || r.Algorithm != "AEAD_AES_256_GCM" || len(r.Nonce) != 12 {
		return nil, status.Error(codes.InvalidArgument, "unsupported WeChat notification")
	}
	var tx wechat.QueryOrder
	if note.DecryptCipherTextToStruct(g.cfg.APIv3Key, &tx) != nil || tx.TradeState != "SUCCESS" || !g.validTransaction(&tx, req.Method) {
		return nil, status.Error(codes.InvalidArgument, "invalid WeChat payment transaction")
	}
	paidAt, err := time.Parse(time.RFC3339, tx.SuccessTime)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid WeChat success_time")
	}
	data, _ := json.Marshal(tx)
	return &pluginv1.NotifyVerifyResult{
		Ok: true, OrderNo: tx.OutTradeNo, TradeNo: tx.TransactionId, Amount: int64(tx.Amount.Total),
		Status: pluginv1.PaymentStatus_PAYMENT_STATUS_PAID, PaidAtUnix: paidAt.Unix(),
		AckBody: `{"code":"SUCCESS","message":"SUCCESS"}`, RawJson: string(data),
	}, nil
}
