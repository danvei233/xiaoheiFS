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
	for _, reply := range []string{`{"code":0}`, `{"code":1}`, `{}`, `{"code":null}`} {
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
			if reply == `{"code":0}` {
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
