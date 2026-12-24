package plugins

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	p "xiaoheiplay/plugin/v1"
)

// Build the shipping plugins and negotiate capabilities through the actual
// host runtime. No network payment is issued: page and form signing is local,
// and the JSAPI request must stop before calling WeChat without an OpenID.
func TestPaymentPluginProcesses(t *testing.T) {
	if testing.Short() {
		t.Skip("builds three executable plugins")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	public, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	priv := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	pub := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: public}))
	root := filepath.Join("..", "..", "..", "..")
	base := t.TempDir()
	host := NewRuntime(base)
	host.policy = func(string) error { return nil } // This test builds its own unsigned fixture.
	for _, tc := range []struct {
		id, method, kind string
		cfg              map[string]string
	}{
		{"alipay_open", "alipay_page", "redirect", map[string]string{"app_id": "2021000000000001", "app_private_key": priv, "alipay_public_key": pub}},
		{"wechatpay_v3", "wechat_jsapi", "jsapi", map[string]string{"app_id": "wx_demo", "mch_id": "1234567890", "merchant_serial_no": "ABCDEF", "api_v3_key": strings.Repeat("x", 32), "merchant_private_key_pem": priv, "wechat_public_key_pem": pub, "wechat_public_key_id": "PUB_KEY_ID_LOCAL"}},
		{"ezpay", "wxpay", "form", map[string]string{"pid": "1001", "merchant_key": "fixture", "submit_url": "https://gateway.example.test/submit.php"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
			defer cancel()
			src := filepath.Join(root, "plugins", "payment", tc.id)
			dst := filepath.Join(base, "payment", tc.id)
			if err := os.MkdirAll(dst, 0700); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(src, "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(dst, "manifest.json"), raw, 0600); err != nil {
				t.Fatal(err)
			}
			manifest, err := ReadManifest(dst)
			if err != nil {
				t.Fatal(err)
			}
			entry := manifest.Binaries[runtime.GOOS+"_"+runtime.GOARCH]
			if entry == "" {
				t.Skip("platform not packaged")
			}
			cmd := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(dst, entry), "./plugin-demo/pluginv1/payment_"+tc.id)
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compile: %v %s", err, out)
			}
			cfg, err := json.Marshal(tc.cfg)
			if err != nil {
				t.Fatal(err)
			}
			caps, err := host.Start(ctx, "payment", tc.id, "fixture", string(cfg))
			if err != nil {
				t.Fatal(err)
			}
			defer host.Stop("payment", tc.id, "fixture")
			proc, ok := host.GetRunning("payment", tc.id, "fixture")
			if !ok || proc.payment == nil || !caps.GetPayment().GetQuery() || caps.Payment.GetClose() != (tc.id != "ezpay") {
				t.Fatal("missing settlement capability")
			}
			for _, prefix := range []string{"/api/v1/", "/api/v1/wallet/"} {
				req := &p.PaymentCreateRequest{OrderNo: "XHP0123456789012345678901234567", Amount: 1234, Currency: "CNY", Subject: "fixture", NotifyUrl: "https://shop.example.test" + prefix + "payments/notify/" + tc.id + "." + tc.method, ReturnUrl: "https://shop.example.test/console", Extra: map[string]string{"client_ip": "192.0.2.1", "device": "pc"}}
				res, err := proc.payment.CreatePayment(ctx, &p.CreatePaymentRpcRequest{Method: tc.method, Request: req})
				if tc.kind == "jsapi" {
					if status.Code(err) != codes.InvalidArgument || !strings.Contains(err.Error(), "openid") {
						t.Fatal("missing openid was not rejected locally")
					}
					continue
				}
				if err != nil || !res.GetOk() || res.Extra["pay_type"] != tc.kind {
					t.Fatalf("bad %s response, err=%v", tc.kind, err)
				}
				if tc.kind == "form" && res.Extra["out_trade_no"] != req.OrderNo {
					t.Fatal("merchant number changed")
				}
				if tc.kind == "redirect" && !strings.HasPrefix(res.PayUrl, "https://") {
					t.Fatal("missing signed URL")
				}
			}
		})
	}
}
