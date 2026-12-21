package main

import (
	"cmp"
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-pay/gopay/pkg/xhttp"
	wechat "github.com/go-pay/gopay/wechat/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"xiaoheiplay/pkg/pluginsdk"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type config struct {
	MchID              string `json:"mch_id"`
	MerchantSerialNo   string `json:"merchant_serial_no"`
	MerchantPrivateKey string `json:"merchant_private_key_pem"`
	APIv3Key           string `json:"api_v3_key"`
	AppID              string `json:"app_id"`
	PublicKeyID        string `json:"wechat_public_key_id"`
	PublicKey          string `json:"wechat_public_key_pem"`
	DefaultNotifyURL   string `json:"default_notify_url"`
	DefaultReturnURL   string `json:"default_return_url"`
	TimeoutSec         int    `json:"timeout_sec"`
}

// An RPC uses one immutable merchant configuration, even across a reload.
type gateway struct {
	cfg       config
	client    *wechat.ClientV3
	keys      map[string]*rsa.PublicKey
	refreshAt time.Time
}

type coreServer struct {
	pluginv1.UnimplementedCoreServiceServer
	mu      sync.Mutex
	current *gateway
}

type payServer struct {
	pluginv1.UnimplementedPaymentServiceServer
	core *coreServer
}

var methods = []string{"wechat_native", "wechat_jsapi", "wechat_h5"}

func (*coreServer) GetManifest(context.Context, *pluginv1.Empty) (*pluginv1.Manifest, error) {
	return &pluginv1.Manifest{
		PluginId: "wechatpay_v3", Name: "WeChat Pay v3", Version: "1.1.0",
		Description: "微信支付 API v3（GoPay），支持 Native、JSAPI、H5、查单、关单和原路退款。",
		Payment:     &pluginv1.PaymentCapability{Methods: methods, Query: true, Close: true, Refund: true},
	}, nil
}

func (*payServer) ListMethods(context.Context, *pluginv1.Empty) (*pluginv1.ListMethodsResponse, error) {
	return &pluginv1.ListMethodsResponse{Ok: true, Methods: methods}, nil
}

func (*coreServer) GetConfigSchema(context.Context, *pluginv1.Empty) (*pluginv1.ConfigSchema, error) {
	return &pluginv1.ConfigSchema{
		JsonSchema: `{
  "title": "微信支付 API v3（直连商户）",
  "type": "object",
  "properties": {
    "mch_id": { "type": "string", "title": "商户号 mchid" },
    "app_id": { "type": "string", "title": "已绑定商户号的 AppID" },
    "merchant_serial_no": { "type": "string", "title": "商户 API 证书序列号" },
    "merchant_private_key_pem": { "type": "string", "title": "商户私钥 apiclient_key.pem", "format": "password", "description": "支持完整 PEM 或 Base64 内容，不要上传证书或公钥。" },
    "api_v3_key": { "type": "string", "title": "API v3 密钥", "format": "password", "description": "在微信支付商户平台设置的 32 字节密钥，用于解密回调。" },
    "wechat_public_key_id": { "type": "string", "title": "微信支付公钥 ID", "description": "保留 PUB_KEY_ID_ 前缀。使用平台证书的存量商户可将两项公钥配置一并留空。" },
    "wechat_public_key_pem": { "type": "string", "title": "微信支付公钥 PEM", "description": "与公钥 ID 配套，填写商户平台下载的微信支付公钥。" },
    "default_notify_url": { "type": "string", "title": "备用支付通知地址", "description": "通常留空，宿主会分别生成订单和充值回调地址。" },
    "default_return_url": { "type": "string", "title": "备用支付返回地址", "description": "通常留空，优先使用宿主传入的地址。" },
    "timeout_sec": { "type": "integer", "title": "请求超时（秒）", "default": 10, "minimum": 1, "maximum": 60 }
  },
  "required": ["mch_id", "merchant_serial_no", "merchant_private_key_pem", "api_v3_key", "app_id"]
}`,
		UiSchema: `{
  "merchant_private_key_pem": { "ui:widget": "password", "ui:help": "留空表示不修改（由宿主处理）" },
  "api_v3_key": { "ui:widget": "password", "ui:help": "留空表示不修改（由宿主处理）" },
  "wechat_public_key_pem": { "ui:widget": "textarea" }
}`,
	}, nil
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

func keyPEM(key string, kind string) string {
	key = strings.TrimSpace(strings.ReplaceAll(key, `\n`, "\n"))
	if key == "" {
		return ""
	}
	// A password field may flatten PEM lines into a single string.
	if rest, ok := strings.CutPrefix(key, "-----BEGIN "); ok {
		label, body, found := strings.Cut(rest, "-----")
		body, closed := strings.CutSuffix(body, "-----END "+label+"-----")
		if !found || !closed {
			return key
		}
		key, kind = body, label
	}
	return "-----BEGIN " + kind + "-----\n" + strings.Join(strings.Fields(key), "") + "\n-----END " + kind + "-----\n"
}

// Never return raw GoPay errors. Its key parsing errors can contain the entire PEM.
func parseGateway(raw string) (*gateway, error) {
	var cfg config
	if json.Unmarshal([]byte(raw), &cfg) != nil {
		return nil, fmt.Errorf("invalid config JSON")
	}
	cfg.MchID = strings.TrimSpace(cfg.MchID)
	cfg.MerchantSerialNo = strings.TrimSpace(cfg.MerchantSerialNo)
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	cfg.APIv3Key = strings.TrimSpace(cfg.APIv3Key)
	cfg.PublicKeyID = strings.TrimSpace(cfg.PublicKeyID)
	cfg.PublicKey = keyPEM(cfg.PublicKey, "PUBLIC KEY")
	cfg.MerchantPrivateKey = keyPEM(cfg.MerchantPrivateKey, "PRIVATE KEY")
	cfg.DefaultNotifyURL = strings.TrimSpace(cfg.DefaultNotifyURL)
	cfg.DefaultReturnURL = strings.TrimSpace(cfg.DefaultReturnURL)
	if cfg.MchID == "" || cfg.MerchantSerialNo == "" || cfg.AppID == "" || cfg.MerchantPrivateKey == "" {
		return nil, fmt.Errorf("mch_id, merchant_serial_no, merchant_private_key_pem and app_id required")
	}
	if len(cfg.APIv3Key) != 32 {
		return nil, fmt.Errorf("api_v3_key must be 32 bytes")
	}
	if (cfg.PublicKeyID == "") != (cfg.PublicKey == "") {
		return nil, fmt.Errorf("wechat_public_key_id and wechat_public_key_pem must be configured together")
	}
	if cfg.DefaultNotifyURL != "" && !validURL(cfg.DefaultNotifyURL) || cfg.DefaultReturnURL != "" && !validURL(cfg.DefaultReturnURL) {
		return nil, fmt.Errorf("invalid default_notify_url or default_return_url")
	}
	cfg.TimeoutSec = cmp.Or(cfg.TimeoutSec, 10)
	if cfg.TimeoutSec < 1 || cfg.TimeoutSec > 60 {
		return nil, fmt.Errorf("timeout_sec must be 1 to 60")
	}
	return newGateway(cfg)
}

func newGateway(cfg config) (*gateway, error) {
	client, err := wechat.NewClientV3(cfg.MchID, cfg.MerchantSerialNo, cfg.APIv3Key, cfg.MerchantPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid merchant_private_key_pem")
	}
	// GoPay 1.5.115's default transport skips TLS certificate verification.
	hc := xhttp.NewClient().SetTransport(http.DefaultTransport).SetTimeout(time.Duration(cfg.TimeoutSec) * time.Second)
	hc.HttpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client.SetHttpClient(hc)
	g := &gateway{cfg: cfg, client: client, keys: make(map[string]*rsa.PublicKey)}
	if cfg.PublicKeyID != "" {
		if client.SetPlatformCert([]byte(cfg.PublicKey), cfg.PublicKeyID) != nil {
			return nil, fmt.Errorf("invalid wechat_public_key_pem")
		}
		g.keys[cfg.PublicKeyID] = client.WxPublicKey()
	}
	return g, nil
}

// Refresh on first use after 10 hours. Avoid GoPay's perpetual refresh goroutine
// for each configuration reload, and keep all active serials during rotation.
func (g *gateway) loadCertificates() error {
	if g.cfg.PublicKeyID != "" {
		return nil
	}
	newest, certs, err := g.client.GetAndSelectNewestCert()
	if err != nil || newest == "" {
		return fmt.Errorf("cannot load WeChat platform certificates, check merchant credentials or configure a WeChat public key")
	}
	keys := make(map[string]*rsa.PublicKey, len(certs))
	for id, cert := range certs {
		if g.client.SetPlatformCert([]byte(cert), id) != nil {
			return fmt.Errorf("invalid WeChat platform certificate")
		}
		keys[id] = g.client.WxPublicKey()
	}
	g.client.WxSerialNo = newest
	g.keys = keys
	g.refreshAt = time.Now().Add(10 * time.Hour)
	return nil
}

func (*coreServer) ValidateConfig(_ context.Context, req *pluginv1.ValidateConfigRequest) (*pluginv1.ValidateConfigResponse, error) {
	if _, err := parseGateway(req.GetConfigJson()); err != nil {
		return &pluginv1.ValidateConfigResponse{Error: err.Error()}, nil
	}
	return &pluginv1.ValidateConfigResponse{Ok: true}, nil
}

func (s *coreServer) Init(_ context.Context, req *pluginv1.InitRequest) (*pluginv1.InitResponse, error) {
	g, err := parseGateway(req.GetConfigJson())
	if err == nil {
		err = g.loadCertificates()
	}
	if err != nil {
		return &pluginv1.InitResponse{Error: err.Error()}, nil
	}
	s.mu.Lock()
	s.current = g
	s.mu.Unlock()
	return &pluginv1.InitResponse{Ok: true}, nil
}

func (s *coreServer) ReloadConfig(ctx context.Context, req *pluginv1.ReloadConfigRequest) (*pluginv1.ReloadConfigResponse, error) {
	res, err := s.Init(ctx, &pluginv1.InitRequest{ConfigJson: req.GetConfigJson()})
	return &pluginv1.ReloadConfigResponse{Ok: res.GetOk(), Error: res.GetError()}, err
}

func (s *coreServer) Health(context.Context, *pluginv1.HealthCheckRequest) (*pluginv1.HealthCheckResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := &pluginv1.HealthCheckResponse{Status: pluginv1.HealthStatus_HEALTH_STATUS_OK, Message: "ok", UnixMillis: time.Now().UnixMilli()}
	if s.current == nil {
		res.Status = pluginv1.HealthStatus_HEALTH_STATUS_ERROR
		res.Message = "not initialized"
	}
	return res, nil
}

func (p *payServer) gateway(method string) (*gateway, error) {
	if !slices.Contains(methods, method) {
		return nil, status.Error(codes.InvalidArgument, "unknown WeChat payment method")
	}
	if p.core == nil {
		return nil, status.Error(codes.FailedPrecondition, "plugin not initialized")
	}
	s := p.core
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.current
	if g == nil {
		return nil, status.Error(codes.FailedPrecondition, "plugin not initialized")
	}
	if !g.refreshAt.IsZero() && time.Now().After(g.refreshAt) {
		refreshed, err := newGateway(g.cfg)
		if err != nil || refreshed.loadCertificates() != nil {
			return nil, status.Error(codes.Unavailable, "WeChat platform certificate refresh failed")
		}
		s.current = refreshed
	}
	return s.current, nil
}

func main() {
	core := new(coreServer)
	pluginsdk.Serve(map[string]pluginsdk.Plugin{
		pluginsdk.PluginKeyCore:    &pluginsdk.CoreGRPCPlugin{Impl: core},
		pluginsdk.PluginKeyPayment: &pluginsdk.PaymentGRPCPlugin{Impl: &payServer{core: core}},
	})
}
