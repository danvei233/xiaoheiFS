package main

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"

	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestAlipay_VerifyNotify_RSA2(t *testing.T) {
	f := newAlipayTest(t)
	pay := f.pay
	priv, appID, sellerID := f.gateway, f.cfg.AppID, f.cfg.SellerID

	orderNo := "ORDER-123"
	aliTradeNo := "2026012900000000000000000000"

	// Signature string does NOT include sign/sign_type.
	bmSign := gopay.BodyMap{}
	bmSign.Set("out_trade_no", orderNo).
		Set("trade_no", aliTradeNo).
		Set("trade_status", "TRADE_SUCCESS").
		Set("total_amount", "12.34").
		Set("app_id", appID).
		Set("seller_id", sellerID)

	sign, err := alipay.GetRsaSign(bmSign, "RSA2", priv)
	if err != nil {
		t.Fatalf("GetRsaSign: %v", err)
	}
	bmSign.Set("sign_type", "RSA2")
	bmSign.Set("sign", sign)

	q := url.Values{}
	for k, v := range bmSign {
		q.Set(k, fmt.Sprint(v))
	}

	vr, err := pay.VerifyNotify(context.Background(), &pluginv1.VerifyNotifyRequest{
		Method: "alipay_wap",
		Raw: &pluginv1.RawHttpRequest{
			Method: "POST",
			Body:   []byte(q.Encode()),
			Headers: map[string]*pluginv1.StringList{
				"Content-Type": {Values: []string{"application/x-www-form-urlencoded"}},
			},
		},
	})
	if err != nil {
		t.Fatalf("VerifyNotify err: %v", err)
	}
	if !vr.GetOk() {
		t.Fatalf("VerifyNotify not ok: %v", vr.GetError())
	}
	if vr.GetTradeNo() != aliTradeNo {
		t.Fatalf("unexpected trade_no: %q", vr.GetTradeNo())
	}
	if vr.GetOrderNo() != orderNo {
		t.Fatalf("unexpected order_no: %q", vr.GetOrderNo())
	}
	if vr.GetAckBody() != "success" {
		t.Fatalf("unexpected ack_body: %q", vr.GetAckBody())
	}
}

func TestNotifyRejectsInvalidFields(t *testing.T) {
	f := newAlipayTest(t)
	for _, tt := range []struct {
		field, value string
		valid        bool
	}{
		{"gmt_payment", "2026-01-01 08:00:00", true},
		{"app_id", "", false}, {"app_id", "other", false},
		{"seller_id", "", false}, {"seller_id", "other", false},
		{"trade_no", "", false}, {"trade_status", "UNKNOWN", false},
		{"trans_currency", "USD", false}, {"refund_fee", "1.00", false},
		{"total_amount", "0", false}, {"total_amount", "-1.01", false},
		{"total_amount", "1.234", false}, {"total_amount", "184467440737095517.99", false},
		{"tampered", "", false}, {"duplicate", "", false}, {"sign_type", "", false},
	} {
		bm := gopay.BodyMap{"app_id": f.cfg.AppID, "seller_id": f.cfg.SellerID, "trade_no": "20260101234", "out_trade_no": "R-1", "total_amount": "0.29", "trade_status": "TRADE_SUCCESS"}
		if tt.field != "tampered" && tt.field != "duplicate" {
			bm.Set(tt.field, tt.value)
		}
		sign, err := alipay.GetRsaSign(bm, alipay.RSA2, f.gateway)
		if err != nil {
			t.Fatal(err)
		}
		bm.Set("sign", sign)
		if tt.field != "sign_type" {
			bm.Set("sign_type", alipay.RSA2)
		}
		if tt.field == "tampered" {
			bm.Set("total_amount", "10.00")
		}
		body := bm.EncodeURLParams()
		if tt.field == "duplicate" {
			body += "&total_amount=10.00"
		}
		got, err := f.pay.VerifyNotify(t.Context(), &pluginv1.VerifyNotifyRequest{Method: "alipay_page", Raw: &pluginv1.RawHttpRequest{Method: "POST", Body: []byte(body)}})
		if tt.valid {
			if err != nil || !got.GetOk() || got.Amount != 29 || got.AckBody != "success" || got.PaidAtUnix != 1767225600 || got.Status != pluginv1.PaymentStatus_PAYMENT_STATUS_PAID {
				t.Errorf("valid notify: %v %v", got, err)
			}
		} else if err == nil || got.GetOk() || got.GetAckBody() != "" {
			t.Errorf("accepted %s=%s", tt.field, tt.value)
		}
	}
}

func TestPartialRefundNotifyDoesNotCredit(t *testing.T) {
	f := newAlipayTest(t)
	bm := gopay.BodyMap{
		"app_id": f.cfg.AppID, "seller_id": f.cfg.SellerID, "out_trade_no": "R-1", "trade_no": "20260101234",
		"total_amount": "0.29", "trade_status": "TRADE_SUCCESS", "refund_fee": "0.01",
	}
	sign, err := alipay.GetRsaSign(bm, alipay.RSA2, f.gateway)
	if err != nil {
		t.Fatal(err)
	}
	bm.Set("sign", sign).Set("sign_type", alipay.RSA2)
	res, err := f.pay.VerifyNotify(t.Context(), &pluginv1.VerifyNotifyRequest{
		Method: "alipay_precreate",
		Raw:    &pluginv1.RawHttpRequest{Method: "POST", RawQuery: "refund_fee=0", Body: []byte(bm.EncodeURLParams())},
	})
	if err != nil || res.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED || res.GetAckBody() != "success" {
		t.Fatalf("refund notify: %v %v", res, err)
	}
}
