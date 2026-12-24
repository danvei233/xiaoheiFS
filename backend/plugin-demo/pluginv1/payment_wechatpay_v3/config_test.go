package main

import (
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestPluginDeclarations(t *testing.T) {
	const dir = "../../../plugins/payment/wechatpay_v3/"
	c := new(coreServer)
	manifest, err := c.GetManifest(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Version      string
		Capabilities struct{ Payment pluginv1.PaymentCapability }
	}
	raw, err := os.ReadFile(dir + "manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	methods, err := new(payServer).ListMethods(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Version != file.Version || len(methods.Methods) != 3 {
		t.Fatal("manifest version or payment method mismatch")
	}
	for _, cap := range []*pluginv1.PaymentCapability{manifest.Payment, &file.Capabilities.Payment} {
		if !slices.Equal(methods.Methods, cap.Methods) || !cap.Query || !cap.Close || !cap.Refund {
			t.Fatal("missing payment capabilities")
		}
	}
	schema, err := c.GetConfigSchema(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(dir + "schemas/config.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) || !json.Valid([]byte(schema.UiSchema)) || strings.TrimSpace(string(raw)) != schema.JsonSchema {
		t.Fatal("invalid or stale packaged schema")
	}
}

func TestWeChatConfiguration(t *testing.T) {
	merchant, platform := testRSA(t), testRSA(t)
	cfg := testConfig(t, merchant, platform)
	core := new(coreServer)
	if h, _ := core.Health(t.Context(), nil); h.Status != pluginv1.HealthStatus_HEALTH_STATUS_ERROR {
		t.Fatal("healthy without client")
	}
	for _, invalid := range []string{
		strings.Replace(cfg, "PUB_KEY_ID_TEST", "", 1),
		strings.Replace(cfg, testKey, "abc", 1),
		strings.Replace(cfg, `"merchant_private_key_pem":`, `"merchant_private_key_pem":"secretExample", "ignored":`, 1),
		strings.Replace(cfg, `"app_id":`, `"timeout_sec":99,"app_id":`, 1),
	} {
		got, err := core.ValidateConfig(t.Context(), &pluginv1.ValidateConfigRequest{ConfigJson: invalid})
		if err != nil || got.GetOk() || strings.Contains(got.Error, "secretExample") {
			t.Fatalf("invalid config did not fail safely: %v", err)
		}
	}
	if r, err := core.ReloadConfig(t.Context(), &pluginv1.ReloadConfigRequest{ConfigJson: cfg}); err != nil || !r.GetOk() {
		t.Fatal("valid reload failed")
	}
	old := core.current
	if r, err := core.ReloadConfig(t.Context(), &pluginv1.ReloadConfigRequest{ConfigJson: "{}"}); err != nil || r.GetOk() || core.current != old {
		t.Fatal("invalid reload replaced client")
	}
	if h, _ := core.Health(t.Context(), nil); h.Status != pluginv1.HealthStatus_HEALTH_STATUS_OK {
		t.Fatal("reload lost client")
	}
}

func TestLegacyPlatformCertificate(t *testing.T) {
	merchant, platform := testRSA(t), testRSA(t)
	var cfg config
	if err := json.Unmarshal([]byte(testConfig(t, merchant, platform)), &cfg); err != nil {
		t.Fatal(err)
	}
	cfg.PublicKeyID, cfg.PublicKey = "", ""
	der, err := x509.MarshalPKCS8PrivateKey(merchant)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MerchantPrivateKey = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	g, err := parseGateway(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	cert := &x509.Certificate{SerialNumber: big.NewInt(123456), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(48 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	der, err = x509.CreateCertificate(rand.Reader, cert, cert, &platform.PublicKey, platform)
	if err != nil {
		t.Fatal(err)
	}
	nonce, ciphertext := encryptedFixture(t, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), "certificate")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v3/certificates" {
			t.Errorf("unexpected request: %v", r.URL)
		}
		fmt.Fprintf(w, `{"data":[{"serial_no":"1E240","effective_time":%q,"expire_time":%q,"encrypt_certificate":{"algorithm":"AEAD_AES_256_GCM","associated_data":"certificate","nonce":%q,"ciphertext":%q}}]}`, cert.NotBefore.Format(time.RFC3339), cert.NotAfter.Format(time.RFC3339), nonce, ciphertext)
	}))
	defer srv.Close()
	g.client.SetProxyHost(srv.URL)
	if err := g.loadCertificates(); err != nil {
		t.Fatal(err)
	}
	p := &payServer{core: &coreServer{current: g}}
	req := testNotify(t, platform, paidOrder, now)
	req.Raw.Headers["wechatpay-serial"].Values = []string{"1E240"}
	if r, err := p.VerifyNotify(t.Context(), req); err != nil || !r.GetOk() {
		t.Fatalf("legacy certificate: %v", err)
	}
}
