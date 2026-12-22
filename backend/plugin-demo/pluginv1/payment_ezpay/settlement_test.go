package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func fixturePay(gateway string) *payServer {
	return &payServer{core: &coreServer{cfg: config{GatewayBaseURL: gateway, PID: "1001", MerchantKey: "fixture-secret", SignKeyMode: "plain"}}}
}

func TestNotificationBindsSignedPayment(t *testing.T) {
	pay := fixturePay("https://gateway.example")
	params := map[string]string{"pid": "1001", "out_trade_no": "W01-wx-020", "type": "wxpay", "trade_no": "G9", "money": "19.20", "trade_status": "TRADE_SUCCESS", "sign_type": "MD5"}
	for _, tc := range []struct{ key, value string }{
		{"pid", ""}, {"pid", "1002"}, {"type", ""}, {"type", "qqpay"}, {"trade_no", ""}, {"out_trade_no", ""}, {"money", ""}, {"money", "-1.00"}, {"money", "0"}, {"money", "12.345"}, {"money", "92233720368547758.08"}, {"money", "1e3"}, {"money", "+12.00"}, {"money", "1."}, {"trade_status", ""}, {"trade_status", "1"}, {"trade_status", "trade_success"}, {"sign_type", "SHA1"}, {"bad_sign", "1"}, {"duplicate", "pid"}, {"duplicate", "money"}, {"valid", "GET"}, {"valid", "POST"},
	} {
		t.Run(tc.key+"_"+tc.value, func(t *testing.T) {
			p := make(map[string]string)
			for k, v := range params {
				p[k] = v
			}
			if _, ok := p[tc.key]; ok {
				p[tc.key] = tc.value
			}
			p["sign"] = signEZPay(p, pay.core.cfg.MerchantKey, "plain")
			if tc.key == "bad_sign" {
				p["money"] = "20.00"
			}
			q := url.Values{}
			for k, v := range p {
				q.Set(k, v)
			}
			raw := &pluginv1.RawHttpRequest{Method: "GET", RawQuery: q.Encode()}
			if tc.value == "POST" {
				raw.Method = "POST"
				raw.RawQuery = ""
				raw.Body = []byte(q.Encode())
			}
			if tc.key == "duplicate" {
				raw.RawQuery += "&" + tc.value + "=1"
			}
			got, err := pay.VerifyNotify(t.Context(), &pluginv1.VerifyNotifyRequest{Method: "wxpay", Raw: raw})
			if tc.key == "valid" {
				if err != nil || !got.GetOk() || got.GetOrderNo() != "W01-wx-020" || got.GetTradeNo() != "G9" || got.GetAmount() != 1920 || got.GetAckBody() != "success" || got.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_PAID {
					t.Fatalf("notify %v %v", got, err)
				}
				return
			}
			if got.GetStatus() == pluginv1.PaymentStatus_PAYMENT_STATUS_PAID || got.GetAckBody() != "" {
				t.Fatalf("invalid payment accepted %v %v", got, err)
			}
		})
	}
}

func TestQueryPHPOrder(t *testing.T) {
	const success = `{"code":1,"pid":1001,"type":"wxpay","trade_no":"G9","out_trade_no":"W01","money":"19.20","status":1}`
	for _, tc := range []struct {
		from, to string
		want     pluginv1.PaymentStatus
	}{
		{"", "", pluginv1.PaymentStatus_PAYMENT_STATUS_PAID}, {`"status":1`, `"status":"0"`, pluginv1.PaymentStatus_PAYMENT_STATUS_PENDING}, {`"code":1`, `"code":0`, 0}, {"1001", "1999", 0}, {"wxpay", "alipay", 0}, {"W01", "W02", 0}, {"G9", "G7", 0}, {"19.20", "0", 0}, {"19.20", "10.999", 0}, {`"status":1`, `"status":3`, 0},
	} {
		t.Run(tc.to, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != "GET" || q.Get("act") != "order" || q.Get("pid") != "1001" || q.Get("key") != "fixture-secret" || q.Get("trade_no") != "G9" {
					t.Errorf("invalid query request")
				}
				fmt.Fprint(w, strings.Replace(success, tc.from, tc.to, 1))
			}))
			defer ts.Close()
			got, err := fixturePay(ts.URL).QueryPayment(t.Context(), &pluginv1.QueryPaymentRpcRequest{Method: "wxpay", OrderNo: "W01", TradeNo: "G9"})
			if tc.want == 0 {
				if err == nil || got.GetOk() {
					t.Fatalf("accepted %v", got)
				}
				return
			}
			if err != nil || !got.GetOk() || got.GetStatus() != tc.want || got.GetAmount() != 1920 || got.GetTradeNo() != "G9" {
				t.Fatalf("query %v %v", got, err)
			}
		})
	}
}

func TestQueryOrderNoAndCredentials(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api.php" {
			t.Error("followed redirect")
			return
		}
		if r.URL.Query().Get("out_trade_no") != "1234" {
			t.Errorf("merchant reference changed")
		}
		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	pay := fixturePay(ts.URL)
	req := &pluginv1.QueryPaymentRpcRequest{Method: "wxpay", OrderNo: "1234"}
	if _, err := pay.QueryPayment(t.Context(), req); err == nil {
		t.Fatal("redirect accepted")
	}
	ts.Close()
	if _, err := pay.QueryPayment(t.Context(), req); err == nil || strings.Contains(err.Error(), "fixture-secret") {
		t.Fatalf("unsafe query error %v", err)
	}
}

func TestRefundRequiresOptInAndExplicitZeroCode(t *testing.T) {
	const extended = `{"code":0,"trade_no":"G9","out_trade_no":"W01","uid":"1001","money":"1.23","refund_no":"33"}`
	for _, reply := range []string{
		`{"code":0}`, extended, `{"code":1}`, `{}`, `{"code":null}`,
		strings.Replace(extended, "G9", "G8", 1),
		strings.Replace(extended, "W01", "W02", 1),
		strings.Replace(extended, "1001", "1002", 1),
		strings.Replace(extended, "1.23", "1.24", 1),
		strings.Replace(extended, "1.23", "1.234", 1),
	} {
		t.Run(reply, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.RawQuery != "act=refund" || r.PostFormValue("pid") != "1001" || r.PostFormValue("key") != "fixture-secret" || r.PostFormValue("trade_no") != "G9" || r.PostFormValue("money") != "1.23" {
					t.Error("invalid refund request")
				}
				fmt.Fprint(w, reply)
			}))
			defer ts.Close()
			pay := fixturePay(ts.URL)
			req := &pluginv1.RefundRpcRequest{Method: "alipay", RefundNo: "R1", TradeNo: "G9", OrderNo: "W01", Amount: 123, TotalAmount: 1000}
			if _, err := pay.Refund(t.Context(), req); status.Code(err) != codes.Unimplemented {
				t.Fatalf("refund enabled by default %v", err)
			}
			if err := json.Unmarshal([]byte(`{"refund_enabled":true}`), &pay.core.cfg); err != nil {
				t.Fatal(err)
			}
			result, err := pay.Refund(t.Context(), req)
			if reply == `{"code":0}` || reply == extended {
				if err != nil || !result.GetOk() || result.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED || result.GetRefundNo() != "R1" {
					t.Fatalf("refund %v %v", result, err)
				}
			} else if err == nil || result.GetOk() {
				t.Fatal("accepted failed refund")
			}
		})
	}
}

func TestMAPIHonorsCancellation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("requested after cancellation") }))
	defer ts.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := fixturePay(ts.URL).CreatePayment(ctx, &pluginv1.CreatePaymentRpcRequest{Method: "wxpay", Request: &pluginv1.PaymentCreateRequest{OrderNo: "W1", Amount: 100, NotifyUrl: "https://host.example/notify", ReturnUrl: "https://host.example/return", Extra: map[string]string{"client_ip": "127.0.0.1", "device": "pc"}}})
	if err == nil {
		t.Fatal("expected cancellation")
	}
}

func TestEmbeddedConfigMatchesPackage(t *testing.T) {
	core := &coreServer{}
	cfg, err := core.GetConfigSchema(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"config.schema.json": cfg.JsonSchema, "config.ui.json": cfg.UiSchema} {
		data, err := os.ReadFile("../../../plugins/payment/ezpay/schemas/" + name)
		if err != nil || !json.Valid(data) || strings.TrimSpace(string(data)) != want {
			t.Fatalf("invalid or stale %s: %v", name, err)
		}
	}
	for _, tc := range []struct {
		endpoint string
		want     bool
	}{{"https://merchant.example", true}, {"http://merchant.example", false}, {"javascript:bad()", false}, {"https://foo@merchant.example", false}, {"", false}} {
		raw, _ := json.Marshal(config{GatewayBaseURL: tc.endpoint, PID: "1", MerchantKey: "test"})
		got, err := core.ValidateConfig(t.Context(), &pluginv1.ValidateConfigRequest{ConfigJson: string(raw)})
		if err != nil || got.GetOk() != tc.want {
			t.Errorf("validation for %v: %v %v", tc, got, err)
		}
	}
}

func TestFindOrderRequiresOneExactMatch(t *testing.T) {
	const one = `{"pid":"1001","type":"wxpay","trade_no":"G9","out_trade_no":"W01","money":"19.20","trade_status":"TRADE_SUCCESS"}`
	for _, data := range []string{one, one + "," + one, ""} {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.PostFormValue("order_no") != "W01" || r.PostFormValue("type") != "1" {
				t.Error("invalid order query")
			}
			fmt.Fprintf(w, `{"code":200,"data":[%s]}`, data)
		}))
		pay := fixturePay(ts.URL)
		pay.core.cfg.QueryAPIURL = ts.URL + "/api/findorder"
		got, err := pay.QueryPayment(t.Context(), &pluginv1.QueryPaymentRpcRequest{Method: "wxpay", OrderNo: "W01"})
		ts.Close()
		if (data == one) != (err == nil && got.GetStatus() == pluginv1.PaymentStatus_PAYMENT_STATUS_PAID) {
			t.Fatalf("query %v %v", got, err)
		}
	}
}

func TestMAPIRejectsUnsafeRedirect(t *testing.T) {
	for _, target := range []string{"javascript:alert(1)", "http://example.net", "https://example.net@bad.example"} {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"code":1,"trade_no":"G9","payurl":%q}`, target)
		}))
		_, err := fixturePay(ts.URL).CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: "wxpay", Request: &pluginv1.PaymentCreateRequest{OrderNo: "W01", Amount: 123, NotifyUrl: "https://host.example/notify", ReturnUrl: "https://host.example/return", Extra: map[string]string{"client_ip": "127.0.0.1"}}})
		ts.Close()
		if err == nil {
			t.Errorf("accepted %s", target)
		}
	}
}

func TestMAPIMiniProgramScheme(t *testing.T) {
	for _, tc := range []struct {
		target string
		valid  bool
	}{
		{"weixin://dl/business/?ticket=xxx", true},
		{"weixin://dl/business?ticket=xxx", true},
		{"weixin://dl/business//?ticket=xxx", false},
		{"weixin://dl.example/business/?ticket=xxx", false},
		{"weixin://user@dl/business/?ticket=xxx", false},
		{"weixin://dl/business/", false},
		{"weixin://dl/business/?ticket=xxx#fragment", false},
		{"weixin://dl/business%2F?ticket=xxx", false},
		{"javascript:alert(1)", false},
	} {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"code":1,"trade_no":"G9","urlscheme":%q}`, tc.target)
		}))
		got, err := fixturePay(ts.URL).CreatePayment(t.Context(), &pluginv1.CreatePaymentRpcRequest{Method: "wxpay", Request: &pluginv1.PaymentCreateRequest{OrderNo: "W01", Amount: 123, NotifyUrl: "https://host.example/notify", ReturnUrl: "https://host.example/return", Extra: map[string]string{"client_ip": "127.0.0.1"}}})
		ts.Close()
		if (err == nil) != tc.valid || (tc.valid && (got.GetExtra()["pay_kind"] != "urlscheme" || got.GetExtra()["urlscheme"] != tc.target)) {
			t.Errorf("scheme %q: valid=%v, err=%v", tc.target, tc.valid, err)
		}
	}
}

// Fixed callbacks from maajiko/Epay a4d0f04 creat_callback with the
// synthetic fixturePay merchant. Do not calculate these with the Go signer:
// PHP casts money to float and encodes spaces as '+' and literal '+' as '%2B'.
func TestPHPCallbackFixtures(t *testing.T) {
	const prefix = "pid=1001&trade_no=2026122200137900055&out_trade_no="
	for _, tc := range []struct {
		order, method, money, signature string
		cents                           int64
	}{
		{"XHP1234567890123456789012345678", "wxpay", "12.34", "0973b80f50314a8bd536f73e38f77af9", 1234},
		{"XHP1234567890123456789012345679", "alipay", "12", "3453fa89e599cff3e5d5e1f92a344fcb", 1200},
		{"XHP1234567890123456789012345680", "qqpay", "19.2", "dc0bb096f55d9f5b4419de42842c99b8", 1920},
		{"XHP1234567890123456789012345681", "wxpay", "0.01", "bb9bfce570978e5e065bab8266e04266", 1},
	} {
		q := prefix + tc.order + "&type=" + tc.method + "&name=%E6%B5%8B%E8%AF%95+%E8%AE%A2%E5%8D%95&money=" + tc.money +
			"&trade_status=TRADE_SUCCESS&param=abc%2B123&sign=" + tc.signature + "&sign_type=MD5"
		pay := fixturePay("https://gateway.example")
		for _, raw := range []*pluginv1.RawHttpRequest{{Method: "GET", RawQuery: q}, {Method: "POST", Body: []byte(q)}} {
			got, err := pay.VerifyNotify(t.Context(), &pluginv1.VerifyNotifyRequest{Method: tc.method, Raw: raw})
			if err != nil || !got.GetOk() || got.Amount != tc.cents || got.OrderNo != tc.order || got.TradeNo != "2026122200137900055" || got.AckBody != "success" {
				t.Errorf("%s %s %s: unexpected PHP notification result: %v", tc.method, tc.money, raw.Method, err)
			}
		}
	}
}
