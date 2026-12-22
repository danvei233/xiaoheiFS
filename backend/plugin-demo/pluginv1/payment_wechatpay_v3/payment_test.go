package main

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func verifyRequest(t *testing.T, r *http.Request, body []byte, key *rsa.PublicKey) {
	t.Helper()
	h := r.Header.Get("Authorization")
	values := map[string]string{}
	for _, part := range regexp.MustCompile(`([a-z_]+)="([^"]+)"`).FindAllStringSubmatch(h, -1) {
		values[part[1]] = part[2]
	}
	msg := strings.Join([]string{r.Method, r.URL.RequestURI(), values["timestamp"], values["nonce_str"], string(body), ""}, "\n")
	sum := sha256.Sum256([]byte(msg))
	signature, err := base64.StdEncoding.DecodeString(values["signature"])
	if !strings.HasPrefix(h, "WECHATPAY2-SHA256-RSA2048 ") || values["mchid"] != "10001" || values["serial_no"] != "ABCDEF" ||
		err != nil || rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], signature) != nil {
		t.Error("wrong merchant or request signature")
	}
}

func TestPaymentLifecycle(t *testing.T) {
	p, merchant, platform := testPlugin(t)
	expiry := time.Now().Add(12 * time.Minute).Truncate(time.Second)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		verifyRequest(t, r, body, &merchant.PublicKey)
		var in struct {
			Order       string    `json:"out_trade_no"`
			Transaction string    `json:"transaction_id"`
			Refund      string    `json:"out_refund_no"`
			Expiry      time.Time `json:"time_expire"`
			Amount      struct {
				Total, Refund int64
				Currency      string
			}
			Payer struct{ Openid string }
			Scene struct {
				IP   string                `json:"payer_client_ip"`
				Info struct{ Type string } `json:"h5_info"`
			} `json:"scene_info"`
			Notify       string `json:"notify_url"`
			Mchid, Appid string
		}
		if r.Method == "POST" {
			if err := json.Unmarshal(body, &in); err != nil {
				t.Error(err)
			}
		}
		if strings.HasPrefix(r.URL.Path, "/v3/pay/transactions/") && in.Order != "" {
			if strings.HasSuffix(r.URL.Path, "/h5") {
				if ttl := time.Until(in.Expiry); ttl > 5*time.Minute || ttl < 4*time.Minute {
					t.Error("invalid H5 expiry")
				}
			} else if !in.Expiry.Equal(expiry) {
				t.Error("expiry not preserved")
			}
			if in.Amount.Total != 1234 || in.Amount.Currency != "CNY" || in.Notify != "https://shop.example/notify" || in.Mchid != "10001" || in.Appid != "wx-test" {
				t.Errorf("wrong prepay request: %+v", in)
			}
		}
		reply := func(code int, body string) {
			for k, v := range signedHeaders(platform, body, time.Now()) {
				w.Header()[k] = v
			}
			w.WriteHeader(code)
			if body != "" {
				fmt.Fprint(w, body)
			}
		}
		switch r.Method + " " + r.URL.RequestURI() {
		case "POST /v3/pay/transactions/native":
			if in.Order != "ORDER-123" {
				t.Error(in.Order)
			}
			reply(200, `{"code_url":"weixin://wxpay/test"}`)
		case "POST /v3/pay/transactions/jsapi":
			if in.Order != "RECHARGE-123" || in.Payer.Openid != "openid123" {
				t.Error("invalid payer or recharge order")
			}
			reply(200, `{"prepay_id":"wxPREPAY"}`)
		case "POST /v3/pay/transactions/h5":
			if in.Scene.IP != "192.0.2.1" || in.Scene.Info.Type != "Wap" {
				t.Error("invalid H5 scene")
			}
			reply(200, `{"h5_url":"https://wx.tenpay.com/pay?token=abc"}`)
		case "GET /v3/pay/transactions/out-trade-no/ORDER-123?mchid=10001":
			reply(200, paidOrder)
		case "GET /v3/pay/transactions/out-trade-no/WRONG?mchid=10001":
			reply(200, paidOrder)
		case "GET /v3/pay/transactions/out-trade-no/UNSIGNED?mchid=10001":
			fmt.Fprint(w, strings.Replace(paidOrder, "ORDER-123", "UNSIGNED", 1))
		case "GET /v3/pay/transactions/out-trade-no/NOTFOUND?mchid=10001":
			reply(404, `{"code":"ORDER_NOT_EXIST"}`)
		case "GET /v3/pay/transactions/out-trade-no/CLOSED?mchid=10001":
			reply(200, `{"appid":"wx-test","mchid":"10001","out_trade_no":"CLOSED","trade_state":"CLOSED"}`)
		case "POST /v3/pay/transactions/out-trade-no/EXPIRED/close":
			if in.Mchid != "10001" {
				t.Error("missing mchid")
			}
			reply(204, "")
		case "POST /v3/pay/transactions/out-trade-no/ORDER-123/close":
			reply(400, `{"code":"ORDERPAID"}`)
		case "POST /v3/refund/domestic/refunds":
			if in.Refund == "RF2" {
				if in.Transaction != "" || in.Order != "ORDER-123" || in.Amount.Total != 1234 || in.Amount.Refund != 1033 {
					t.Error("incorrect merchant-number refund")
				}
				reply(200, `{"out_refund_no":"RF2","refund_id":"WX-RF2","transaction_id":"PLAT-999","out_trade_no":"ORDER-123","amount":{"refund":1033,"total":1234,"currency":"CNY"},"status":"SUCCESS"}`)
				break
			}
			if in.Refund == "MISMATCH" {
				reply(200, `{"out_refund_no":"MISMATCH","refund_id":"WX-RF2","transaction_id":"PLAT-999","out_trade_no":"ORDER-123","amount":{"refund":1034,"total":1234,"currency":"CNY"},"status":"SUCCESS"}`)
				break
			}
			if in.Transaction != "PLAT-999" || in.Order != "" || in.Refund != "RF1" || in.Amount.Total != 1234 || in.Amount.Refund != 201 || in.Amount.Currency != "CNY" {
				t.Errorf("invalid partial refund: %+v", in)
			}
			reply(200, `{"out_refund_no":"RF1","refund_id":"WX-RF1","transaction_id":"PLAT-999","out_trade_no":"ORDER-123","amount":{"refund":201,"total":1234,"currency":"CNY"},"status":"PROCESSING"}`)
		default:
			t.Errorf("unexpected request %v", r.URL)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	p.core.current.client.SetProxyHost(srv.URL)
	create := func(method, no string, extra map[string]string) *pluginv1.PaymentCreateResponse {
		t.Helper()
		extra["expires_at"] = fmt.Sprint(expiry.Unix())
		r, err := p.CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: method, Request: &pluginv1.PaymentCreateRequest{
			OrderNo: no, Amount: 1234, Subject: "商品", ReturnUrl: "https://shop.example/return?x=a&y=b", Extra: extra,
		}})
		if err != nil || !r.GetOk() || (method != "wechat_h5" && r.Extra["expires_at"] != extra["expires_at"]) || r.TradeNo != "" {
			t.Fatalf("create %s: %v %v", method, r, err)
		}
		return r
	}
	native := create("wechat_native", "ORDER-123", map[string]string{})
	if native.PayUrl != "weixin://wxpay/test" || native.Extra["qr_code"] != native.PayUrl || native.Extra["pay_kind"] != "qr" {
		t.Fatal(native)
	}
	js := create("wechat_jsapi", "RECHARGE-123", map[string]string{"openid": "openid123"})
	var args map[string]string
	if err := json.Unmarshal([]byte(js.Extra["jsapi"]), &args); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(strings.Join([]string{"wx-test", args["timeStamp"], args["nonceStr"], "prepay_id=wxPREPAY", ""}, "\n")))
	sig, err := base64.StdEncoding.DecodeString(args["paySign"])
	if err != nil || rsa.VerifyPKCS1v15(&merchant.PublicKey, crypto.SHA256, digest[:], sig) != nil || args["signType"] != "RSA" || args["package"] != "prepay_id=wxPREPAY" || js.Extra["jsapi"] != js.Extra["jsapi_params_json"] {
		t.Fatal("invalid JSAPI signature or fields")
	}
	h5 := create("wechat_h5", "RECHARGE-123", map[string]string{"client_ip": "192.0.2.1"})
	ts, err := strconv.ParseInt(h5.Extra["expires_at"], 10, 64)
	if err != nil || ts > time.Now().Unix()+300 || ts <= time.Now().Unix() {
		t.Error("invalid H5 link lifetime")
	}
	u, err := url.Parse(h5.PayUrl)
	if err != nil || u.Query().Get("token") != "abc" || u.Query().Get("redirect_url") != "https://shop.example/return?x=a&y=b" {
		t.Fatal(h5)
	}
	query := func(order string) *pluginv1.QueryPaymentRpcRequest {
		return &pluginv1.QueryPaymentRpcRequest{Method: "wechat_native", OrderNo: order}
	}
	got, err := p.QueryPayment(t.Context(), query("ORDER-123"))
	if err != nil || got.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_PAID || got.Amount != 1234 || got.TradeNo != "PLAT-999" {
		t.Fatalf("query: %v %v", got, err)
	}
	for _, no := range []string{"WRONG", "NOTFOUND", "UNSIGNED"} {
		if r, err := p.QueryPayment(t.Context(), query(no)); err == nil || r.GetOk() {
			t.Errorf("invalid query accepted: %v", r)
		}
	}
	got, err = p.QueryPayment(t.Context(), query("CLOSED"))
	if err != nil || got.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED {
		t.Fatalf("closed: %v %v", got, err)
	}
	got, err = p.ClosePayment(t.Context(), query("EXPIRED"))
	if err != nil || got.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED {
		t.Fatalf("close: %v %v", got, err)
	}
	if r, err := p.ClosePayment(t.Context(), query("ORDER-123")); err == nil || r.GetOk() {
		t.Fatal("closed a paid order")
	}
	rf := &pluginv1.RefundRpcRequest{Method: "wechat_native", TradeNo: "PLAT-999", OrderNo: "ORDER-123", RefundNo: "RF1", Amount: 201, TotalAmount: 1234}
	refund, err := p.Refund(t.Context(), rf)
	if err != nil || refund.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDING || refund.RefundNo != "RF1" {
		t.Fatalf("refund: %v %v", refund, err)
	}
	rf.TradeNo, rf.RefundNo, rf.Amount = "", "RF2", 1033
	refund, err = p.Refund(t.Context(), rf)
	if err != nil || refund.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED || refund.RefundNo != "RF2" {
		t.Fatalf("refund by merchant order no: %v %v", refund, err)
	}
	rf.RefundNo = "MISMATCH"
	if _, err := p.Refund(t.Context(), rf); status.Code(err) != codes.FailedPrecondition {
		t.Error("refund amount mismatch was not rejected")
	}
	rf.Amount = 1235
	if _, err := p.Refund(t.Context(), rf); status.Code(err) != codes.InvalidArgument {
		t.Fatal("excessive refund was not rejected")
	}
	for _, method := range []string{"wechat_h5", "wechat_jsapi", "wechat_native"} {
		in := &pluginv1.PaymentCreateRequest{OrderNo: "ORDER-123", Amount: 1, Subject: "test"}
		if method == "wechat_native" {
			in.Extra = map[string]string{"expires_at": "1"}
		}
		if _, err := p.CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: method, Request: in}); status.Code(err) != codes.InvalidArgument {
			t.Errorf("invalid %v request accepted", method)
		}
	}
}

func TestExpiryTime(t *testing.T) {
	before := time.Now().Unix()
	got, err := expiryTime("")
	if err != nil || got.Unix() < before+900 || got.Unix() > time.Now().Unix()+900 {
		t.Fatal("default TTL should be 15 minutes")
	}
	for _, bad := range []string{"invalid", "-1", fmt.Sprint(before), fmt.Sprint(before + 86400*16)} {
		if _, err := expiryTime(bad); status.Code(err) != codes.InvalidArgument {
			t.Errorf("accepted malformed expiry %s", bad)
		}
	}
}

func TestPrepayRejectsShortMerchantNumber(t *testing.T) {
	p, _, _ := testPlugin(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("short merchant number reached the gateway")
	}))
	defer srv.Close()
	p.core.current.client.SetProxyHost(srv.URL)
	_, err := p.CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: "wechat_native", Request: &pluginv1.PaymentCreateRequest{
		OrderNo: "XH-qr", Amount: 1234, NotifyUrl: "https://shop.example.test/notify",
	}})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("short merchant number: %v", err)
	}
}
