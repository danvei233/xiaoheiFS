package main

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"xiaoheiplay/pkg/pluginsdk"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type config struct {
	GatewayBaseURL string `json:"gateway_base_url"`
	SubmitURL      string `json:"submit_url"`
	SubmitPath     string `json:"submit_path"`
	QueryAPIURL    string `json:"query_api_url"`
	RefundEnabled  bool   `json:"refund_enabled"`

	PID         string `json:"pid"`
	MerchantKey string `json:"merchant_key"`
	SiteName    string `json:"site_name"`

	SignType    string `json:"sign_type"`
	SignKeyMode string `json:"sign_key_mode"`
	TimeoutSec  int    `json:"timeout_sec"`
	// Same order+method will reuse pay link within this window.
	OrderExpireMinutes int `json:"order_expire_minutes"`

	// Backward-compatible legacy keys (old demo config).
	BaseURL   string `json:"base_url"`
	Key       string `json:"key"`
	QueryURL  string `json:"query_url"`
	NotifyURL string `json:"notify_url"`
	ReturnURL string `json:"return_url"`
}

type coreServer struct {
	pluginv1.UnimplementedCoreServiceServer

	mu        sync.RWMutex
	cfg       config
	instance  string
	updatedAt time.Time
}

func (s *coreServer) config() config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *coreServer) GetManifest(ctx context.Context, _ *pluginv1.Empty) (*pluginv1.Manifest, error) {
	_ = ctx
	return &pluginv1.Manifest{
		PluginId:    "ezpay",
		Name:        "EZPay",
		Version:     "1.1.1",
		Description: "易支付聚合网关，支持支付、查单和可选原路退款，不支持关单。",
		Payment:     &pluginv1.PaymentCapability{Query: true, Refund: true, Methods: []string{"alipay", "wxpay", "qqpay"}},
	}, nil
}

func (s *coreServer) GetConfigSchema(ctx context.Context, _ *pluginv1.Empty) (*pluginv1.ConfigSchema, error) {
	_ = ctx
	return &pluginv1.ConfigSchema{
		JsonSchema: `{
  "title": "EZPay",
  "type": "object",
  "properties": {
    "gateway_base_url": {"type": "string", "title": "网关地址", "description": "商户确认的 HTTPS 网关，例如 https://pay.example.com。配置完整提交地址后可留空。"},
    "submit_path": {"type": "string", "title": "提交路径", "default": "mapi.php", "description": "mapi.php 使用接口下单，submit.php 通过表单跳转。"},
    "submit_url": {"type": "string", "title": "完整提交地址（可选）", "description": "覆盖网关地址与提交路径。"},
    "query_api_url": {"type": "string", "title": "查单接口（可选）", "description": "默认使用提交地址同目录下的 api.php?act=order。兼容 /api/findorder。"},
    "pid": {"type": "string", "title": "Merchant PID"},
    "merchant_key": {"type": "string", "title": "Merchant Key", "format": "password", "x-secret": true},
    "site_name": {"type": "string", "title": "Site Name (optional)", "default": ""},
    "sign_type": {"type": "string", "title": "Sign Type", "default": "MD5"},
    "sign_key_mode": {"type": "string", "title": "Sign Key Mode", "default": "plain", "enum": ["plain", "amp_key"], "description": "plain => md5(query + key); amp_key => md5(query + '&key=' + key)"},
    "timeout_sec": {"type": "integer", "title": "HTTP Timeout (sec)", "default": 10, "minimum": 1, "maximum": 60},
    "order_expire_minutes": {"type": "integer", "title": "插件缓存分钟数", "minimum": 1, "maximum": 120, "default": 5, "description": "仅控制相同支付请求的本地缓存，不代表渠道订单失效。"},
    "refund_enabled": {"type": "boolean", "title": "允许原路退款", "default": false, "description": "仅在商户后台已开启订单退款 API 且确认支持 api.php?act=refund 后启用。"},
    "key": {"type": "string", "format": "password", "x-secret": true, "title": "旧版商户密钥"}
  },
  "required": ["pid", "merchant_key"]
}`,
		UiSchema: `{
  "merchant_key": {"ui:widget": "password", "ui:help": "留空表示保留已有值"},
  "key": {"ui:widget": "hidden"},
  "sign_type": {"ui:widget": "hidden"}
}`,
	}, nil
}

func (s *coreServer) ValidateConfig(ctx context.Context, req *pluginv1.ValidateConfigRequest) (*pluginv1.ValidateConfigResponse, error) {
	_ = ctx
	var cfg config
	if err := json.Unmarshal([]byte(req.GetConfigJson()), &cfg); err != nil {
		return &pluginv1.ValidateConfigResponse{Ok: false, Error: "invalid json"}, nil
	}
	normalizeConfig(&cfg)
	if err := validateConfig(cfg); err != nil {
		return &pluginv1.ValidateConfigResponse{Error: err.Error()}, nil
	}
	return &pluginv1.ValidateConfigResponse{Ok: true}, nil
}

func (s *coreServer) Init(ctx context.Context, req *pluginv1.InitRequest) (*pluginv1.InitResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if req.GetConfigJson() != "" {
		var cfg config
		if err := json.Unmarshal([]byte(req.GetConfigJson()), &cfg); err != nil {
			return &pluginv1.InitResponse{Ok: false, Error: "invalid config"}, nil
		}
		normalizeConfig(&cfg)
		s.cfg = cfg
	}
	s.instance = req.GetInstanceId()
	s.updatedAt = time.Now()
	return &pluginv1.InitResponse{Ok: true}, nil
}

func (s *coreServer) ReloadConfig(ctx context.Context, req *pluginv1.ReloadConfigRequest) (*pluginv1.ReloadConfigResponse, error) {
	_ = ctx
	var cfg config
	if err := json.Unmarshal([]byte(req.GetConfigJson()), &cfg); err != nil {
		return &pluginv1.ReloadConfigResponse{Ok: false, Error: "invalid config"}, nil
	}
	normalizeConfig(&cfg)
	if err := validateConfig(cfg); err != nil {
		return &pluginv1.ReloadConfigResponse{Error: err.Error()}, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = cfg
	s.updatedAt = time.Now()
	return &pluginv1.ReloadConfigResponse{Ok: true}, nil
}

func (s *coreServer) Health(ctx context.Context, req *pluginv1.HealthCheckRequest) (*pluginv1.HealthCheckResponse, error) {
	_ = ctx
	s.mu.RLock()
	defer s.mu.RUnlock()
	msg := "ok"
	if req.GetInstanceId() == "" || s.instance == "" {
		msg = "not initialized"
	}
	return &pluginv1.HealthCheckResponse{
		Status:     pluginv1.HealthStatus_HEALTH_STATUS_OK,
		Message:    msg,
		UnixMillis: time.Now().UnixMilli(),
	}, nil
}

type payServer struct {
	pluginv1.UnimplementedPaymentServiceServer
	core      *coreServer
	mu        sync.RWMutex
	linkCache map[string]cachedPayment
}

type cachedPayment struct {
	resp      *pluginv1.PaymentCreateResponse
	createdAt time.Time
}

func (p *payServer) ListMethods(ctx context.Context, _ *pluginv1.Empty) (*pluginv1.ListMethodsResponse, error) {
	_ = ctx
	return &pluginv1.ListMethodsResponse{Ok: true, Methods: []string{"alipay", "wxpay", "qqpay"}}, nil
}

func (p *payServer) CreatePayment(ctx context.Context, req *pluginv1.CreatePaymentRpcRequest) (*pluginv1.PaymentCreateResponse, error) {
	if !validMethod(req.GetMethod()) {
		return nil, status.Error(codes.InvalidArgument, "unknown method")
	}
	return p.createEZPay(ctx, req.GetMethod(), req.GetRequest())
}

func (p *payServer) VerifyNotify(ctx context.Context, req *pluginv1.VerifyNotifyRequest) (*pluginv1.NotifyVerifyResult, error) {
	method := strings.TrimSpace(req.GetMethod())
	if !validMethod(method) {
		return nil, status.Error(codes.InvalidArgument, "unknown method")
	}
	return p.verifyEZPay(req.GetRaw(), method)
}

func (p *payServer) createEZPay(ctx context.Context, method string, in *pluginv1.PaymentCreateRequest) (*pluginv1.PaymentCreateResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "missing request")
	}
	cfg := p.core.config()
	if err := validateConfig(cfg); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	if in.Currency != "" && !strings.EqualFold(in.Currency, "CNY") {
		return nil, status.Error(codes.InvalidArgument, "only CNY supported")
	}
	if strings.TrimSpace(in.GetOrderNo()) == "" {
		return nil, status.Error(codes.InvalidArgument, "order_no required")
	}
	moneyStr, err := centsToYuanString(in.GetAmount())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	submitURL, err := resolveSubmitURL(cfg)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	if strings.TrimSpace(in.GetNotifyUrl()) == "" || (!isMAPIEndpoint(submitURL) && strings.TrimSpace(in.GetReturnUrl()) == "") {
		return nil, status.Error(codes.InvalidArgument, "notify_url and form return_url required")
	}
	outTradeNo := strings.TrimSpace(in.GetOrderNo())
	if outTradeNo != in.OrderNo || strings.ContainsAny(outTradeNo, "&=") {
		return nil, status.Error(codes.InvalidArgument, "invalid order number")
	}
	if raw := in.Extra["expires_at"]; raw != "" {
		expires, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || expires <= time.Now().Unix() {
			return nil, status.Error(codes.InvalidArgument, "invalid payment expiry")
		}
	}

	params := map[string]string{
		"pid":          strings.TrimSpace(cfg.PID),
		"type":         method,
		"out_trade_no": outTradeNo,
		"notify_url":   strings.TrimSpace(in.GetNotifyUrl()),
		"return_url":   strings.TrimSpace(in.GetReturnUrl()),
		"name":         simplifyGoodsName(strings.TrimSpace(in.GetSubject())),
		"money":        moneyStr,
		"sign_type":    firstNonEmpty(cfg.SignType, "MD5"),
	}
	if strings.TrimSpace(cfg.SiteName) != "" {
		params["sitename"] = strings.TrimSpace(cfg.SiteName)
	}
	if v := strings.TrimSpace(in.GetExtra()["param"]); v != "" {
		params["param"] = v
	}
	if params["name"] == "" {
		params["name"] = "Order " + outTradeNo
	}
	clientIP := strings.TrimSpace(in.GetExtra()["client_ip"])
	if clientIP == "" {
		clientIP = strings.TrimSpace(in.GetExtra()["clientip"])
	}
	if clientIP == "" {
		clientIP = strings.TrimSpace(in.GetExtra()["ip"])
	}
	if clientIP == "" {
		clientIP = strings.TrimSpace(in.GetExtra()["user_ip"])
	}
	if clientIP == "" && isMAPIEndpoint(submitURL) {
		return nil, status.Error(codes.InvalidArgument, "client_ip required")
	}
	if clientIP != "" {
		if net.ParseIP(clientIP) == nil {
			return nil, status.Error(codes.InvalidArgument, "invalid client_ip")
		}
		params["clientip"] = clientIP
	}
	device := firstNonEmpty(in.GetExtra()["device"], "pc")
	normalizedDevice, ok := normalizeEZPayDevice(device)
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "invalid device")
	}
	params["device"] = normalizedDevice
	signMode := strings.ToLower(strings.TrimSpace(cfg.SignKeyMode))
	if signMode == "" {
		signMode = "plain"
	}
	params["sign"] = signEZPay(params, cfg.MerchantKey, signMode)
	// The signature binds amount, method, order, return URL and merchant.
	cacheKey := submitURL + "|" + params["sign"] + "|" + in.Extra["expires_at"]
	if cached := p.getCachedPayment(cacheKey, cfg); cached != nil {
		return cached, nil
	}
	// mapi.php returns JSON payload (payurl/qrcode/urlscheme) and must be parsed server-side.
	if isMAPIEndpoint(submitURL) {
		resp, err := p.createEZPayByAPI(ctx, cfg, submitURL, params)
		if err != nil {
			return nil, err
		}
		if expires := in.Extra["expires_at"]; expires != "" {
			resp.Extra["expires_at"] = expires
		}
		p.setCachedPayment(cacheKey, resp, cfg)
		return resp, nil
	}
	formHTML := buildAutoSubmitFormHTML(submitURL, params)

	resp := &pluginv1.PaymentCreateResponse{
		Ok:     true,
		PayUrl: "",
		Extra: map[string]string{
			"pay_kind":     "form",
			"pay_type":     "form",
			"expires_at":   in.Extra["expires_at"],
			"form_html":    formHTML,
			"out_trade_no": outTradeNo,
		},
	}
	p.setCachedPayment(cacheKey, resp, cfg)
	return resp, nil
}

func (p *payServer) createEZPayByAPI(ctx context.Context, cfg config, endpoint string, params map[string]string) (*pluginv1.PaymentCreateResponse, error) {
	form := url.Values{}
	for k, v := range params {
		if strings.TrimSpace(v) == "" {
			continue
		}
		form.Set(k, v)
	}
	var out struct {
		Code      json.Number `json:"code"`
		TradeNo   string      `json:"trade_no"`
		PayURL    string      `json:"payurl"`
		QRCode    string      `json:"qrcode"`
		URLScheme string      `json:"urlscheme"`
	}
	if err := callGateway(ctx, cfg, endpoint, form, &out); err != nil {
		return nil, err
	}
	if out.Code != "1" || strings.TrimSpace(out.TradeNo) == "" {
		return nil, status.Error(codes.FailedPrecondition, "EZPay creation failed")
	}

	extra := map[string]string{}
	switch {
	case strings.TrimSpace(out.PayURL) != "":
		u, err := url.Parse(strings.TrimSpace(out.PayURL))
		if err != nil || u.Hostname() == "" || u.Scheme != "https" || u.User != nil {
			return nil, status.Error(codes.FailedPrecondition, "invalid EZPay redirect")
		}
		extra["pay_kind"] = "redirect"
		extra["pay_url"] = strings.TrimSpace(out.PayURL)
	case strings.TrimSpace(out.QRCode) != "":
		extra["pay_kind"] = "qr"
		extra["code_url"] = strings.TrimSpace(out.QRCode)
		extra["qr_code"] = extra["code_url"]
	case strings.TrimSpace(out.URLScheme) != "":
		u, err := url.Parse(strings.TrimSpace(out.URLScheme))
		if err != nil || u.Scheme != "weixin" || u.User != nil || u.Host != "dl" ||
			(u.EscapedPath() != "/business" && u.EscapedPath() != "/business/") ||
			u.RawQuery == "" || u.Fragment != "" {
			return nil, status.Error(codes.FailedPrecondition, "invalid EZPay scheme")
		}
		extra["pay_kind"] = "urlscheme"
		extra["urlscheme"] = strings.TrimSpace(out.URLScheme)
	default:
		return nil, status.Error(codes.FailedPrecondition, "ezpay create response missing pay target")
	}
	extra["pay_type"] = extra["pay_kind"]
	extra["out_trade_no"] = strings.TrimSpace(params["out_trade_no"])
	return &pluginv1.PaymentCreateResponse{
		Ok:      true,
		TradeNo: strings.TrimSpace(out.TradeNo),
		PayUrl:  strings.TrimSpace(out.PayURL),
		Extra:   extra,
	}, nil
}

func (p *payServer) verifyEZPay(raw *pluginv1.RawHttpRequest, method string) (*pluginv1.NotifyVerifyResult, error) {
	if raw == nil {
		return nil, status.Error(codes.InvalidArgument, "missing raw request")
	}
	cfg := p.core.config()
	if cfg.PID == "" || cfg.MerchantKey == "" {
		return nil, status.Error(codes.FailedPrecondition, "missing credentials")
	}
	if raw.Method != "GET" && raw.Method != "POST" {
		return nil, status.Error(codes.InvalidArgument, "unsupported callback method")
	}
	params := map[string]string{}
	for _, data := range []string{raw.RawQuery, string(raw.Body)} {
		values, err := url.ParseQuery(data)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "malformed callback")
		}
		for key, v := range values {
			if _, exists := params[key]; exists || key == "" || len(v) != 1 || strings.ContainsAny(key, "&=") {
				return nil, status.Error(codes.InvalidArgument, "ambiguous callback")
			}
			params[key] = v[0]
		}
	}
	if params["pid"] != cfg.PID || params["type"] != method || !strings.EqualFold(params["sign_type"], "MD5") {
		return nil, status.Error(codes.InvalidArgument, "invalid merchant, method or signature type")
	}
	expected := signEZPay(params, cfg.MerchantKey, cfg.SignKeyMode)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(strings.ToLower(params["sign"]))) != 1 {
		return nil, status.Error(codes.InvalidArgument, "invalid signature")
	}
	orderNo, tradeNo := params["out_trade_no"], params["trade_no"]
	for _, ref := range []string{orderNo, tradeNo} {
		if ref == "" || strings.TrimSpace(ref) != ref || strings.ContainsAny(ref, "&=") {
			return nil, status.Error(codes.InvalidArgument, "invalid transaction reference")
		}
	}
	amount, err := parseMoneyToCentsStrict(params["money"])
	if err != nil || params["trade_status"] != "TRADE_SUCCESS" {
		return nil, status.Error(codes.InvalidArgument, "invalid payment amount or status")
	}
	return &pluginv1.NotifyVerifyResult{Ok: true, OrderNo: orderNo, TradeNo: tradeNo, Amount: amount, Status: pluginv1.PaymentStatus_PAYMENT_STATUS_PAID, AckBody: "success"}, nil
}

func cloneCreateResponse(in *pluginv1.PaymentCreateResponse) *pluginv1.PaymentCreateResponse {
	if in == nil {
		return nil
	}
	out := &pluginv1.PaymentCreateResponse{
		Ok:      in.GetOk(),
		Error:   in.GetError(),
		TradeNo: in.GetTradeNo(),
		PayUrl:  in.GetPayUrl(),
		Extra:   map[string]string{},
	}
	for k, v := range in.GetExtra() {
		out.Extra[k] = v
	}
	return out
}

func (p *payServer) getCachedPayment(cacheKey string, cfg config) *pluginv1.PaymentCreateResponse {
	cacheKey = strings.TrimSpace(cacheKey)
	if cacheKey == "" {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.linkCache == nil {
		return nil
	}
	item, ok := p.linkCache[cacheKey]
	if !ok || item.resp == nil {
		return nil
	}
	expire := time.Duration(cfg.OrderExpireMinutes) * time.Minute
	if expire <= 0 {
		expire = 5 * time.Minute
	}
	if time.Since(item.createdAt) > expire {
		return nil
	}
	return cloneCreateResponse(item.resp)
}

func (p *payServer) setCachedPayment(cacheKey string, resp *pluginv1.PaymentCreateResponse, cfg config) {
	cacheKey = strings.TrimSpace(cacheKey)
	if cacheKey == "" || resp == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.linkCache == nil {
		p.linkCache = map[string]cachedPayment{}
	}
	if len(p.linkCache) >= 1024 {
		for k, v := range p.linkCache {
			if time.Since(v.createdAt) >= time.Duration(cfg.OrderExpireMinutes)*time.Minute {
				delete(p.linkCache, k)
			}
		}
		if len(p.linkCache) >= 1024 {
			return
		}
	}
	p.linkCache[cacheKey] = cachedPayment{
		resp:      cloneCreateResponse(resp),
		createdAt: time.Now(),
	}
}

func phpStripslashes(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch != '\\' || i+1 >= len(s) {
			b.WriteByte(ch)
			continue
		}
		next := s[i+1]
		switch next {
		case '\\', '\'', '"':
			b.WriteByte(next)
			i++
			continue
		case '0':
			b.WriteByte(0)
			i++
			continue
		default:
			b.WriteByte(ch)
		}
	}
	return b.String()
}

func signEZPay(params map[string]string, key string, mode string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sign" || k == "sign_type" {
			continue
		}
		if strings.TrimSpace(params[k]) == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var buf strings.Builder
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte('&')
		}
		buf.WriteString(k)
		buf.WriteByte('=')
		buf.WriteString(phpStripslashes(params[k]))
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "amp_key":
		buf.WriteString("&key=")
		buf.WriteString(key)
	case "plain", "":
		buf.WriteString(key)
	default:
		buf.WriteString(key)
	}
	sum := md5.Sum([]byte(buf.String()))
	return hex.EncodeToString(sum[:])
}

func parseMoneyToCentsStrict(v string) (int64, error) {
	whole, frac, dot := strings.Cut(v, ".")
	if whole == "" || (dot && frac == "") || len(frac) > 2 {
		return 0, fmt.Errorf("invalid amount")
	}
	digits := whole + frac + strings.Repeat("0", 2-len(frac))
	for _, d := range digits {
		if d < '0' || d > '9' {
			return 0, fmt.Errorf("invalid amount")
		}
	}
	cents, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || cents <= 0 {
		return 0, fmt.Errorf("invalid amount")
	}
	return cents, nil
}

func centsToYuanString(cents int64) (string, error) {
	if cents <= 0 {
		return "", fmt.Errorf("amount must be > 0")
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100), nil
}

func validateConfig(cfg config) error {
	if strings.TrimSpace(cfg.PID) == "" || strings.TrimSpace(cfg.MerchantKey) == "" {
		return fmt.Errorf("pid/merchant_key required")
	}
	if (cfg.SignType != "" && !strings.EqualFold(cfg.SignType, "MD5")) || (cfg.SignKeyMode != "" && cfg.SignKeyMode != "amp_key" && cfg.SignKeyMode != "plain") {
		return fmt.Errorf("unsupported signing mode")
	}
	if cfg.TimeoutSec < 0 || cfg.TimeoutSec > 60 || cfg.OrderExpireMinutes < 0 || cfg.OrderExpireMinutes > 120 {
		return fmt.Errorf("invalid timeout")
	}
	endpoint, err := resolveSubmitURL(cfg)
	if err != nil {
		return err
	}
	if _, err := gatewayURL(endpoint); err != nil {
		return fmt.Errorf("invalid gateway URL")
	}
	if cfg.QueryAPIURL != "" {
		u, err := gatewayURL(cfg.QueryAPIURL)
		if err != nil || !(path.Base(u.Path) == "api.php" || strings.HasSuffix(u.Path, "/api/findorder")) {
			return fmt.Errorf("invalid query API URL")
		}
	}
	return nil
}

func normalizeConfig(cfg *config) {
	if cfg == nil {
		return
	}
	if strings.TrimSpace(cfg.MerchantKey) == "" && strings.TrimSpace(cfg.Key) != "" {
		cfg.MerchantKey = cfg.Key
	}
	if strings.TrimSpace(cfg.QueryAPIURL) == "" && strings.TrimSpace(cfg.QueryURL) != "" {
		cfg.QueryAPIURL = cfg.QueryURL
	}
	if strings.TrimSpace(cfg.BaseURL) != "" {
		base := strings.TrimSpace(cfg.BaseURL)
		if strings.TrimSpace(cfg.SubmitURL) == "" && strings.HasSuffix(strings.ToLower(base), "/submit.php") {
			cfg.SubmitURL = base
		}
		if strings.TrimSpace(cfg.GatewayBaseURL) == "" && !strings.HasSuffix(strings.ToLower(base), "/submit.php") {
			cfg.GatewayBaseURL = base
		}
	}
	cfg.PID = strings.TrimSpace(cfg.PID)
	cfg.MerchantKey = strings.TrimSpace(cfg.MerchantKey)
	if strings.TrimSpace(cfg.SignKeyMode) == "" {
		cfg.SignKeyMode = "plain"
	}
	if cfg.OrderExpireMinutes <= 0 {
		cfg.OrderExpireMinutes = 5
	}
}

func resolveSubmitURL(cfg config) (string, error) {
	if strings.TrimSpace(cfg.SubmitURL) != "" {
		return strings.TrimSpace(cfg.SubmitURL), nil
	}
	if strings.TrimSpace(cfg.GatewayBaseURL) == "" {
		return "", fmt.Errorf("gateway_base_url or submit_url required")
	}
	path := strings.TrimSpace(cfg.SubmitPath)
	if path == "" {
		path = "mapi.php"
	}
	path = strings.TrimPrefix(path, "/")
	return strings.TrimRight(strings.TrimSpace(cfg.GatewayBaseURL), "/") + "/" + path, nil
}

func isMAPIEndpoint(u string) bool {
	parsed, err := url.Parse(strings.TrimSpace(u))
	if err != nil {
		return strings.Contains(strings.ToLower(u), "mapi.php")
	}
	return strings.EqualFold(path.Base(parsed.Path), "mapi.php")
}

func normalizeEZPayDevice(v string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(v))
	switch s {
	case "pc", "mobile", "qq", "wechat", "alipay", "jump":
		return s, true
	default:
		return "", false
	}
}

func simplifyGoodsName(subject string) string {
	subject = strings.TrimSpace(subject)
	if subject == "" || strings.HasPrefix(strings.ToLower(subject), "order ") {
		return "订单支付"
	}
	return subject
}

func buildAutoSubmitFormHTML(action string, params map[string]string) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html><head><meta charset=\"utf-8\"><title>Redirecting...</title></head><body>")
	b.WriteString("<form id=\"pay\" method=\"post\" action=\"")
	b.WriteString(htmlEscape(action))
	b.WriteString("\">")
	keys := make([]string, 0, len(params))
	for k := range params {
		if strings.TrimSpace(params[k]) == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString("<input type=\"hidden\" name=\"")
		b.WriteString(htmlEscape(k))
		b.WriteString("\" value=\"")
		b.WriteString(htmlEscape(params[k]))
		b.WriteString("\"/>")
	}
	b.WriteString("</form><script>document.getElementById('pay').submit();</script></body></html>")
	return b.String()
}

func htmlEscape(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&#39;",
	)
	return replacer.Replace(s)
}

func firstNonEmpty(v string, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return strings.TrimSpace(fallback)
}

func main() {
	core := &coreServer{}
	pay := &payServer{core: core}

	pluginsdk.Serve(map[string]pluginsdk.Plugin{
		pluginsdk.PluginKeyCore:    &pluginsdk.CoreGRPCPlugin{Impl: core},
		pluginsdk.PluginKeyPayment: &pluginsdk.PaymentGRPCPlugin{Impl: pay},
	})
}
