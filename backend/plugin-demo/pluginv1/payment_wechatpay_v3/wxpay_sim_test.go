package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pluginv1 "xiaoheiplay/plugin/v1"
)

// TestWXPaySim runs against puppyhe/wxpay-sim in a disposable directory.
// No merchant configuration or external callback server is needed.
func TestWXPaySim(t *testing.T) {
	bin := os.Getenv("WXPAY_SIM_BIN")
	if bin == "" {
		t.Skip("set WXPAY_SIM_BIN to a local wxpay-sim executable")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"cert", "public_key"} {
		t.Run(mode, func(t *testing.T) {
			base, g := startWXPaySim(t, bin, mode)
			p := &payServer{core: &coreServer{current: g}}
			if mode == "cert" && !testing.Short() {
				t.Run("expiry", func(t *testing.T) { checkSimExpiry(t, base, p) })
			}
			for method, kind := range map[string]string{"wechat_native": "qr", "wechat_h5": "redirect", "wechat_jsapi": "jsapi"} {
				t.Run(method, func(t *testing.T) { checkSimPayment(t, base, p, method, kind) })
			}
		})
	}
}

var simHTTP = &http.Client{Timeout: 5 * time.Second}

func simRequest(t *testing.T, endpoint, body string, dest any) {
	t.Helper()
	var r *http.Response
	var err error
	if body == "" {
		r, err = simHTTP.Get(endpoint)
	} else {
		r, err = simHTTP.Post(endpoint, "application/json", strings.NewReader(body))
	}
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if r.StatusCode/100 != 2 {
		t.Fatalf("simulator %s: %s", endpoint, r.Status)
	}
	if dest != nil {
		if err = json.NewDecoder(r.Body).Decode(dest); err != nil {
			t.Fatal(err)
		}
	}
}

func startWXPaySim(t *testing.T, bin, mode string) (string, *gateway) {
	t.Helper()
	dir := t.TempDir()
	initCmd := exec.CommandContext(t.Context(), bin, "init")
	initCmd.Dir = dir
	if err := initCmd.Run(); err != nil {
		t.Fatal("wxpay-sim init:", err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "data", "merchants", "*", "merchant.json"))
	if err != nil || len(files) != 1 {
		t.Fatal("expected a single generated merchant")
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		MchID   string   `json:"mchid"`
		Serial  string   `json:"serial_no"`
		Key     string   `json:"apiv3_key"`
		Apps    []string `json:"appids"`
		Private string   `json:"private_key"`
	}
	if json.Unmarshal(data, &m) != nil || len(m.Apps) == 0 {
		t.Fatal("invalid test merchant")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	server := exec.Command(bin, "serve", "-addr", addr, "-strict-sign", "-platform-mode", mode, "-public-base-url", "https://wxsim.example.test")
	server.Dir = dir
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		server.Process.Kill()
		server.Wait()
	})
	base := "http://" + addr
	var platform struct {
		Mode      string `json:"mode"`
		PublicID  string `json:"public_key_id"`
		PublicKey string `json:"public_key_pem"`
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(25 * time.Millisecond) {
		r, err := simHTTP.Get(base + "/mock/api/platform")
		if err != nil {
			continue
		}
		err = json.NewDecoder(r.Body).Decode(&platform)
		r.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		break
	}
	if platform.Mode != mode {
		t.Fatalf("wxpay-sim expected %s, got %q", mode, platform.Mode)
	}
	var opts struct {
		Settings struct {
			StrictSign bool `json:"strict_sign"`
		}
	}
	simRequest(t, base+"/mock/api/settings", "", &opts)
	if !opts.Settings.StrictSign {
		t.Fatal("simulator must verify merchant signatures")
	}
	cfg := config{
		MchID: m.MchID, MerchantSerialNo: m.Serial, APIv3Key: m.Key,
		MerchantPrivateKey: m.Private, AppID: m.Apps[0], TimeoutSec: 5,
	}
	if mode == "public_key" {
		cfg.PublicKeyID, cfg.PublicKey = platform.PublicID, platform.PublicKey
	}
	g, err := newGateway(cfg)
	if err != nil {
		t.Fatal(err)
	}
	g.client.SetProxyHost(base)
	if err = g.loadCertificates(); err != nil {
		t.Fatal(err)
	}
	return base, g
}

func checkSimPayment(t *testing.T, base string, p *payServer, method, kind string) {
	type notice struct {
		result *pluginv1.NotifyVerifyResult
		err    error
	}
	received := make(chan notice, 8)
	callback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(400)
			return
		}
		raw := &pluginv1.RawHttpRequest{Method: r.Method, Body: body, Headers: map[string]*pluginv1.StringList{}}
		for k, v := range r.Header {
			raw.Headers[k] = &pluginv1.StringList{Values: v}
		}
		got, err := p.VerifyNotify(r.Context(), &pluginv1.VerifyNotifyRequest{Method: method, Raw: raw})
		received <- notice{got, err}
		if err != nil {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, got.AckBody)
	}))
	defer callback.Close()
	ctx := t.Context()
	create := func(no string) *pluginv1.QueryPaymentRpcRequest {
		t.Helper()
		in := &pluginv1.PaymentCreateRequest{
			OrderNo: no, Amount: 1234, Currency: "CNY", Subject: "模拟订单",
			NotifyUrl: callback.URL, ReturnUrl: "https://shop.example.test/return",
			Extra: map[string]string{"client_ip": "192.0.2.1", "openid": "o6_bmjrPTlm6_2sgVt7hMZOPfL2M"},
		}
		res, err := p.CreatePayment(ctx, &pluginv1.CreatePaymentRpcRequest{Method: method, Request: in})
		if err != nil || !res.GetOk() || res.Extra["pay_kind"] != kind {
			t.Fatalf("create %s: %v", kind, err)
		}
		exp, err := strconv.ParseInt(res.Extra["expires_at"], 10, 64)
		if err != nil || exp <= time.Now().Unix() || kind == "redirect" && exp > time.Now().Unix()+300 {
			t.Fatal("invalid payment deadline")
		}
		return &pluginv1.QueryPaymentRpcRequest{Method: method, OrderNo: no}
	}
	query := func(req *pluginv1.QueryPaymentRpcRequest, want pluginv1.PaymentStatus) *pluginv1.PaymentQueryResponse {
		t.Helper()
		got, err := p.QueryPayment(ctx, req)
		if err != nil || !got.GetOk() || got.GetStatus() != want {
			t.Fatalf("query want %s got %s: %v", want, got.GetStatus(), err)
		}
		return got
	}
	req := create(fmt.Sprintf("XHP%028x", method))
	query(req, pluginv1.PaymentStatus_PAYMENT_STATUS_PENDING)
	simRequest(t, base+"/mock/api/orders/"+p.core.current.cfg.MchID+"/"+req.OrderNo+"/pay", "{}", nil)
	// A successful HTTP response alone must not authorize settlement.
	simRequest(t, base+"/mock/api/faults", `{"method":"GET","path_prefix":"/v3/pay/transactions/out-trade-no/","probe_signature":true,"remaining":1}`, nil)
	if got, err := p.QueryPayment(ctx, req); status.Code(err) != codes.Unavailable || got.GetOk() {
		t.Fatal("expected rejection of incorrectly signed query response")
	}
	paid := query(req, pluginv1.PaymentStatus_PAYMENT_STATUS_PAID)
	if paid.Amount != 1234 || paid.TradeNo == "" {
		t.Fatal("paid transaction mismatch")
	}
	verify := func(probe bool) {
		t.Helper()
		select {
		case n := <-received:
			v := n.result
			if probe {
				if status.Code(n.err) != codes.Unauthenticated || v.GetOk() {
					t.Fatal("expected invalid callback signature")
				}
			} else if n.err != nil || !v.GetOk() || v.OrderNo != req.OrderNo || v.Amount != paid.Amount || v.TradeNo != paid.TradeNo || v.Status != paid.Status || v.AckBody == "" {
				t.Fatalf("callback mismatch: %v", n.err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("missing notification")
		}
	}
	verify(false)
	var events struct{ Events []struct{ ID string } }
	simRequest(t, base+"/mock/api/events?out_trade_no="+req.OrderNo, "", &events)
	if len(events.Events) != 1 {
		t.Fatal("expected one payment event")
	}
	eventURL := base + "/mock/api/events/" + events.Events[0].ID
	// The handler sees the notification before the simulator records the ACK.
	// Wait for that write before a resend can be overwritten by the previous ACK.
	waitForDelivery := func(seq int, probe bool) {
		t.Helper()
		for until := time.Now().Add(5 * time.Second); time.Now().Before(until); time.Sleep(20 * time.Millisecond) {
			var event struct {
				Attempts []struct{ Accepted, Probe bool }
			}
			simRequest(t, eventURL, "", &event)
			if len(event.Attempts) < seq {
				continue
			}
			last := event.Attempts[seq-1]
			if last.Probe != probe || last.Accepted == probe {
				t.Fatalf("unexpected simulator delivery %d: %+v", seq, last)
			}
			return
		}
		t.Fatalf("simulator did not record notification %d", seq)
	}
	waitForDelivery(1, false)
	resend := eventURL + "/resend"
	simRequest(t, resend, "{}", nil)
	verify(false)
	waitForDelivery(2, false)
	simRequest(t, resend, `{"probe":true}`, nil)
	verify(true)
	waitForDelivery(3, true)
	rf := &pluginv1.RefundRpcRequest{
		Method: method, TradeNo: paid.TradeNo, OrderNo: req.OrderNo,
		RefundNo: "RF-XH-" + kind, Amount: 1234, TotalAmount: 1234,
	}
	refunded, err := p.Refund(ctx, rf)
	if err != nil || refunded.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_REFUNDED || refunded.RefundNo != rf.RefundNo {
		t.Fatalf("refund: %v %s", err, refunded.GetStatus())
	}
	unpaid := create("CLOSE-" + kind)
	closed, err := p.ClosePayment(ctx, unpaid)
	if err != nil || closed.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED {
		t.Fatalf("close: %v", err)
	}
	query(unpaid, pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED)
}

// wxpay-sim enforces a real one-minute minimum. An expired QR still queries
// as NOTPAY until the merchant explicitly closes it.
func checkSimExpiry(t *testing.T, base string, p *payServer) {
	cb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("payment notification for expired order") }))
	defer cb.Close()
	ctx := t.Context()
	req := &pluginv1.QueryPaymentRpcRequest{Method: "wechat_native", OrderNo: "EXP-12345"}
	deadline := time.Now().Add(63 * time.Second).Truncate(time.Second)
	in := &pluginv1.PaymentCreateRequest{OrderNo: req.OrderNo, Amount: 1234, NotifyUrl: cb.URL, Extra: map[string]string{"expires_at": strconv.FormatInt(deadline.Unix(), 10)}}
	res, err := p.CreatePayment(ctx, &pluginv1.CreatePaymentRpcRequest{Method: req.Method, Request: in})
	if err != nil || res.GetExtra()["expires_at"] != in.Extra["expires_at"] {
		t.Fatalf("expiry not preserved: %v", err)
	}
	time.Sleep(time.Until(deadline.Add(time.Second)))
	r, err := simHTTP.Post(base+"/mock/api/orders/"+p.core.current.cfg.MchID+"/"+req.OrderNo+"/pay", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var result struct{ Code string }
	if r.StatusCode != http.StatusBadRequest || json.NewDecoder(r.Body).Decode(&result) != nil || result.Code != "ORDER_CLOSED" {
		t.Fatalf("expired payment got %s", r.Status)
	}
	got, err := p.QueryPayment(ctx, req)
	if err != nil || got.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_PENDING {
		t.Fatalf("expired query: %v %s", err, got.GetStatus())
	}
	if _, err = p.ClosePayment(ctx, req); err != nil {
		t.Fatal(err)
	}
	got, err = p.QueryPayment(ctx, req)
	if err != nil || got.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_CLOSED {
		t.Fatalf("closed query: %v %s", err, got.GetStatus())
	}
}
