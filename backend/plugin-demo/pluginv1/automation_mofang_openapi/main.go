package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/plugin-demo/upstream"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type config struct {
	appshared.FinanceRefundConsent
	EnableDCIMNAT    bool   `json:"enable_dcimcloud_nat"`
	ExpectedClientID int64  `json:"expected_client_id"`
	MaxOrderCents    int64  `json:"max_order_cents"`
	Profile          string `json:"zjmf_profile"`
	Mode             string `json:"api_mode"`
	BaseURL          string `json:"base_url"`
	Account          string `json:"account"`
	APIPassword      string `json:"api_password"`
	ProductID        int64  `json:"product_id"`
	BillingCycle     string `json:"billing_cycle"`
	CancelType       string `json:"cancel_type"`
	CancelReason     string `json:"cancel_reason"`
	ConfigOptionTmpl any    `json:"configoption_template"`
	CustomFieldTmpl  any    `json:"customfield_template"`
	OSTmpl           any    `json:"os_template"`
	TimeoutSec       int    `json:"timeout_sec"`
	Retry            int    `json:"retry"`
	DryRun           bool   `json:"dry_run"`
	EnableCatalog    bool   `json:"enable_catalog_sync"`
	EnableCreateHost *bool  `json:"enable_create_host"`
}

type coreServer struct {
	mu      sync.Mutex
	session *session
	pluginv1.UnimplementedCoreServiceServer

	cfg       config
	instance  string
	updatedAt time.Time
}

func (s *coreServer) GetManifest(ctx context.Context, _ *pluginv1.Empty) (*pluginv1.Manifest, error) {
	_ = ctx
	return &pluginv1.Manifest{
		PluginId:    "mofang_openapi",
		Name:        "魔方财务 · ZJMF / OpenAPI",
		Version:     "0.2.0",
		Description: "Mofang (ZJMF) OpenAPI automation plugin with JWT auth.",
		Automation: &pluginv1.AutomationCapability{
			Features: []pluginv1.AutomationFeature{
				pluginv1.AutomationFeature_AUTOMATION_FEATURE_CATALOG_SYNC,
				pluginv1.AutomationFeature_AUTOMATION_FEATURE_LIFECYCLE,
				pluginv1.AutomationFeature_AUTOMATION_FEATURE_PORT_MAPPING,
			},
			NotSupportedReasons: map[int32]string{
				int32(pluginv1.AutomationFeature_AUTOMATION_FEATURE_BACKUP):   "mofang openapi has no unified backup interface",
				int32(pluginv1.AutomationFeature_AUTOMATION_FEATURE_SNAPSHOT): "mofang openapi has no unified snapshot interface",
				int32(pluginv1.AutomationFeature_AUTOMATION_FEATURE_FIREWALL): "mofang openapi has no unified firewall interface",
			},
		},
	}, nil
}

func (s *coreServer) GetConfigSchema(ctx context.Context, _ *pluginv1.Empty) (*pluginv1.ConfigSchema, error) {
	_ = ctx
	return &pluginv1.ConfigSchema{
		JsonSchema: `{
  "title": "魔方财务 · ZJMF / OpenAPI",
  "type": "object",
  "properties": {
    "api_mode":{"type":"string","title":"接口模式（魔方财务选 zjmf）","enum":["v1","zjmf"],"default":"v1"},
    "zjmf_profile":{"type":"string","title":"魔方财务接口（仅 zjmf）","enum":["module","module_v1","dcim"],"default":"dcim","description":"module 走通用模块。module_v1 用于提供 /v1 配置升级的旧站。dcim 保留机房接口。"},
    "catalog_namespace":{"type":"integer","title":"目录编号空间","description":"不同上游使用不同编号。0 保留历史 ID，同步后请勿变更。","minimum":0,"maximum":9999,"default":0},
    "base_url": { "type": "string", "title": "Base URL", "description": "e.g. https://mofang.example.com" },
    "account": { "type": "string", "title": "OpenAPI Account", "description": "email or phone enabled for API login" },
    "api_password": { "type": "string", "title": "OpenAPI Password", "format": "password", "description": "独立 API 密码" },
    "force_enable_refund": {"type":"boolean","title":"强制开启魔方退款","description":"默认关闭。上游停用和退款可能不同步。开关影响共享本自动化实例的所有商品，仍须允许商品类型退款。","default":false},
    "refund_confirmation": {"type":"string","title":"退款风险确认","x-confirm-for":"force_enable_refund","x-confirm-text":"我已确认魔方退款行为可能会带来资源和财产损失，我愿承担所有后果且此行为和小黑财务无关。"},
    "enable_dcimcloud_nat": {"type":"boolean","title":"魔方云 NAT 转发（TCP）","description":"仅适用于 zjmf 的 module 或 module_v1，且实例提供 dcimcloud NAT 模块。外部端口留空时自动分配。","default":false},
    "expected_client_id": {"type":"integer","title":"校验上游客户 ID","description":"仅 zjmf，填写后连接检查同时核对客户编号并查询余额。0 表示关闭。","default":0,"minimum":0},
    "max_order_cents": {"type":"integer","title":"新购单笔上限（人民币分）","description":"仅 module_v1，须指定客户及商品编号。启用后核对购物车、报价及账单，0 使用原有下单流程。","default":0,"minimum":0},
    "product_id": { "type": "integer", "title": "Default Product ID", "description": "used by create-host flow", "default": 0, "minimum": 0 },
    "billing_cycle": { "type": "string", "title": "Default Billing Cycle", "default": "monthly" },
    "cancel_type": { "type": "string", "title": "Cancel Type", "default": "Immediate", "enum": ["Immediate", "Endofbilling"] },
    "cancel_reason": { "type": "string", "title": "Cancel Reason", "default": "automation cancel request" },
    "configoption_template": { "type": "object", "title": "ConfigOption Template", "description": "cart/products 的 configoption 模板，支持 {{cpu}}/{{memory_gb}}/{{disk_gb}}/{{bandwidth}}/{{host_name}}/{{sys_pwd}}" },
    "customfield_template": { "type": "object", "title": "CustomField Template", "description": "cart/products 的 customfield 模板，支持同上占位符" },
    "os_template": { "type": "object", "title": "OS Template", "description": "cart/products 的 os 模板，支持 {{os}}" },
    "enable_catalog_sync": { "type": "boolean", "title": "Enable Catalog Sync", "default": true },
    "enable_create_host": { "type": "boolean", "title": "允许自动下单开通", "description": "启用前请核对上游专用账号、购物车和计费选项。", "default": false },
    "timeout_sec": { "type": "integer", "title": "单次请求超时（秒）", "default": 30, "minimum": 1, "maximum": 60 },
    "retry": { "type": "integer", "title": "Retry", "default": 1, "minimum": 0, "maximum": 5 },
    "dry_run": { "type": "boolean", "title": "Dry Run", "default": false }
  },
  "required": ["base_url","account","api_password"]
}`,
		UiSchema: `{
  "api_password": { "ui:widget": "password" }
}`,
	}, nil
}

func (s *coreServer) ValidateConfig(ctx context.Context, req *pluginv1.ValidateConfigRequest) (*pluginv1.ValidateConfigResponse, error) {
	_ = ctx
	cfg, err := parseConfigWithDefaults(req.GetConfigJson())
	if err != nil {
		return &pluginv1.ValidateConfigResponse{Ok: false, Error: err.Error()}, nil
	}
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.Account) == "" || strings.TrimSpace(cfg.APIPassword) == "" {
		return &pluginv1.ValidateConfigResponse{Ok: false, Error: "base_url/account/api_password required"}, nil
	}
	if cfg.ProductID < 0 || cfg.CancelType != "" && cfg.CancelType != "Immediate" && cfg.CancelType != "Endofbilling" {
		return &pluginv1.ValidateConfigResponse{Error: "商品编号或取消策略无效"}, nil
	}
	for _, tmpl := range []any{cfg.ConfigOptionTmpl, cfg.CustomFieldTmpl, cfg.OSTmpl} {
		if _, ok := tmpl.(map[string]any); !ok && tmpl != nil {
			return &pluginv1.ValidateConfigResponse{Error: "配置模板必须是 JSON 对象"}, nil
		}
	}
	if cfg.TimeoutSec < 0 || cfg.TimeoutSec > 60 {
		return &pluginv1.ValidateConfigResponse{Ok: false, Error: "timeout_sec out of range"}, nil
	}
	if cfg.Retry < 0 || cfg.Retry > 5 {
		return &pluginv1.ValidateConfigResponse{Ok: false, Error: "retry out of range"}, nil
	}
	return &pluginv1.ValidateConfigResponse{Ok: true}, nil
}

func parseConfigWithDefaults(raw string) (config, error) {
	cfg := config{EnableCatalog: true, Mode: "v1"}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, err
	}
	switch cfg.Profile {
	case "", "module", "module_v1", "dcim":
	default:
		return cfg, fmt.Errorf("invalid zjmf_profile")
	}
	if cfg.Mode != "" && cfg.Mode != "v1" && cfg.Mode != "zjmf" {
		return cfg, fmt.Errorf("invalid api_mode")
	}
	if cfg.ForceEnableRefund && !cfg.Confirmed() {
		return cfg, fmt.Errorf("请逐字输入完整的魔方退款风险确认声明")
	}
	if cfg.EnableDCIMNAT && (cfg.Mode != "zjmf" || (cfg.Profile != "module" && cfg.Profile != "module_v1")) {
		return cfg, fmt.Errorf("魔方云 NAT 转发需要 zjmf 的 module 或 module_v1 模式")
	}
	if cfg.MaxOrderCents < 0 || cfg.ExpectedClientID < 0 || cfg.ExpectedClientID > 0 && cfg.Mode != "zjmf" || cfg.MaxOrderCents > 0 && (cfg.ExpectedClientID == 0 || cfg.ProductID <= 0 || cfg.Profile != "module_v1") {
		return cfg, fmt.Errorf("限额下单需要 module_v1、客户编号及商品编号")
	}
	return cfg, nil
}
func (s *coreServer) Init(ctx context.Context, req *pluginv1.InitRequest) (*pluginv1.InitResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(req.GetConfigJson()) != "" {
		cfg, err := parseConfigWithDefaults(req.GetConfigJson())
		if err != nil {
			return &pluginv1.InitResponse{Ok: false, Error: "invalid config"}, nil
		}
		s.cfg = cfg
		s.session = newSession()
	}
	s.instance = req.GetInstanceId()
	s.updatedAt = time.Now()
	return &pluginv1.InitResponse{Ok: true}, nil
}

func (s *coreServer) ReloadConfig(ctx context.Context, req *pluginv1.ReloadConfigRequest) (*pluginv1.ReloadConfigResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = ctx
	cfg, err := parseConfigWithDefaults(req.GetConfigJson())
	if err != nil {
		return &pluginv1.ReloadConfigResponse{Ok: false, Error: "invalid config"}, nil
	}
	s.cfg = cfg
	s.session = newSession()
	s.updatedAt = time.Now()
	return &pluginv1.ReloadConfigResponse{Ok: true}, nil
}

func (s *coreServer) Health(ctx context.Context, req *pluginv1.HealthCheckRequest) (*pluginv1.HealthCheckResponse, error) {
	s.mu.Lock()
	initialized := req.GetInstanceId() != "" && s.instance != ""
	verify := s.cfg.Mode == "zjmf" && s.cfg.ExpectedClientID > 0
	s.mu.Unlock()
	res := &pluginv1.HealthCheckResponse{Status: pluginv1.HealthStatus_HEALTH_STATUS_OK, Message: "ok", UnixMillis: time.Now().UnixMilli()}
	if verify {
		c, err := s.newClient()
		if err != nil {
			return nil, err
		}
		b, err := c.financeBalance(ctx)
		if err != nil {
			res.Status = pluginv1.HealthStatus_HEALTH_STATUS_ERROR
			res.Message = err.Error()
		} else {
			res.Message = fmt.Sprintf("客户 %d · 余额 %s %d.%02d", c.expectedClientID, b.code, b.cents/100, b.cents%100)
		}
	} else if !initialized {
		res.Message = "not initialized"
	}
	return res, nil
}

func (s *coreServer) newClient() (*Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session == nil {
		s.session = newSession()
	}
	cfg := s.cfg
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.Account) == "" || strings.TrimSpace(cfg.APIPassword) == "" {
		return nil, fmt.Errorf("missing config")
	}
	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	if timeout == 0 && cfg.Mode == "zjmf" {
		timeout = 30 * time.Second
	}
	// Existing v1 instances defaulted to checkout enabled. ZJMF clears the
	// dedicated cart and debits credit, so new integrations must opt in.
	checkout := cfg.Mode != "zjmf"
	if cfg.EnableCreateHost != nil {
		checkout = *cfg.EnableCreateHost
	}
	c := NewClient(
		cfg.BaseURL,
		cfg.Account,
		cfg.APIPassword,
		cfg.ProductID,
		cfg.BillingCycle,
		cfg.CancelType,
		cfg.CancelReason,
		cfg.ConfigOptionTmpl,
		cfg.CustomFieldTmpl,
		cfg.OSTmpl,
		cfg.EnableCatalog,
		checkout,
		timeout,
	)
	c.finance = cfg.Mode == "zjmf"
	c.expectedClientID = cfg.ExpectedClientID
	c.maxOrderCents = cfg.MaxOrderCents
	c.profile = cfg.Profile
	c.dcimNAT = cfg.EnableDCIMNAT && c.finance && (cfg.Profile == "module" || cfg.Profile == "module_v1")
	c.session = s.session
	c.dryRun = cfg.DryRun
	return c, nil
}

func (s *coreServer) newClientWithTrace() (*Client, *HTTPLogEntry, error) {
	client, err := s.newClient()
	if err != nil {
		return nil, nil, err
	}
	var last HTTPLogEntry
	client.WithLogger(func(_ context.Context, entry HTTPLogEntry) {
		last = entry
	})
	return client, &last, nil
}

func (s *coreServer) retry(fn func() error) error {
	s.mu.Lock()
	retries := s.cfg.Retry
	s.mu.Unlock()
	if retries < 0 {
		return fn()
	}
	var err error
	for i := 0; i <= retries; i++ {
		err = fn()
		if err == nil || errors.Is(err, errFinanceAuth) {
			return err
		}
	}
	return err
}

func wrapHTTPTraceErr(err error, _ *HTTPLogEntry) error {
	// Never embed upstream response bodies, keys or session headers in RPC errors.
	return err
}

type automationServer struct {
	pluginv1.UnimplementedAutomationServiceServer
	core *coreServer
}

func (a *automationServer) ListAreas(ctx context.Context, _ *pluginv1.Empty) (*pluginv1.ListAreasResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationArea
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListAreas(ctx)
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationArea, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationArea{Id: it.ID, Name: it.Name, State: int32(it.State)})
	}
	return &pluginv1.ListAreasResponse{Items: out}, nil
}

func (a *automationServer) ListLines(ctx context.Context, _ *pluginv1.Empty) (*pluginv1.ListLinesResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationLine
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListLines(ctx)
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationLine, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationLine{Id: it.ID, Name: it.Name, AreaId: it.AreaID, State: int32(it.State)})
	}
	return &pluginv1.ListLinesResponse{Items: out}, nil
}

func (a *automationServer) ListPackages(ctx context.Context, req *pluginv1.ListPackagesRequest) (*pluginv1.ListPackagesResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationProduct
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListProducts(ctx, req.GetLineId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationPackage, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationPackage{
			Id:            it.ID,
			Name:          it.Name,
			Cpu:           int32(it.CPU),
			MemoryGb:      int32(it.MemoryGB),
			DiskGb:        int32(it.DiskGB),
			BandwidthMbps: int32(it.Bandwidth),
			PortNum:       int32(it.PortNum),
			MonthlyPrice:  it.Price,
			CapacityRemaining: func(v int) *int32 {
				n := int32(v)
				return &n
			}(it.CapacityRemaining),
		})
	}
	return &pluginv1.ListPackagesResponse{Items: out}, nil
}

func (a *automationServer) ListImages(ctx context.Context, req *pluginv1.ListImagesRequest) (*pluginv1.ListImagesResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationImage
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListImages(ctx, req.GetLineId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationImage, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationImage{Id: it.ImageID, Name: it.Name, Type: it.Type})
	}
	return &pluginv1.ListImagesResponse{Items: out}, nil
}

func (a *automationServer) CreateInstance(ctx context.Context, req *pluginv1.CreateInstanceRequest) (*pluginv1.CreateInstanceResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.CreateInstanceResponse{InstanceId: time.Now().Unix()}, nil
	}
	expire := time.Now().AddDate(0, 1, 0)
	if req.GetExpireAtUnix() > 0 {
		expire = time.Unix(req.GetExpireAtUnix(), 0)
	}
	r := appshared.AutomationCreateHostRequest{
		LineID: req.GetLineId(), PackageID: req.GetPackageId(), ImageID: req.GetImageId(),
		OS:         req.GetOs(),
		CPU:        int(req.GetCpu()),
		MemoryGB:   int(req.GetMemoryGb()),
		DiskGB:     int(req.GetDiskGb()),
		Bandwidth:  int(req.GetBandwidthMbps()),
		ExpireTime: expire,
		HostName:   req.GetName(),
		SysPwd:     req.GetPassword(),
		VNCPwd:     req.GetVncPassword(),
		PortNum:    int(req.GetPortNum()),
	}
	res, err := c.CreateHost(ctx, r)
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	if c.invoiceID > 0 {
		return &pluginv1.CreateInstanceResponse{TaskId: fmt.Sprintf("zjmf-invoice:%d", c.invoiceID), TaskStatus: "pending"}, nil
	}
	return &pluginv1.CreateInstanceResponse{InstanceId: res.HostID}, nil
}

func (a *automationServer) GetInstance(ctx context.Context, req *pluginv1.GetInstanceRequest) (*pluginv1.GetInstanceResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var info appshared.AutomationHostInfo
	err = a.core.retry(func() error {
		var callErr error
		info, callErr = c.GetHostInfo(ctx, req.GetInstanceId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	expire := int64(0)
	if info.ExpireAt != nil {
		expire = info.ExpireAt.Unix()
	}
	return &pluginv1.GetInstanceResponse{
		Instance: &pluginv1.AutomationInstance{
			Id:            info.HostID,
			Name:          info.HostName,
			State:         int32(info.State),
			Cpu:           int32(info.CPU),
			MemoryGb:      int32(info.MemoryGB),
			DiskGb:        int32(info.DiskGB),
			BandwidthMbps: int32(info.Bandwidth),
			RemoteIp:      info.RemoteIP,
			PanelPassword: info.PanelPassword,
			VncPassword:   info.VNCPassword,
			OsPassword:    info.OSPassword,
			ExpireAtUnix:  expire,
		},
	}, nil
}

func (a *automationServer) ListInstancesSimple(ctx context.Context, req *pluginv1.ListInstancesSimpleRequest) (*pluginv1.ListInstancesSimpleResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationHostSimple
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListHostSimple(ctx, req.GetSearchTag())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationInstanceSimple, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationInstanceSimple{Id: it.ID, Name: it.HostName, Ip: it.IP})
	}
	return &pluginv1.ListInstancesSimpleResponse{Items: out}, nil
}

func (a *automationServer) Start(ctx context.Context, req *pluginv1.StartRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.StartHost(ctx, req.GetInstanceId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) Shutdown(ctx context.Context, req *pluginv1.ShutdownRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.ShutdownHost(ctx, req.GetInstanceId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) Reboot(ctx context.Context, req *pluginv1.RebootRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.RebootHost(ctx, req.GetInstanceId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) Rebuild(ctx context.Context, req *pluginv1.RebuildRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.ResetOS(ctx, req.GetInstanceId(), req.GetImageId(), req.GetPassword())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) ResetPassword(ctx context.Context, req *pluginv1.ResetPasswordRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.ResetOSPassword(ctx, req.GetInstanceId(), req.GetPassword())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) ElasticUpdate(ctx context.Context, req *pluginv1.ElasticUpdateRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	r := appshared.AutomationElasticUpdateRequest{HostID: req.GetInstanceId()}
	if req.Cpu != nil {
		v := int(req.GetCpu())
		r.CPU = &v
	}
	if req.MemoryGb != nil {
		v := int(req.GetMemoryGb())
		r.MemoryGB = &v
	}
	if req.DiskGb != nil {
		v := int(req.GetDiskGb())
		r.DiskGB = &v
	}
	if req.BandwidthMbps != nil {
		v := int(req.GetBandwidthMbps())
		r.Bandwidth = &v
	}
	if req.PortNum != nil {
		v := int(req.GetPortNum())
		r.PortNum = &v
	}
	err = c.ElasticUpdate(ctx, r)
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) Lock(ctx context.Context, req *pluginv1.LockRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.LockHost(ctx, req.GetInstanceId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) Unlock(ctx context.Context, req *pluginv1.UnlockRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.UnlockHost(ctx, req.GetInstanceId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) Renew(ctx context.Context, req *pluginv1.RenewRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	next := time.Unix(req.GetNextDueAtUnix(), 0)
	err = c.RenewHost(ctx, req.GetInstanceId(), next)
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) Destroy(ctx context.Context, req *pluginv1.DestroyRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	id := req.GetInstanceId()
	if id <= 0 {
		return nil, fmt.Errorf("无效主机编号")
	}
	err = c.DeleteHost(ctx, id)
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	if c.finance {
		return &pluginv1.OperationResult{
			Ok: true, HostId: id, Action: "delete",
			TaskId: fmt.Sprintf("zjmf-cancel:%d", id), TaskStatus: "pending",
		}, nil
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) GetPanelURL(ctx context.Context, req *pluginv1.GetPanelURLRequest) (*pluginv1.GetPanelURLResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var url string
	err = a.core.retry(func() error {
		var callErr error
		url, callErr = c.GetPanelURL(ctx, req.GetInstanceName(), req.GetPanelPassword())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.GetPanelURLResponse{Url: url}, nil
}

func (a *automationServer) GetVNCURL(ctx context.Context, req *pluginv1.GetVNCURLRequest) (*pluginv1.GetVNCURLResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var url string
	err = a.core.retry(func() error {
		var callErr error
		url, callErr = c.GetVNCURL(ctx, req.GetInstanceId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.GetVNCURLResponse{Url: url}, nil
}

func (a *automationServer) GetMonitor(ctx context.Context, req *pluginv1.GetMonitorRequest) (*pluginv1.GetMonitorResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var mon appshared.AutomationMonitor
	err = a.core.retry(func() error {
		var callErr error
		mon, callErr = c.GetMonitor(ctx, req.GetInstanceId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	raw := map[string]any{
		"CpuStats":     float64(mon.CPUPercent),
		"MemoryStats":  float64(mon.MemoryPercent),
		"StorageStats": float64(mon.StoragePercent),
		"NetworkStats": map[string]any{
			"BytesSentPersec":     mon.BytesOut,
			"BytesReceivedPersec": mon.BytesIn,
		},
	}
	b, _ := json.Marshal(raw)
	return &pluginv1.GetMonitorResponse{RawJson: string(b)}, nil
}

func (a *automationServer) ListPortMappings(ctx context.Context, req *pluginv1.ListPortMappingsRequest) (*pluginv1.ListPortMappingsResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationPortMapping
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListPortMappings(ctx, req.GetInstanceId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationPortMapping, 0, len(items))
	for _, it := range items {
		id := toInt64(it["id"])
		if id == 0 {
			id = toInt64(it["ID"])
		}
		out = append(out, &pluginv1.AutomationPortMapping{
			Id:    id,
			Name:  toString(it["name"]),
			Sport: toString(it["sport"]),
			Dport: toInt64(it["dport"]),
		})
	}
	return &pluginv1.ListPortMappingsResponse{Items: out}, nil
}

func (a *automationServer) AddPortMapping(ctx context.Context, req *pluginv1.AddPortMappingRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.AddPortMapping(ctx, appshared.AutomationPortMappingCreate{
		HostID: req.GetInstanceId(),
		Name:   req.GetName(),
		Sport:  req.GetSport(),
		Dport:  req.GetDport(),
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) DeletePortMapping(ctx context.Context, req *pluginv1.DeletePortMappingRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.DeletePortMapping(ctx, req.GetInstanceId(), req.GetMappingId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) FindPortCandidates(ctx context.Context, req *pluginv1.FindPortCandidatesRequest) (*pluginv1.FindPortCandidatesResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var ports []int64
	err = a.core.retry(func() error {
		var callErr error
		ports, callErr = c.FindPortCandidates(ctx, req.GetInstanceId(), req.GetKeywords())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.FindPortCandidatesResponse{Ports: ports}, nil
}

func (a *automationServer) ListBackups(ctx context.Context, req *pluginv1.ListBackupsRequest) (*pluginv1.ListBackupsResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationBackup
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListBackups(ctx, req.GetInstanceId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationBackup, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationBackup{
			Id:            toInt64(it["id"]),
			Name:          fmt.Sprint(it["name"]),
			CreatedAtUnix: toTimeUnix(it["created_at"], it["created_at_unix"]),
			State:         int32(toInt64(it["state"])),
		})
	}
	return &pluginv1.ListBackupsResponse{Items: out}, nil
}

func (a *automationServer) CreateBackup(ctx context.Context, req *pluginv1.CreateBackupRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.CreateBackup(ctx, req.GetInstanceId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) DeleteBackup(ctx context.Context, req *pluginv1.DeleteBackupRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.DeleteBackup(ctx, req.GetInstanceId(), req.GetBackupId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) RestoreBackup(ctx context.Context, req *pluginv1.RestoreBackupRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.RestoreBackup(ctx, req.GetInstanceId(), req.GetBackupId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) ListSnapshots(ctx context.Context, req *pluginv1.ListSnapshotsRequest) (*pluginv1.ListSnapshotsResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationSnapshot
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListSnapshots(ctx, req.GetInstanceId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationSnapshot, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationSnapshot{
			Id:            toInt64(it["id"]),
			Name:          fmt.Sprint(it["name"]),
			CreatedAtUnix: toTimeUnix(it["created_at"], it["created_at_unix"]),
			State:         int32(toInt64(it["state"])),
		})
	}
	return &pluginv1.ListSnapshotsResponse{Items: out}, nil
}

func (a *automationServer) CreateSnapshot(ctx context.Context, req *pluginv1.CreateSnapshotRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.CreateSnapshot(ctx, req.GetInstanceId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) DeleteSnapshot(ctx context.Context, req *pluginv1.DeleteSnapshotRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.DeleteSnapshot(ctx, req.GetInstanceId(), req.GetSnapshotId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) RestoreSnapshot(ctx context.Context, req *pluginv1.RestoreSnapshotRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.RestoreSnapshot(ctx, req.GetInstanceId(), req.GetSnapshotId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) ListFirewallRules(ctx context.Context, req *pluginv1.ListFirewallRulesRequest) (*pluginv1.ListFirewallRulesResponse, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	var items []appshared.AutomationFirewallRule
	err = a.core.retry(func() error {
		var callErr error
		items, callErr = c.ListFirewallRules(ctx, req.GetInstanceId())
		return callErr
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	out := make([]*pluginv1.AutomationFirewallRule, 0, len(items))
	for _, it := range items {
		out = append(out, &pluginv1.AutomationFirewallRule{
			Id:        toInt64(it["id"]),
			Direction: toString(it["direction"]),
			Protocol:  toString(it["protocol"]),
			Method:    toString(it["method"]),
			Port:      toString(it["port"]),
			Ip:        toString(it["ip"]),
			Priority:  int32(toInt64(it["priority"])),
		})
	}
	return &pluginv1.ListFirewallRulesResponse{Items: out}, nil
}

func (a *automationServer) AddFirewallRule(ctx context.Context, req *pluginv1.AddFirewallRuleRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.AddFirewallRule(ctx, appshared.AutomationFirewallRuleCreate{
		HostID:    req.GetInstanceId(),
		Direction: req.GetDirection(),
		Protocol:  req.GetProtocol(),
		Method:    req.GetMethod(),
		Port:      req.GetPort(),
		IP:        req.GetIp(),
		Priority:  int(req.GetPriority()),
	})
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func (a *automationServer) DeleteFirewallRule(ctx context.Context, req *pluginv1.DeleteFirewallRuleRequest) (*pluginv1.OperationResult, error) {
	c, last, err := a.core.newClientWithTrace()
	if err != nil {
		return nil, err
	}
	if c.dryRun {
		return &pluginv1.OperationResult{Ok: true}, nil
	}
	err = c.DeleteFirewallRule(ctx, req.GetInstanceId(), req.GetRuleId())
	if err != nil {
		return nil, wrapHTTPTraceErr(err, last)
	}
	return &pluginv1.OperationResult{Ok: true}, nil
}

func toTimeUnix(v1 any, v2 any) int64 {
	if v := toInt64(v2); v > 0 {
		// support milliseconds
		if v > 1_000_000_000_000 {
			return v / 1000
		}
		return v
	}
	s := strings.TrimSpace(fmt.Sprint(v1))
	if s == "" || s == "<nil>" {
		return 0
	}
	if i, err := strconv.ParseInt(s, 10, 64); err == nil && i > 0 {
		if i > 1_000_000_000_000 {
			return i / 1000
		}
		return i
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Unix()
	}
	if t, err := time.Parse("2006-01-02 15:04:05", s); err == nil {
		return t.Unix()
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.Unix()
	}
	return 0
}

func main() {
	core := &coreServer{}
	auto := &automationServer{core: core}
	upstream.Serve(core, auto)
}
