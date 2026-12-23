package main

import (
	"context"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // GoPay loads Asia/Shanghai even on minimal deployment images.

	"github.com/go-pay/gopay/alipay"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"xiaoheiplay/pkg/pluginsdk"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type config struct {
	AppID         string `json:"app_id"`
	PrivateKey    string `json:"app_private_key"`
	AliPublicKey  string `json:"alipay_public_key"`
	SellerID      string `json:"seller_id"`
	IsProd        bool   `json:"is_prod"`
	DefaultNotify string `json:"default_notify_url"`
	DefaultReturn string `json:"default_return_url"`
	TimeoutSec    int    `json:"timeout_sec"`
}

type coreServer struct {
	pluginv1.UnimplementedCoreServiceServer

	mu     sync.RWMutex
	cfg    config
	client *alipay.Client
}

var methods = []string{"alipay_wap", "alipay_page", "alipay_precreate"}

func (s *coreServer) GetManifest(context.Context, *pluginv1.Empty) (*pluginv1.Manifest, error) {
	return &pluginv1.Manifest{
		PluginId:    "alipay_open",
		Name:        "Alipay Open Platform",
		Version:     "1.1.0",
		Description: "支付宝手机网站、电脑网站与当面付扫码支付，支持查单、关单和原路退款。",
		Payment:     &pluginv1.PaymentCapability{Methods: slices.Clone(methods), Query: true, Close: true, Refund: true},
	}, nil
}

func (s *coreServer) GetConfigSchema(context.Context, *pluginv1.Empty) (*pluginv1.ConfigSchema, error) {
	return &pluginv1.ConfigSchema{
		JsonSchema: `{
  "title": "支付宝开放平台",
  "type": "object",
  "properties": {
    "app_id": {"type":"string","title":"应用 App ID","description":"与应用私钥及支付宝公钥属于同一应用和环境。"},
    "app_private_key": {"type":"string","title":"应用私钥","format":"password","description":"RSA2 应用私钥，支持 PKCS#1 或 PKCS#8 的 PEM 或 Base64。"},
    "alipay_public_key": {"type":"string","title":"支付宝公钥","format":"password","description":"使用开放平台提供的支付宝公钥（PKIX PEM 或 Base64），用于验签。"},
    "seller_id": {"type":"string","title":"卖家 ID（推荐）","description":"填写收款方 PID 后，回调必须携带匹配的 seller_id。"},
    "is_prod": {"type":"boolean","title":"生产环境","default":false,"description":"关闭时使用支付宝沙箱。正式收款前请切换密钥并开启。"},
    "default_notify_url": {"type":"string","title":"备用异步通知地址","description":"通常留空。订单与钱包充值的通知地址由宿主分别生成。"},
    "default_return_url": {"type":"string","title":"备用支付返回地址","description":"通常留空。仅在宿主未提供浏览器返回地址时使用。"},
    "timeout_sec": {"type":"integer","title":"网关请求超时（秒）","default":10,"minimum":1,"maximum":60}
  },
  "required": ["app_id","app_private_key","alipay_public_key"]
}`,
		UiSchema: `{
  "app_private_key": { "ui:widget": "password", "ui:help": "填写应用私钥。留空表示不修改（由宿主处理）。" },
  "alipay_public_key": { "ui:widget": "password", "ui:help": "请使用支付宝公钥验签。留空表示不修改（由宿主处理）。" }
}`,
	}, nil
}

// GoPay adds PEM headers itself, including for PKCS#8 inputs.
func keyBody(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "-----BEGIN") {
		block, rest := pem.Decode([]byte(raw))
		if block == nil || len(strings.TrimSpace(string(rest))) != 0 {
			return ""
		}
		return base64.StdEncoding.EncodeToString(block.Bytes)
	}
	return strings.Join(strings.Fields(raw), "")
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

func configure(raw string) (config, *alipay.Client, string) {
	var cfg config
	if json.Unmarshal([]byte(raw), &cfg) != nil {
		return cfg, nil, "invalid config json"
	}
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	cfg.SellerID = strings.TrimSpace(cfg.SellerID)
	cfg.DefaultNotify = strings.TrimSpace(cfg.DefaultNotify)
	cfg.DefaultReturn = strings.TrimSpace(cfg.DefaultReturn)
	cfg.AliPublicKey = keyBody(cfg.AliPublicKey)
	cfg.PrivateKey = keyBody(cfg.PrivateKey)
	if cfg.AppID == "" || cfg.PrivateKey == "" || cfg.AliPublicKey == "" {
		return cfg, nil, "app_id/app_private_key/alipay_public_key required"
	}
	if cfg.TimeoutSec == 0 {
		cfg.TimeoutSec = 10
	}
	if cfg.TimeoutSec < 1 || cfg.TimeoutSec > 60 {
		return cfg, nil, "timeout_sec must be 1-60 seconds"
	}
	if cfg.DefaultNotify != "" && !validURL(cfg.DefaultNotify) || cfg.DefaultReturn != "" && !validURL(cfg.DefaultReturn) {
		return cfg, nil, "invalid default callback URL"
	}
	der, err := base64.StdEncoding.DecodeString(cfg.AliPublicKey)
	if err != nil {
		return cfg, nil, "invalid alipay_public_key"
	}
	pub, err := x509.ParsePKIXPublicKey(der)
	if _, ok := pub.(*rsa.PublicKey); err != nil || !ok {
		return cfg, nil, "invalid alipay_public_key"
	}
	c, err := alipay.NewClient(cfg.AppID, cfg.PrivateKey, cfg.IsProd)
	// The SDK error may contain the actual private key.
	if err != nil {
		return cfg, nil, "invalid app_private_key"
	}
	cfg.PrivateKey = ""
	c.SetCharset(alipay.UTF8).SetSignType(alipay.RSA2).SetLocation(alipay.LocationShanghai)
	// xhttp v1.5.115 disables certificate verification by default.
	c.GetHttpClient().SetHttpTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12}).SetTimeout(time.Duration(cfg.TimeoutSec) * time.Second)
	return cfg, c, ""
}

func (s *coreServer) ValidateConfig(_ context.Context, req *pluginv1.ValidateConfigRequest) (*pluginv1.ValidateConfigResponse, error) {
	_, _, msg := configure(req.GetConfigJson())
	return &pluginv1.ValidateConfigResponse{Ok: msg == "", Error: msg}, nil
}

func (s *coreServer) Init(_ context.Context, req *pluginv1.InitRequest) (*pluginv1.InitResponse, error) {
	cfg, c, msg := configure(req.GetConfigJson())
	if msg != "" {
		return &pluginv1.InitResponse{Error: msg}, nil
	}
	s.mu.Lock()
	s.cfg, s.client = cfg, c
	s.mu.Unlock()
	return &pluginv1.InitResponse{Ok: true}, nil
}

func (s *coreServer) ReloadConfig(ctx context.Context, req *pluginv1.ReloadConfigRequest) (*pluginv1.ReloadConfigResponse, error) {
	r, err := s.Init(ctx, &pluginv1.InitRequest{ConfigJson: req.GetConfigJson()})
	return &pluginv1.ReloadConfigResponse{Ok: r.GetOk(), Error: r.GetError()}, err
}

func (s *coreServer) Health(context.Context, *pluginv1.HealthCheckRequest) (*pluginv1.HealthCheckResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r := &pluginv1.HealthCheckResponse{Status: pluginv1.HealthStatus_HEALTH_STATUS_OK, Message: "ok", UnixMillis: time.Now().UnixMilli()}
	if s.client == nil {
		r.Status = pluginv1.HealthStatus_HEALTH_STATUS_DEGRADED
		r.Message = "client not initialized"
	}
	return r, nil
}

type payServer struct {
	pluginv1.UnimplementedPaymentServiceServer
	core *coreServer
}

func (p *payServer) ListMethods(context.Context, *pluginv1.Empty) (*pluginv1.ListMethodsResponse, error) {
	return &pluginv1.ListMethodsResponse{Ok: true, Methods: slices.Clone(methods)}, nil
}

// Keep the verification key and client from the same configuration during reloads.
func (p *payServer) snapshot(method string) (config, *alipay.Client, error) {
	if !slices.Contains(methods, method) {
		return config{}, nil, status.Error(codes.InvalidArgument, "unknown method")
	}
	if p.core == nil {
		return config{}, nil, status.Error(codes.FailedPrecondition, "plugin not initialized")
	}
	p.core.mu.RLock()
	defer p.core.mu.RUnlock()
	if p.core.client == nil || p.core.cfg.AliPublicKey == "" {
		return config{}, nil, status.Error(codes.FailedPrecondition, "plugin not initialized")
	}
	return p.core.cfg, p.core.client, nil
}

func main() {
	core := &coreServer{}
	pay := &payServer{core: core}
	pluginsdk.Serve(map[string]pluginsdk.Plugin{
		pluginsdk.PluginKeyCore:    &pluginsdk.CoreGRPCPlugin{Impl: core},
		pluginsdk.PluginKeyPayment: &pluginsdk.PaymentGRPCPlugin{Impl: pay},
	})
}
