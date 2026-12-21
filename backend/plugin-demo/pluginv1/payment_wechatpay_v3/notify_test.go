package main

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	pluginv1 "xiaoheiplay/plugin/v1"
)

const (
	testKey   = "01234567890123456789012345678901"
	paidOrder = `{"appid":"wx-test","mchid":"10001","out_trade_no":"ORDER-123","trade_type":"NATIVE","transaction_id":"PLAT-999","trade_state":"SUCCESS","amount":{"total":1234,"payer_total":1200,"currency":"CNY"},"success_time":"2026-02-20T09:12:45+08:00"}`
)

func testRSA(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func testConfig(t *testing.T, merchant, platform *rsa.PrivateKey) string {
	t.Helper()
	pub, err := x509.MarshalPKIXPublicKey(&platform.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := json.Marshal(map[string]any{
		"app_id": "wx-test", "mch_id": "10001", "merchant_serial_no": "ABCDEF",
		"merchant_private_key_pem": base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(merchant)),
		"api_v3_key":               testKey, "wechat_public_key_id": "PUB_KEY_ID_TEST",
		"wechat_public_key_pem": string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pub})),
		"default_notify_url":    "https://shop.example/notify",
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(cfg)
}

func testPlugin(t *testing.T) (*payServer, *rsa.PrivateKey, *rsa.PrivateKey) {
	t.Helper()
	merchant, platform := testRSA(t), testRSA(t)
	core := new(coreServer)
	r, err := core.Init(t.Context(), &pluginv1.InitRequest{InstanceId: "shop", ConfigJson: testConfig(t, merchant, platform)})
	if err != nil || !r.GetOk() {
		t.Fatalf("init: %v, %v", r, err)
	}
	return &payServer{core: core}, merchant, platform
}

// Sign synthetic responses independently of the SDK.
func signedHeaders(key *rsa.PrivateKey, body string, at time.Time) http.Header {
	ts := fmt.Sprint(at.Unix())
	nonce := "sig-nonce"
	sum := sha256.Sum256([]byte(ts + "\n" + nonce + "\n" + body + "\n"))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		panic(err)
	}
	h := make(http.Header)
	h.Set("Wechatpay-Timestamp", ts)
	h.Set("Wechatpay-Nonce", nonce)
	h.Set("Wechatpay-Serial", "PUB_KEY_ID_TEST")
	h.Set("Wechatpay-Signature", base64.StdEncoding.EncodeToString(sig))
	return h
}

func encryptedFixture(t *testing.T, transaction, additional string) (string, string) {
	t.Helper()
	block, err := aes.NewCipher([]byte(testKey))
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := make([]byte, 9)
	if _, err := rand.Read(nonce); err != nil {
		t.Fatal(err)
	}
	nonce = []byte(base64.RawURLEncoding.EncodeToString(nonce))
	ciphertext := gcm.Seal(nil, nonce, []byte(transaction), []byte(additional))
	return string(nonce), base64.StdEncoding.EncodeToString(ciphertext)
}

func testNotify(t *testing.T, platform *rsa.PrivateKey, transaction string, at time.Time) *pluginv1.VerifyNotifyRequest {
	t.Helper()
	nonce, ciphertext := encryptedFixture(t, transaction, "transaction")
	body := fmt.Sprintf(`{"id":"test-id","resource_type":"encrypt-resource","event_type":"TRANSACTION.SUCCESS","resource":{"original_type":"transaction","algorithm":"AEAD_AES_256_GCM","associated_data":"transaction","nonce":%q,"ciphertext":%q}}`, nonce, ciphertext)
	raw := &pluginv1.RawHttpRequest{Method: "POST", Body: []byte(body), Headers: map[string]*pluginv1.StringList{}}
	for k, v := range signedHeaders(platform, body, at) {
		raw.Headers[strings.ToLower(k)] = &pluginv1.StringList{Values: v}
	}
	return &pluginv1.VerifyNotifyRequest{Method: "wechat_native", Raw: raw}
}

func TestVerifyNotify(t *testing.T) {
	p, _, platform := testPlugin(t)
	now := time.Now()
	ok := testNotify(t, platform, paidOrder, now)
	res, err := p.VerifyNotify(t.Context(), ok)
	if err != nil || !res.GetOk() || res.GetStatus() != pluginv1.PaymentStatus_PAYMENT_STATUS_PAID || res.TradeNo != "PLAT-999" || res.OrderNo != "ORDER-123" || res.Amount != 1234 || res.PaidAtUnix == 0 || res.AckBody != `{"code":"SUCCESS","message":"SUCCESS"}` {
		t.Fatalf("verify: %v, %v", res, err)
	}
	for method, tradeType := range map[string]string{"wechat_jsapi": "JSAPI", "wechat_h5": "MWEB"} {
		txn := strings.NewReplacer("ORDER-123", "RECHARGE-123", "NATIVE", tradeType).Replace(paidOrder)
		req := testNotify(t, platform, txn, now)
		req.Method = method
		r, err := p.VerifyNotify(t.Context(), req)
		if err != nil || !r.GetOk() || r.OrderNo != "RECHARGE-123" || r.Amount != 1234 || r.TradeNo != "PLAT-999" {
			t.Fatalf("%s recharge callback: %v", method, err)
		}
	}
	tampered := testNotify(t, platform, paidOrder, now)
	tampered.Raw.Body = append(tampered.Raw.Body, ' ')
	unknown := testNotify(t, platform, paidOrder, now)
	unknown.Raw.Headers["wechatpay-serial"].Values = []string{"PUB_KEY_ID_UNKNOWN"}
	wrongMethod := testNotify(t, platform, paidOrder, now)
	wrongMethod.Method = "wechat_jsapi"
	duplicate := testNotify(t, platform, paidOrder, now)
	duplicate.Raw.Headers["Wechatpay-Nonce"] = duplicate.Raw.Headers["wechatpay-nonce"]
	for name, req := range map[string]*pluginv1.VerifyNotifyRequest{
		"duplicate": duplicate,
		"tampered":  tampered, "unknown key": unknown, "wrong method": wrongMethod,
		"stale":          testNotify(t, platform, paidOrder, now.Add(-6*time.Minute)),
		"wrong merchant": testNotify(t, platform, strings.Replace(paidOrder, "10001", "10002", 1), now),
		"wrong app":      testNotify(t, platform, strings.Replace(paidOrder, "wx-test", "wx-other", 1), now),
		"wrong currency": testNotify(t, platform, strings.Replace(paidOrder, "CNY", "USD", 1), now),
		"empty trade":    testNotify(t, platform, strings.Replace(paidOrder, "PLAT-999", "", 1), now),
		"unpaid":         testNotify(t, platform, strings.Replace(paidOrder, "SUCCESS", "NOTPAY", 1), now),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := p.VerifyNotify(t.Context(), req)
			if err == nil || got.GetOk() || got.GetAckBody() != "" {
				t.Fatalf("accepted invalid notification: %v", got)
			}
		})
	}
}
