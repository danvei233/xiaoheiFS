// Package upstream isolates provider catalog IDs used by the finance server's
// global line/image tables. Package IDs are already scoped by plan group.
// Host, order, task and invoice IDs are always forwarded untouched.
package upstream

import (
	"context"
	"encoding/json"
	"fmt"
	"google.golang.org/protobuf/proto"
	"net/url"
	"strings"
	"sync"
	"xiaoheiplay/pkg/pluginsdk"
	p "xiaoheiplay/plugin/v1"
)

// Nonzero namespaces accept 10-digit provider IDs and fit JS safe integers.
const span int64 = 10000000000

type connector struct {
	p.CoreServiceServer
	p.AutomationServiceServer
	mu    sync.RWMutex
	space int64
}

func Serve(core p.CoreServiceServer, auto p.AutomationServiceServer) {
	c := &connector{CoreServiceServer: core, AutomationServiceServer: auto}
	pluginsdk.Serve(map[string]pluginsdk.Plugin{
		pluginsdk.PluginKeyCore:       &pluginsdk.CoreGRPCPlugin{Impl: c},
		pluginsdk.PluginKeyAutomation: &pluginsdk.AutomationGRPCPlugin{Impl: c},
	})
}

func namespace(raw string) (int64, error) {
	var cfg struct {
		Space int64 `json:"catalog_namespace"`
	}
	if raw != "" && json.Unmarshal([]byte(raw), &cfg) != nil || cfg.Space < 0 || cfg.Space > 9999 {
		return 0, fmt.Errorf("目录编号空间必须是 0 到 9999 的整数")
	}
	return cfg.Space, nil
}
func (c *connector) ValidateConfig(ctx context.Context, r *p.ValidateConfigRequest) (*p.ValidateConfigResponse, error) {
	var input struct {
		URL string `json:"base_url"`
	}
	if json.Unmarshal([]byte(r.ConfigJson), &input) != nil {
		return &p.ValidateConfigResponse{Error: "配置格式无效"}, nil
	}
	u, err := url.Parse(strings.TrimSpace(input.URL))
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Scheme != "http" && u.Scheme != "https" {
		return &p.ValidateConfigResponse{Error: "请填写完整的上游 HTTP 或 HTTPS 地址，不含账号或查询参数"}, nil
	}
	if _, e := namespace(r.ConfigJson); e != nil {
		return &p.ValidateConfigResponse{Error: e.Error()}, nil
	}
	return c.CoreServiceServer.ValidateConfig(ctx, r)
}
func (c *connector) Init(ctx context.Context, r *p.InitRequest) (*p.InitResponse, error) {
	n, e := namespace(r.ConfigJson)
	if e != nil {
		return &p.InitResponse{Error: e.Error()}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	v, e := c.CoreServiceServer.Init(ctx, r)
	if e == nil && v.Ok {
		c.space = n
	}
	return v, e
}
func (c *connector) ReloadConfig(ctx context.Context, r *p.ReloadConfigRequest) (*p.ReloadConfigResponse, error) {
	n, e := namespace(r.ConfigJson)
	if e != nil {
		return &p.ReloadConfigResponse{Error: e.Error()}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	v, e := c.CoreServiceServer.ReloadConfig(ctx, r)
	if e == nil && v.Ok {
		c.space = n
	}
	return v, e
}

func (c *connector) translate(local bool, ids ...*int64) error {
	if c.space == 0 {
		return nil
	}
	for _, id := range ids {
		if *id == 0 {
			continue
		}
		if !local {
			*id -= c.space * span
		}
		if *id <= 0 || *id >= span {
			return fmt.Errorf("线路或镜像编号不属于此目录，请检查编号空间并重新同步")
		}
		if local {
			*id += c.space * span
		}
	}
	return nil
}
func (c *connector) ListAreas(ctx context.Context, r *p.Empty) (*p.ListAreasResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out, e := c.AutomationServiceServer.ListAreas(ctx, r)
	if e != nil {
		return nil, e
	}
	for _, a := range out.Items {
		if e = c.translate(true, &a.Id); e != nil {
			return nil, e
		}
	}
	return out, nil
}
func (c *connector) ListLines(ctx context.Context, r *p.Empty) (*p.ListLinesResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out, e := c.AutomationServiceServer.ListLines(ctx, r)
	if e != nil {
		return nil, e
	}
	for _, a := range out.Items {
		if e = c.translate(true, &a.Id, &a.AreaId); e != nil {
			return nil, e
		}
	}
	return out, nil
}
func (c *connector) ListPackages(ctx context.Context, r *p.ListPackagesRequest) (*p.ListPackagesResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	q := proto.Clone(r).(*p.ListPackagesRequest)
	if e := c.translate(false, &q.LineId); e != nil {
		return nil, e
	}
	return c.AutomationServiceServer.ListPackages(ctx, q)
}
func (c *connector) ListImages(ctx context.Context, r *p.ListImagesRequest) (*p.ListImagesResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	q := proto.Clone(r).(*p.ListImagesRequest)
	if e := c.translate(false, &q.LineId); e != nil {
		return nil, e
	}
	out, e := c.AutomationServiceServer.ListImages(ctx, q)
	if e != nil {
		return nil, e
	}
	for _, img := range out.Items {
		if e = c.translate(true, &img.Id); e != nil {
			return nil, e
		}
	}
	return out, nil
}
func (c *connector) CreateInstance(ctx context.Context, r *p.CreateInstanceRequest) (*p.CreateInstanceResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	q := proto.Clone(r).(*p.CreateInstanceRequest)
	if e := c.translate(false, &q.LineId, &q.ImageId); e != nil {
		return nil, e
	}
	return c.AutomationServiceServer.CreateInstance(ctx, q)
}
func (c *connector) Rebuild(ctx context.Context, r *p.RebuildRequest) (*p.OperationResult, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	q := proto.Clone(r).(*p.RebuildRequest)
	if e := c.translate(false, &q.ImageId); e != nil {
		return nil, e
	}
	return c.AutomationServiceServer.Rebuild(ctx, q)
}
