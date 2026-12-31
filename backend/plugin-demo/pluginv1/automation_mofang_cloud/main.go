package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
	"xiaoheiplay/pkg/pluginsdk"
	p "xiaoheiplay/plugin/v1"
)

//go:embed config.schema.json
var schema string

type config struct {
	ImageNodes   string `json:"image_nodes"`
	nodes        map[int64][]int64
	Network      string `json:"network_mode"`
	Namespace    int64  `json:"catalog_namespace"`
	Mode         string `json:"api_mode"`
	BaseURL      string `json:"base_url"`
	Account      string `json:"account"`
	Secret       string `json:"secret"`
	Agent        bool   `json:"agent_account"`
	Group        int64  `json:"server_group_id"`
	ClientID     int64  `json:"client_id"`
	Name         string `json:"line_name"`
	IPCount      int    `json:"ip_num"`
	IPGroup      int64  `json:"ip_group"`
	Port         int    `json:"remote_port"`
	LocalBilling bool   `json:"local_billing"`
	Timeout      int    `json:"timeout_sec"`
}
type server struct {
	p.UnimplementedCoreServiceServer
	p.UnimplementedAutomationServiceServer
	active  atomic.Pointer[client]
	standby atomic.Bool
}

func (s *server) GetManifest(context.Context, *p.Empty) (*p.Manifest, error) {
	return &p.Manifest{PluginId: "mofang_cloud", Name: "魔方云 · DCIMS / Legacy", Version: "0.1.11", Automation: &p.AutomationCapability{Features: []p.AutomationFeature{p.AutomationFeature_AUTOMATION_FEATURE_LIFECYCLE, p.AutomationFeature_AUTOMATION_FEATURE_CATALOG_SYNC, p.AutomationFeature_AUTOMATION_FEATURE_PORT_MAPPING},
		PortMappingProtocols: []string{"tcp", "udp", "tcp+udp"},
		NotSupportedReasons: map[int32]string{
			int32(p.AutomationFeature_AUTOMATION_FEATURE_BACKUP):   "魔方云两种模式没有统一的此项接口",
			int32(p.AutomationFeature_AUTOMATION_FEATURE_SNAPSHOT): "魔方云两种模式没有统一的此项接口",
			int32(p.AutomationFeature_AUTOMATION_FEATURE_FIREWALL): "魔方云两种模式没有统一的此项接口",
		}}}, nil
}
func (s *server) GetConfigSchema(context.Context, *p.Empty) (*p.ConfigSchema, error) {
	cfg := config{}
	if c := s.active.Load(); c != nil {
		cfg = c.cfg
	}
	raw, e := cfg.planSchema().Attach(schema)
	if e != nil {
		return nil, e
	}
	return &p.ConfigSchema{JsonSchema: raw, UiSchema: `{"secret":{"ui:widget":"password"}}`}, nil
}
func parse(raw string) (config, error) {
	v := config{Mode: "dcims", Timeout: 15, Port: 22, Name: "魔方云", IPCount: 1}
	if json.Unmarshal([]byte(raw), &v) != nil {
		return v, fmt.Errorf("配置格式错误")
	}
	v.BaseURL = strings.TrimRight(strings.TrimSpace(v.BaseURL), "/")
	if v.Namespace < 0 || v.Namespace > 9999 {
		return v, fmt.Errorf("目录编号空间必须是 0 到 9999 的整数")
	}
	u, e := url.Parse(v.BaseURL)
	if e != nil || u.Host == "" || u.User != nil || u.Scheme != "https" && u.Scheme != "http" || u.RawQuery != "" || u.Fragment != "" || v.Account == "" || v.Secret == "" {
		return v, fmt.Errorf("请配置主控地址和凭据")
	}
	if v.Mode != "dcims" && v.Mode != "legacy" || v.Timeout < 1 || v.Timeout > 90 || v.Port < 1 || v.Port > 65535 || v.IPCount < 0 || v.IPGroup < 0 {
		return v, fmt.Errorf("接口模式、超时、端口或 IP 配置错误")
	}
	nodes, err := parseNodes(v.ImageNodes)
	if err != nil {
		return v, err
	}
	if len(nodes) > 0 && v.Mode != "legacy" {
		return v, fmt.Errorf("节点镜像筛选仅适用于旧版魔方云接口")
	}
	v.nodes = nodes
	switch v.Network {
	case "", "auto":
	case "public":
		if v.IPCount < 1 {
			return v, fmt.Errorf("独立 IPv4 模式请填写至少 1 个 IPv4")
		}
	case "nat":
		if v.Mode != "legacy" {
			return v, fmt.Errorf("VPC / NAT 仅适用于魔方云旧版接口")
		}
	default:
		return v, fmt.Errorf("未知的网络模式")
	}
	if v.Mode == "dcims" && v.Group <= 0 {
		return v, fmt.Errorf("DCIMS 需要服务器分组 ID")
	}
	if v.Mode == "legacy" && v.ClientID <= 0 {
		return v, fmt.Errorf("旧接口需要已存在的上游客户 ID")
	}
	return v, nil
}
func (s *server) ValidateConfig(_ context.Context, r *p.ValidateConfigRequest) (*p.ValidateConfigResponse, error) {
	_, e := parse(r.ConfigJson)
	if e != nil {
		return &p.ValidateConfigResponse{Error: e.Error()}, nil
	}
	return &p.ValidateConfigResponse{Ok: true}, nil
}
func (s *server) Init(_ context.Context, r *p.InitRequest) (*p.InitResponse, error) {
	// The host enables a plugin before the goods type supplies its settings.
	raw := strings.TrimSpace(r.ConfigJson)
	var fields map[string]json.RawMessage
	if raw == "" || (json.Unmarshal([]byte(raw), &fields) == nil && fields != nil && len(fields) == 0) {
		s.standby.Store(true)
		s.active.Store(nil)
		return &p.InitResponse{Ok: true}, nil
	}
	cfg, e := parse(r.ConfigJson)
	if e != nil {
		return &p.InitResponse{Error: e.Error()}, nil
	}
	s.standby.Store(false)
	s.active.Store(&client{cfg: cfg, http: &http.Client{Timeout: time.Duration(cfg.Timeout) * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}})
	return &p.InitResponse{Ok: true}, nil
}
func (s *server) ReloadConfig(ctx context.Context, r *p.ReloadConfigRequest) (*p.ReloadConfigResponse, error) {
	res, e := s.Init(ctx, &p.InitRequest{ConfigJson: r.ConfigJson})
	return &p.ReloadConfigResponse{Ok: res.Ok, Error: res.Error}, e
}
func (s *server) Health(ctx context.Context, req *p.HealthCheckRequest) (*p.HealthCheckResponse, error) {
	_, e := s.client()
	if e != nil {
		// The default process has no upstream. Product calls still require a configured client.
		if s.standby.Load() && req.GetInstanceId() == "default" {
			return &p.HealthCheckResponse{Status: p.HealthStatus_HEALTH_STATUS_OK, Message: "已就绪，连接由商品类型提供", UnixMillis: time.Now().UnixMilli()}, nil
		}
		return &p.HealthCheckResponse{Status: p.HealthStatus_HEALTH_STATUS_ERROR, Message: e.Error(), UnixMillis: time.Now().UnixMilli()}, nil
	}
	return &p.HealthCheckResponse{Status: p.HealthStatus_HEALTH_STATUS_OK, Message: "ok", UnixMillis: time.Now().UnixMilli()}, nil
}
func (s *server) client() (*client, error) {
	c := s.active.Load()
	if c == nil {
		return nil, fmt.Errorf("魔方云尚未配置")
	}
	return c, nil
}
func (s *server) ListAreas(ctx context.Context, _ *p.Empty) (*p.ListAreasResponse, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	r, e := c.areas(ctx)
	if e != nil {
		return nil, e
	}
	for _, a := range r.Items {
		a.Id, e = c.encodeID(a.Id)
		if e != nil {
			return nil, e
		}
	}
	return r, nil
}
func (c *client) areas(ctx context.Context) (*p.ListAreasResponse, error) {
	r := &p.ListAreasResponse{}
	if c.cfg.Mode == "dcims" {
		r.Items = []*p.AutomationArea{{Id: c.cfg.Group, Name: c.cfg.Name, State: 1}}
		return r, nil
	}
	data, e := c.request(ctx, "GET", "/areas", object{"sort": "asc", "list_type": "all"})
	if e != nil {
		return nil, e
	}
	rows, _ := data["data"].([]any)
	for _, raw := range rows {
		m, _ := raw.(object)
		if id := number(m, "id"); id > 0 {
			state := int32(1)
			if field(m, "node_num") == "0" || field(m, "status") == "0" {
				state = 0
			}
			r.Items = append(r.Items, &p.AutomationArea{Id: id, Name: field(m, "name"), State: state})
		}
	}
	return r, nil
}
func (s *server) ListLines(ctx context.Context, r *p.Empty) (*p.ListLinesResponse, error) {
	areas, e := s.ListAreas(ctx, r)
	if e != nil {
		return nil, e
	}
	out := &p.ListLinesResponse{}
	for _, a := range areas.Items {
		out.Items = append(out.Items, &p.AutomationLine{AreaId: a.Id, Id: a.Id, Name: a.Name, State: a.State})
	}
	return out, nil
}

// Controllers supply inventory and images, not retail prices. Packages belong to the finance catalog.
func (s *server) ListPackages(_ context.Context, r *p.ListPackagesRequest) (*p.ListPackagesResponse, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	if _, _, e = c.decodeID(r.LineId, "线路", false); e != nil {
		return nil, e
	}
	return &p.ListPackagesResponse{}, nil
}
func (c *client) images(ctx context.Context, line int64) (*p.ListImagesResponse, error) {
	path := "/mirror_os/enable"
	var q object
	if c.cfg.Mode == "legacy" {
		path = "/image"
		q = object{"per_page": 9999, "sort": "asc"}
	}
	data, e := c.request(ctx, "GET", path, q)
	if e != nil {
		return nil, e
	}
	matches, e := imageFilter(data, line, c.cfg.nodes[line])
	if e != nil {
		return nil, e
	}
	out := &p.ListImagesResponse{}
	seen := map[int64]bool{}
	var visit func(any)
	visit = func(v any) {
		switch row := v.(type) {
		case []any:
			for _, child := range row {
				visit(child)
			}
		case object:
			for _, k := range []string{"os", "list", "items", "children", "data", "images", "mirror_os"} {
				if rows, ok := row[k].([]any); ok {
					visit(rows)
					return
				}
			}
			// The legacy inventory includes retired images. Only enabled
			// entries belong in the install and reinstall selectors.
			if c.cfg.Mode == "legacy" && ((number(row, "status") != 1 && row["status"] != true) || !matches(row)) {
				return
			}
			id, name := number(row, "id", "mirror_os_id", "os_id"), field(row, "name", "os_name")
			if id <= 0 || name == "" || seen[id] {
				return
			}
			seen[id] = true
			typ := "linux"
			if isWindowsImage(row, name, c.cfg.Mode == "legacy") {
				typ = "windows"
			}
			out.Items = append(out.Items, &p.AutomationImage{Id: id, Name: name, Type: typ})
		}
	}
	visit(data)
	if len(out.Items) == 0 && (line == 0 || data["area"] == nil) {
		return nil, fmt.Errorf("主控未返回可用镜像")
	}
	return out, nil
}
func (s *server) ListImages(ctx context.Context, r *p.ListImagesRequest) (*p.ListImagesResponse, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	line, old, e := c.decodeID(r.LineId, "线路", c.cfg.Mode == "legacy")
	if e != nil {
		return nil, e
	}
	if old {
		if e = c.checkArea(ctx, line); e != nil {
			return nil, e
		}
	}
	if c.cfg.Mode == "dcims" && line != 0 && line != c.cfg.Group {
		return nil, fmt.Errorf("线路与分组不符")
	}
	out, e := c.images(ctx, line)
	if e != nil {
		return nil, e
	}
	for _, v := range out.Items {
		v.Id, e = c.encodeID(v.Id)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}

// A catalog snapshot may be stale by checkout or rebuild time. Never
// substitute a different image by name when a specific ID was supplied.
func (c *client) resolveImage(ctx context.Context, line, id int64, name string) (*p.AutomationImage, error) {
	list, err := c.images(ctx, line)
	if err != nil {
		return nil, err
	}
	var found *p.AutomationImage
	for _, img := range list.Items {
		if id == img.Id || id == 0 && strings.EqualFold(strings.TrimSpace(name), img.Name) {
			if found != nil {
				return nil, fmt.Errorf("同名镜像不唯一，请选择编号")
			}
			found = img
		}
	}
	if found == nil {
		return nil, fmt.Errorf("镜像未启用或不可用，请重新同步镜像")
	}
	return found, nil
}
func (c *client) reinstall(ctx context.Context, id int64, image *p.AutomationImage, password string, port int) error {
	if image.GetId() <= 0 {
		return fmt.Errorf("镜像编号不能为空")
	}
	if c.cfg.Mode == "legacy" {
		_, e := c.host(ctx, "PUT", id, "/reinstall", object{"os": image.Id, "port": port})
		return e
	}
	if password == "" {
		return fmt.Errorf("重装密码不能为空")
	}
	_, e := c.host(ctx, "POST", id, "/reinstall", object{"mirror_os_id": image.Id, "os_password": password, "remote_port": port, "boot_mode": "bios", "partition_mode": "default", "format_type": "full"})
	return e
}
func (s *server) CreateInstance(ctx context.Context, r *p.CreateInstanceRequest) (*p.CreateInstanceResponse, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	cfg := c.cfg
	line, selected, err := c.createIDs(ctx, r)
	if err != nil {
		return nil, err
	}
	image := selected.Id
	port := loginPort(selected.Type, cfg.Port)
	path := "/clouds"
	d := object{"client": cfg.ClientID, "hostname": r.Name, "rootpass": r.Password, "os": image, "area": line, "cpu": r.Cpu, "memory": int64(r.MemoryGb) * 1024, "system_disk_size": r.DiskGb, "in_bw": r.BandwidthMbps, "out_bw": r.BandwidthMbps, "port": port}
	if cfg.Mode == "legacy" {
		if err := cfg.network(d, r); err != nil {
			return nil, err
		}
	}
	if cfg.Mode == "dcims" {
		path = "/server/auto_assign"
		d = object{"server_group_id": cfg.Group, "mirror_os_id": image}
		if r.BandwidthMbps > 0 {
			d["in_bw"] = r.BandwidthMbps
			d["out_bw"] = r.BandwidthMbps
		}
		if cfg.IPCount > 0 {
			d["ip"] = []object{{"ip_group_id": cfg.IPGroup, "num": cfg.IPCount}}
		}
		if r.ExpireAtUnix > 0 && !cfg.LocalBilling {
			d["due_time"] = r.ExpireAtUnix
		}
	}
	if err := cfg.applyPlan(d, r); err != nil {
		return nil, err
	}
	m, e := c.request(ctx, "POST", path, d)
	if e != nil {
		return nil, e
	}
	id := number(m, "id", "server_id")
	if ids, ok := m["id"].([]any); ok && cfg.Mode == "legacy" && len(ids) == 1 {
		id = number(object{"id": ids[0]}, "id")
	}
	if id <= 0 {
		return nil, fmt.Errorf("结果未知，未返回主机 ID，禁止重复开通")
	}
	if cfg.Mode == "dcims" {
		if e = c.reinstall(ctx, id, selected, r.Password, port); e != nil {
			return nil, fmt.Errorf("分配成功，主机 %d 装机结果未知，请核查主控，禁止重复分配: %w", id, e)
		}
	}
	return &p.CreateInstanceResponse{InstanceId: id}, nil
}
func (s *server) GetInstance(ctx context.Context, r *p.GetInstanceRequest) (*p.GetInstanceResponse, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	return c.instance(ctx, r, nil)
}

// Use one immutable client for both reads and writes, even during a config reload.
func (c *client) instance(ctx context.Context, r *p.GetInstanceRequest, inbound *int32) (*p.GetInstanceResponse, error) {
	h, e := c.host(ctx, "GET", r.InstanceId, "", nil)
	if e != nil {
		return nil, e
	}
	if id := number(h, "id", "server_id"); id != 0 && id != r.InstanceId {
		return nil, fmt.Errorf("主机编号不匹配")
	}
	if c.cfg.Mode == "legacy" && field(h, "status") == "recycle" {
		return nil, status.Error(codes.FailedPrecondition, "魔方云实例已进入回收站")
	}
	info := &p.AutomationInstance{Id: r.InstanceId, Name: field(h, "hostname", "wltag", "server_name", "name"), RemoteIp: field(h, "primary_ip", "mainip", "zhuip", "main_ip", "dedicatedip"), OsPassword: field(h, "rootpassword", "os_password", "password"), Cpu: int32(number(h, "cpu", "cpu_cores", "cores")), MemoryGb: int32(number(h, "memory", "memory_mb", "mem", "ram") / 1024), DiskGb: int32(number(h, "system_disk_size", "disk_gb")), BandwidthMbps: int32(number(h, "out_bw", "bandwidth"))}
	if number(h, "system_disk_size") > 0 && number(h, "data_disk_size") > 0 {
		info.DiskGb += int32(number(h, "data_disk_size"))
	}
	if inbound != nil && field(h, "in_bw") != "" {
		*inbound = int32(number(h, "in_bw"))
	}
	if info.MemoryGb == 0 {
		for _, k := range []string{"memory", "mem", "ram"} {
			if mem, ok := h[k].(object); ok {
				info.MemoryGb = int32(number(mem, "num", "size", "mb") / 1024)
				break
			}
		}
	}
	if info.DiskGb == 0 {
		for _, k := range []string{"disk", "harddisk", "disk_info"} {
			disks, _ := h[k].([]any)
			for _, raw := range disks {
				disk, _ := raw.(object)
				if field(disk, "type", "disk_type", "kind") == "system" || len(disks) == 1 {
					info.DiskGb = int32(number(disk, "size_gb", "size", "capacity", "quota_gb"))
					break
				}
			}
			if info.DiskGb > 0 {
				break
			}
		}
	}
	if c.cfg.Mode == "legacy" {
		c.legacyDetails(ctx, h, info, inbound)
	}
	if !c.cfg.LocalBilling {
		info.ExpireAtUnix = number(h, "due_time", "expire_time")
	}
	path := "/status"
	if c.cfg.Mode == "dcims" {
		path = "/power_status"
	}
	power, e := c.host(ctx, "GET", r.InstanceId, path, nil)
	if e != nil {
		return nil, e
	}
	state := strings.ToLower(field(power, "power_status", "status"))
	if !hasTask(power) && !hasTask(h) {
		switch state {
		case "on", "power_on", "online", "running", "started":
			info.State = 2
		case "off", "power_off", "offline", "stopped", "shutdown":
			info.State = 3
		case "suspended", "suspend", "paused":
			info.State = 10
		case "failed", "fault", "error":
			info.State = 11
		}
	}
	return &p.GetInstanceResponse{Instance: info}, nil
}
func (s *server) op(ctx context.Context, id int64, action string) (*p.OperationResult, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	method := "POST"
	d := object{}
	if c.cfg.Mode == "dcims" {
		switch action {
		case "on", "off", "reboot":
			action = "power_" + action
		}
	} else if action == "terminate" {
		method = "DELETE"
		action = ""
	} else if action == "suspend" {
		d["type"] = "other"
	}
	if action != "" {
		action = "/" + action
	}
	_, e = c.host(ctx, method, id, action, d)
	return success(e)
}
func success(e error) (*p.OperationResult, error) {
	if e != nil {
		return nil, e
	}
	return &p.OperationResult{Ok: true}, nil
}
func (s *server) Start(ctx context.Context, r *p.StartRequest) (*p.OperationResult, error) {
	return s.op(ctx, r.InstanceId, "on")
}
func (s *server) Shutdown(ctx context.Context, r *p.ShutdownRequest) (*p.OperationResult, error) {
	return s.op(ctx, r.InstanceId, "off")
}
func (s *server) Reboot(ctx context.Context, r *p.RebootRequest) (*p.OperationResult, error) {
	return s.op(ctx, r.InstanceId, "reboot")
}
func (s *server) Lock(ctx context.Context, r *p.LockRequest) (*p.OperationResult, error) {
	return s.op(ctx, r.InstanceId, "suspend")
}
func (s *server) Unlock(ctx context.Context, r *p.UnlockRequest) (*p.OperationResult, error) {
	return s.op(ctx, r.InstanceId, "unsuspend")
}
func (s *server) Destroy(ctx context.Context, r *p.DestroyRequest) (*p.OperationResult, error) {
	return s.op(ctx, r.InstanceId, "terminate")
}
func (s *server) Rebuild(ctx context.Context, r *p.RebuildRequest) (*p.OperationResult, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	image, _, e := c.decodeID(r.ImageId, "镜像", false)
	if e != nil {
		return nil, e
	}
	selected, e := c.resolveImage(ctx, 0, image, "")
	if e != nil {
		return nil, e
	}
	port := c.cfg.Port
	if c.cfg.Mode == "legacy" && c.cfg.Network == "nat" && !customPort(port) {
		// Mirror the native console: a nonstandard instance port survives a
		// reinstall. Reject mismatched host details before any destructive call.
		current, err := c.host(ctx, "GET", r.InstanceId, "", nil)
		if err != nil {
			return nil, err
		}
		if id := number(current, "id"); id != 0 && id != r.InstanceId {
			return nil, fmt.Errorf("主机编号不匹配")
		}
		if existing := int(number(current, "port")); customPort(existing) {
			port = existing
		}
	}
	return success(c.reinstall(ctx, r.InstanceId, selected, r.Password, loginPort(selected.Type, port)))
}
func (s *server) ResetPassword(ctx context.Context, r *p.ResetPasswordRequest) (*p.OperationResult, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	if r.Password == "" {
		return nil, fmt.Errorf("密码不能为空")
	}
	if c.cfg.Mode == "dcims" {
		_, e = c.host(ctx, "POST", r.InstanceId, "/password_reset", object{"new_password": r.Password, "username": ""})
	} else {
		_, e = c.host(ctx, "PUT", r.InstanceId, "/password", object{"password": r.Password})
	}
	return success(e)
}
func (s *server) GetVNCURL(ctx context.Context, r *p.GetVNCURLRequest) (*p.GetVNCURLResponse, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	m, e := c.host(ctx, "POST", r.InstanceId, "/vnc", nil)
	if e != nil {
		return nil, e
	}
	link := field(m, "vnc_link_url", "vnc_url_https", "vnc_url_http", "url", "link", "vnc_url")
	if c.cfg.Mode == "legacy" && !strings.HasPrefix(link, "http") {
		link = c.legacyConsole(m)
	}
	u, err := url.Parse(link)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Scheme != "https" && u.Scheme != "http" {
		return nil, fmt.Errorf("主控未返回有效 VNC 链接")
	}
	return &p.GetVNCURLResponse{Url: link}, nil
}
func (s *server) Renew(ctx context.Context, r *p.RenewRequest) (*p.OperationResult, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	if !c.cfg.LocalBilling {
		return nil, fmt.Errorf("主控未提供续费接口，请在魔方云处理到期时间，或配置由小黑独立管理有效期")
	}
	_, e = c.host(ctx, "GET", r.InstanceId, "", nil)
	return success(e)
}
func (s *server) ElasticUpdate(ctx context.Context, r *p.ElasticUpdateRequest) (*p.OperationResult, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	inbound := int32(-1)
	current, e := c.instance(ctx, &p.GetInstanceRequest{InstanceId: r.InstanceId}, &inbound)
	if e != nil {
		return nil, e
	}
	v := current.Instance
	if r.DiskGb != nil && r.GetDiskGb() != v.DiskGb || r.PortNum != nil && r.GetPortNum() > 0 {
		return nil, fmt.Errorf("主控不支持在线调整磁盘或端口配额")
	}
	d := object{}
	if r.Cpu != nil && r.GetCpu() != v.Cpu {
		d["cpu"] = r.GetCpu()
	}
	if r.MemoryGb != nil && r.GetMemoryGb() != v.MemoryGb {
		d["memory"] = int64(r.GetMemoryGb()) * 1024
	}
	opts, err := c.cfg.plan(r.ProviderValuesJson)
	if err != nil {
		return nil, err
	}
	in, out := r.GetBandwidthMbps(), r.GetBandwidthMbps()
	if n, ok := opts["inbound_mbps"]; ok {
		in = n
	}
	if n, ok := opts["outbound_mbps"]; ok {
		out = n
	}
	bw := r.BandwidthMbps != nil && (out != v.BandwidthMbps || inbound >= 0 && inbound != in)
	if c.cfg.Mode == "dcims" {
		if len(d) != 0 {
			return nil, fmt.Errorf("DCIMS 只支持调整带宽")
		}
		if !bw {
			return success(nil)
		}
		_, e = c.host(ctx, "PUT", r.InstanceId, "/in_bandwidth", object{"in_bw": in})
		if e != nil {
			return nil, e
		}
		_, e = c.host(ctx, "PUT", r.InstanceId, "/out_bandwidth", object{"out_bw": out})
		if e != nil {
			return nil, fmt.Errorf("入方向已修改，出方向结果未知: %w", e)
		}
	} else {
		if bw {
			d["in_bw"] = in
			d["out_bw"] = out
		}
		if len(d) == 0 {
			return success(nil)
		}
		_, e = c.host(ctx, "PUT", r.InstanceId, "", d)
		if e != nil {
			return nil, e
		}
		// The legacy controller requires the same payload at both endpoints,
		// even if only CPU and memory changed.
		_, e = c.host(ctx, "PUT", r.InstanceId, "/bw", d)
		if e != nil {
			return nil, fmt.Errorf("主机属性已修改，第二步改配结果未知: %w", e)
		}
	}
	return success(e)
}
func main() {
	s := &server{}
	pluginsdk.Serve(map[string]pluginsdk.Plugin{
		pluginsdk.PluginKeyCore:       &pluginsdk.CoreGRPCPlugin{Impl: s},
		pluginsdk.PluginKeyAutomation: &pluginsdk.AutomationGRPCPlugin{Impl: s},
	})
}

func hasTask(m object) bool {
	switch strings.TrimSpace(field(m, "task", "task_type")) {
	case "", "0", "false", "[]", "map[]":
		return false
	default:
		return true
	}
}
