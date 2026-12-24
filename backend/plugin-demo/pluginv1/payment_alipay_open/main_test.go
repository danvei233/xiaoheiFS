package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"

	pluginv1 "xiaoheiplay/plugin/v1"
)

type alipayTest struct {
	pay       *payServer
	gateway   *rsa.PrivateKey
	appPublic string
	cfg       config
}

// Reuse two ephemeral keys across cases, with a fresh SDK client for each test.
var appKey = sync.OnceValues(func() (*rsa.PrivateKey, error) { return rsa.GenerateKey(rand.Reader, 2048) })
var gatewayKey = sync.OnceValues(func() (*rsa.PrivateKey, error) { return rsa.GenerateKey(rand.Reader, 2048) })

func newAlipayTest(t *testing.T) *alipayTest {
	t.Helper()
	keyPair := func(key *rsa.PrivateKey, err error) (*rsa.PrivateKey, string) {
		if err != nil {
			t.Fatal(err)
		}
		pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		return key, base64.StdEncoding.EncodeToString(pub)
	}
	app, appPublic := keyPair(appKey())
	gateway, gatewayPublic := keyPair(gatewayKey())
	cfg := config{
		AppID: "2026000000000000", SellerID: "2088000000000000",
		PrivateKey: base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(app)), AliPublicKey: gatewayPublic,
		DefaultNotify: "https://store.example/api/v1/payments/notify/alipay_open.alipay_page",
		DefaultReturn: "https://store.example/console/orders/1",
	}
	core := &coreServer{}
	raw, _ := json.Marshal(cfg)
	resp, err := core.Init(t.Context(), &pluginv1.InitRequest{ConfigJson: string(raw)})
	if err != nil || !resp.GetOk() {
		t.Fatalf("init: %v, %s", err, resp.GetError())
	}
	return &alipayTest{pay: &payServer{core: core}, gateway: gateway, appPublic: appPublic, cfg: cfg}
}

func TestConfigAndManifest(t *testing.T) {
	f := newAlipayTest(t)
	core := f.pay.core
	transport := core.client.GetHttpClient().HttpClient.Transport.(*http.Transport)
	if transport.TLSClientConfig != nil && transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("TLS certificate verification is disabled")
	}
	cfg := f.cfg
	wrapPEM := func(kind, key string) string {
		der, _ := base64.StdEncoding.DecodeString(key)
		return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}))
	}
	cfg.PrivateKey, cfg.AliPublicKey = wrapPEM("RSA PRIVATE KEY", cfg.PrivateKey), wrapPEM("PUBLIC KEY", cfg.AliPublicKey)
	raw, _ := json.Marshal(cfg)
	if resp, err := core.ReloadConfig(t.Context(), &pluginv1.ReloadConfigRequest{ConfigJson: string(raw)}); err != nil || !resp.GetOk() {
		t.Fatalf("PEM init: %v, %s", err, resp.GetError())
	}
	for _, edit := range []func(*config){
		func(c *config) { c.PrivateKey = "PRIVATE-SECRET" },
		func(c *config) { c.AliPublicKey = "invalid" },
		func(c *config) { c.TimeoutSec = 61 },
		func(c *config) { c.DefaultNotify = "javascript:alert(1)" },
	} {
		bad := cfg
		edit(&bad)
		b, _ := json.Marshal(bad)
		resp, _ := core.ValidateConfig(t.Context(), &pluginv1.ValidateConfigRequest{ConfigJson: string(b)})
		reload, _ := core.ReloadConfig(t.Context(), &pluginv1.ReloadConfigRequest{ConfigJson: string(b)})
		if resp.GetOk() || reload.GetOk() || strings.Contains(resp.GetError()+reload.GetError(), "PRIVATE-SECRET") {
			t.Fatal("unsafe config validation")
		}
	}
	schema, _ := core.GetConfigSchema(t.Context(), nil)
	const dir = "../../../plugins/payment/alipay_open/"
	for name, raw := range map[string]string{"config.schema": schema.GetJsonSchema(), "config.ui": schema.GetUiSchema()} {
		var static, dynamic any
		data, err := os.ReadFile(dir + "schemas/" + name + ".json")
		if err != nil || json.Unmarshal(data, &static) != nil || json.Unmarshal([]byte(raw), &dynamic) != nil || !reflect.DeepEqual(static, dynamic) {
			t.Fatalf("%s differs", name)
		}
	}
	var manifest struct {
		PluginID                   string `json:"plugin_id"`
		Name, Version, Description string
		Capabilities               struct {
			Payment struct {
				Methods              []string
				Query, Close, Refund bool
			}
		}
	}
	data, err := os.ReadFile(dir + "manifest.json")
	if err != nil || json.Unmarshal(data, &manifest) != nil {
		t.Fatal("invalid manifest")
	}
	m, _ := core.GetManifest(t.Context(), nil)
	methods, _ := f.pay.ListMethods(t.Context(), nil)
	caps := manifest.Capabilities.Payment
	if !(caps.Query && caps.Close && caps.Refund && m.Payment.Query && m.Payment.Close && m.Payment.Refund) {
		t.Fatal("missing gateway capabilities")
	}
	if m.PluginId != manifest.PluginID || m.Name != manifest.Name || m.Version != manifest.Version || m.Description != manifest.Description || !reflect.DeepEqual(methods.Methods, m.Payment.Methods) || !reflect.DeepEqual(methods.Methods, manifest.Capabilities.Payment.Methods) {
		t.Fatal("manifest mismatch")
	}
}

// Inspect the actual SDK form after signing. No request ever reaches a live endpoint.
func (f *alipayTest) signedParams(t *testing.T, q url.Values, method string) map[string]string {
	t.Helper()
	bm := gopay.BodyMap{}
	for k := range q {
		if k != "sign" {
			bm.Set(k, q.Get(k))
		}
	}
	ok, err := alipay.VerifySyncSign(f.appPublic, bm.EncodeAliPaySignParams(), q.Get("sign"))
	if err != nil || !ok || q.Get("app_id") != f.cfg.AppID || q.Get("sign_type") != "RSA2" || q.Get("method") != "alipay.trade."+method {
		t.Fatalf("invalid signed %s request", method)
	}
	var biz map[string]string
	if err := json.Unmarshal([]byte(q.Get("biz_content")), &biz); err != nil {
		t.Fatal(err)
	}
	if biz["notify_url"] != "" || biz["return_url"] != "" {
		t.Error("callback URLs should only appear in public parameters")
	}
	return biz
}

func TestRedirectOrderAndRecharge(t *testing.T) {
	f := newAlipayTest(t)
	for _, tt := range []struct{ method, api, code, order, notify string }{
		{"alipay_page", "page.pay", "FAST_INSTANT_TRADE_PAY", "ORD-1", ""},
		{"alipay_wap", "wap.pay", "QUICK_WAP_WAY", "RECHARGE-1", "https://store.example/api/v1/wallet/payments/notify/alipay_open.alipay_wap"},
	} {
		ttl := time.Now().Add(7 * time.Minute).Unix()
		exp := strconv.FormatInt(ttl, 10)
		in := &pluginv1.PaymentCreateRequest{OrderNo: tt.order, Amount: 1001, Currency: "CNY", Subject: "支付 & 充值", NotifyUrl: tt.notify, Extra: map[string]string{"expires_at": exp, "out_trade_no": "override"}}
		res, err := f.pay.CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: tt.method, Request: in})
		if err != nil || !res.GetOk() {
			t.Fatalf("create: %v", err)
		}
		u, err := url.Parse(res.PayUrl)
		if err != nil || u.Host != "openapi-sandbox.dl.alipaydev.com" {
			t.Fatal("not sandbox")
		}
		biz := f.signedParams(t, u.Query(), tt.api)
		notify := tt.notify
		if notify == "" {
			notify = f.cfg.DefaultNotify
		}
		if u.Query().Get("notify_url") != notify || u.Query().Get("return_url") != f.cfg.DefaultReturn || biz["product_code"] != tt.code || biz["subject"] != in.Subject || biz["out_trade_no"] != tt.order || biz["total_amount"] != "10.01" || biz["seller_id"] != f.cfg.SellerID || biz["time_expire"] != time.Unix(ttl, 0).In(time.FixedZone("CST", 8*3600)).Format(time.DateTime) || res.Extra["expires_at"] != exp || res.Extra["pay_type"] != "redirect" || res.TradeNo != "" {
			t.Errorf("invalid %s params: %v", tt.method, biz)
		}
	}
	for _, edit := range []func(*pluginv1.PaymentCreateRequest){
		func(r *pluginv1.PaymentCreateRequest) { r.Amount = 0 },
		func(r *pluginv1.PaymentCreateRequest) { r.Currency = "USD" },
		func(r *pluginv1.PaymentCreateRequest) { r.Extra = map[string]string{"expires_at": "1"} },
		func(r *pluginv1.PaymentCreateRequest) { r.Extra = map[string]string{"expires_at": "bad"} },
		func(r *pluginv1.PaymentCreateRequest) { r.NotifyUrl = "broken" },
		func(r *pluginv1.PaymentCreateRequest) { r.ReturnUrl = "javascript:alert(1)" },
	} {
		in := &pluginv1.PaymentCreateRequest{OrderNo: "ORD-1", Amount: 1, Subject: "test"}
		edit(in)
		if res, err := f.pay.CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: "alipay_page", Request: in}); err == nil || res.GetOk() {
			t.Errorf("invalid request accepted: %v", in)
		}
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (fn transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func (f *alipayTest) respond(t *testing.T, method string, fields map[string]string, payload string, tamper bool) {
	t.Helper()
	f.pay.core.client.GetHttpClient().SetTransport(f.signedResponse(t, method, fields, payload, tamper))
}

func (f *alipayTest) signedResponse(t *testing.T, method string, fields map[string]string, payload string, tamper bool) transportFunc {
	t.Helper()
	return func(r *http.Request) (*http.Response, error) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		biz := f.signedParams(t, r.PostForm, method)
		for k, want := range fields {
			if biz[k] != want {
				t.Errorf("%s %s=%s want %s", method, k, biz[k], want)
			}
		}
		if method == "precreate" && (r.PostForm.Get("notify_url") != f.cfg.DefaultNotify || biz["time_expire"] == "") {
			t.Fatal("missing notify URL or expiration")
		}
		digest := sha256.Sum256([]byte(payload))
		sig, err := rsa.SignPKCS1v15(rand.Reader, f.gateway, crypto.SHA256, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		if tamper {
			sig[0] ^= 1
		}
		body := fmt.Sprintf(`{"alipay_trade_%s_response":%s,"sign":"%s"}`, strings.ReplaceAll(method, ".", "_"), payload, base64.StdEncoding.EncodeToString(sig))
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
}

func TestPrecreateAndQuery(t *testing.T) {
	f := newAlipayTest(t)
	const qr = "https://qr.alipay.com/example"
	f.respond(t, "precreate", map[string]string{"total_amount": "0.01", "out_trade_no": "R-9"}, `{"code":"10000","out_trade_no":"R-9","qr_code":"`+qr+`"}`, false)
	res, err := f.pay.CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: "alipay_precreate", Request: &pluginv1.PaymentCreateRequest{OrderNo: "R-9", Amount: 1, Subject: "充值"}})
	if err != nil || !res.GetOk() || res.PayUrl != qr || res.Extra["qr_code"] != qr || res.Extra["pay_type"] != "qr" {
		t.Fatalf("QR create: %v %v", res, err)
	}
	expires, _ := strconv.ParseInt(res.Extra["expires_at"], 10, 64)
	if delta := expires - time.Now().Unix(); delta < 895 || delta > 900 {
		t.Errorf("expiration: %d", delta)
	}
	req := &pluginv1.QueryPaymentRpcRequest{Method: "alipay_precreate", OrderNo: "R-9"}
	for _, tt := range []struct {
		state, amount, order string
		tamper               bool
		want                 pluginv1.PaymentStatus
	}{
		{"WAIT_BUYER_PAY", "0.01", "R-9", false, pluginv1.PaymentStatus_PAYMENT_STATUS_PENDING},
		{"TRADE_SUCCESS", "0.01", "R-9", false, pluginv1.PaymentStatus_PAYMENT_STATUS_PAID},
		{"TRADE_CLOSED", "0.01", "R-9", false, pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED},
		{"TRADE_FINISHED", "0.01", "R-9", true, 0},
		{"TRADE_SUCCESS", "0.01", "R-8", false, 0},
		{"TRADE_SUCCESS", "0.009", "R-9", false, 0},
		{"UNKNOWN", "0.01", "R-9", false, 0},
	} {
		f.respond(t, "query", map[string]string{"out_trade_no": "R-9"}, fmt.Sprintf(`{"code":"10000","out_trade_no":"%s","trade_no":"20260101234","trade_status":"%s","total_amount":"%s"}`, tt.order, tt.state, tt.amount), tt.tamper)
		resp, err := f.pay.QueryPayment(t.Context(), req)
		if tt.want == 0 {
			if err == nil || resp.GetOk() {
				t.Errorf("unsafe success for %+v", tt)
			}
		} else if err != nil || !resp.GetOk() || resp.Status != tt.want || resp.Amount != 1 || resp.TradeNo != "20260101234" {
			t.Errorf("%+v result: %v %v", tt, resp, err)
		}
	}
}

func TestCloseAndRefund(t *testing.T) {
	f := newAlipayTest(t)
	const ids = `"out_trade_no":"R-1","trade_no":"20260101234"`
	req := &pluginv1.QueryPaymentRpcRequest{Method: "alipay_wap", OrderNo: "R-1"}
	for _, tc := range []struct {
		payload    string
		tamper, ok bool
	}{
		{`{"code":"10000",` + ids + `}`, false, true},
		{`{"code":"10000",` + ids + `}`, true, false},
		{`{"code":"40004","sub_code":"ACQ.TRADE_NOT_EXIST","sub_msg":"PRIVATE-SECRET"}`, false, false},
	} {
		f.respond(t, "close", map[string]string{"out_trade_no": "R-1"}, tc.payload, tc.tamper)
		res, err := f.pay.ClosePayment(t.Context(), req)
		if res.GetOk() != tc.ok || (tc.ok && res.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED) || (!tc.ok && (err == nil || strings.Contains(err.Error(), "PRIVATE-SECRET"))) {
			t.Errorf("close %v %v", res, err)
		}
	}
	refund := &pluginv1.RefundRpcRequest{Method: "alipay_page", OrderNo: "R-1", TradeNo: "20260101234", RefundNo: "RF-1", Amount: 29, TotalAmount: 100, Reason: "退款"}
	for _, tamper := range []bool{false, true} {
		f.respond(t, "refund", map[string]string{"out_trade_no": "R-1", "out_request_no": "RF-1", "refund_amount": "0.29", "refund_reason": "退款"}, `{"code":"10000",`+ids+`,"fund_change":"Y","refund_fee":"0.29"}`, tamper)
		res, err := f.pay.Refund(t.Context(), refund)
		if !tamper && (err != nil || !res.GetOk() || res.RefundNo != "RF-1" || res.Status != pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED) || tamper && (err == nil || res.GetOk()) {
			t.Errorf("refund %v %v", res, err)
		}
	}
	refund.Amount = 101
	if res, err := f.pay.Refund(t.Context(), refund); err == nil || res.GetOk() {
		t.Error("excessive refund accepted")
	}
}

func TestRepeatedRefundVerifiesIndividualResult(t *testing.T) {
	f := newAlipayTest(t)
	req := &pluginv1.RefundRpcRequest{Method: "alipay_page", OrderNo: "R-1", RefundNo: "RF-1", Amount: 29, TotalAmount: 100}
	const ids = `"out_trade_no":"R-1","trade_no":"20260101234"`
	idsSent := map[string]string{"out_trade_no": "R-1", "out_request_no": "RF-1"}
	for _, amount := range []string{"0.29", "0.30"} {
		calls := []transportFunc{
			f.signedResponse(t, "refund", idsSent, `{"code":"10000",`+ids+`,"fund_change":"N","refund_fee":"0.70"}`, false),
			f.signedResponse(t, "fastpay.refund.query", idsSent, `{"code":"10000",`+ids+`,"out_request_no":"RF-1","refund_amount":"`+amount+`","refund_status":"REFUND_SUCCESS"}`, false),
		}
		f.pay.core.client.GetHttpClient().SetTransport(transportFunc(func(r *http.Request) (*http.Response, error) {
			if len(calls) == 0 {
				t.Fatal("unexpected extra refund call")
			}
			next := calls[0]
			calls = calls[1:]
			return next(r)
		}))
		res, err := f.pay.Refund(t.Context(), req)
		if len(calls) != 0 || (amount == "0.29" && (err != nil || res.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED)) || (amount == "0.30" && (err == nil || res.GetOk())) {
			t.Errorf("refund confirmation %s: %v %v", amount, res, err)
		}
	}
}
