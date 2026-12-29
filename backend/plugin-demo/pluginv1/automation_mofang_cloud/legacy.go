package main

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	p "xiaoheiplay/plugin/v1"
)

func (c *client) mappings(ctx context.Context, id int64) (*p.ListPortMappingsResponse, string, error) {
	if c.cfg.Mode != "legacy" {
		return nil, "", fmt.Errorf("只有旧版魔方云支持 NAT 端口管理")
	}
	m, e := c.host(ctx, "GET", id, "/nat_acl", object{"per_page": 1000})
	if e != nil {
		return nil, "", e
	}
	rows, ok := m["data"].([]any)
	if !ok {
		return nil, "", fmt.Errorf("魔方云端口列表格式异常")
	}
	out := &p.ListPortMappingsResponse{}
	for _, raw := range rows {
		row, _ := raw.(object)
		if number(row, "id") <= 0 {
			continue
		}
		var protocol string
		switch number(row, "protocol") {
		case 1:
			protocol = "tcp"
		case 2:
			protocol = "udp"
		case 3:
			protocol = "tcp+udp"
		}
		out.Items = append(out.Items, &p.AutomationPortMapping{Id: number(row, "id"), Name: field(row, "name"), Protocol: protocol, Sport: field(row, "ext_port"), Dport: number(row, "int_port")})
	}
	return out, field(m, "nat_host_ip"), nil
}
func (s *server) ListPortMappings(ctx context.Context, r *p.ListPortMappingsRequest) (*p.ListPortMappingsResponse, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	v, _, e := c.mappings(ctx, r.InstanceId)
	return v, e
}
func (s *server) AddPortMapping(ctx context.Context, r *p.AddPortMappingRequest) (*p.OperationResult, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	port := strings.TrimSpace(r.Sport)
	if c.cfg.Mode != "legacy" || r.Dport < 1 || r.Dport > 65535 {
		return nil, fmt.Errorf("需要旧版魔方云和有效内部端口")
	}
	if port != "" {
		if n, e := strconv.ParseUint(port, 10, 16); e != nil || n == 0 {
			return nil, fmt.Errorf("外部端口请留空自动分配或填单个有效端口")
		}
	}
	var protocol int
	switch r.Protocol {
	case "", "tcp":
		protocol = 1
	case "udp":
		protocol = 2
	case "tcp+udp":
		protocol = 3
	default:
		return nil, fmt.Errorf("不支持的 NAT 协议")
	}
	_, e = c.host(ctx, "POST", r.InstanceId, "/nat_acl", object{"name": r.Name, "int_port": r.Dport, "ext_port": port, "protocol": protocol})
	return success(e)
}
func (s *server) DeletePortMapping(ctx context.Context, r *p.DeletePortMappingRequest) (*p.OperationResult, error) {
	c, e := s.client()
	if e != nil {
		return nil, e
	}
	// The controller's delete route is global. Never trust a mapping ID alone.
	rules, _, e := c.mappings(ctx, r.InstanceId)
	if e != nil {
		return nil, e
	}
	for _, v := range rules.Items {
		if v.Id == r.MappingId {
			_, e = c.request(ctx, "DELETE", fmt.Sprintf("/nat_acl/%d", v.Id), nil)
			return success(e)
		}
	}
	return nil, fmt.Errorf("端口规则不属于当前实例")
}
func (s *server) FindPortCandidates(context.Context, *p.FindPortCandidatesRequest) (*p.FindPortCandidatesResponse, error) {
	// The provider chooses a free port on submission.
	return &p.FindPortCandidatesResponse{}, nil
}

func (c *client) legacyDetails(ctx context.Context, h object, info *p.AutomationInstance, inbound *int32) {
	if rows, ok := h["network"].([]any); ok && len(rows) > 0 {
		netif, _ := rows[0].(object)
		if field(h, "out_bw") == "" {
			info.BandwidthMbps = int32(number(netif, "out_bw"))
		}
		if inbound != nil && field(h, "in_bw") == "" && field(netif, "in_bw") != "" {
			*inbound = int32(number(netif, "in_bw"))
		}
		// The native web API reports GB. Other compatible endpoints return MiB.
		if m := number(h, "memory"); m > 0 && m < 1024 {
			info.MemoryGb = int32(m)
		}
	}
	if field(h, "network_type") != "vpc" || info.RemoteIp != "" {
		return
	}
	rules, addr, e := c.mappings(ctx, info.Id)
	if e != nil || net.ParseIP(addr) == nil {
		return
	}
	port := number(h, "port")
	if port <= 0 {
		port = int64(c.cfg.Port)
	}
	for _, v := range rules.Items {
		if v.Dport == port && (v.Protocol == "tcp" || v.Protocol == "tcp+udp" || v.Protocol == "") {
			if n, e := strconv.ParseUint(v.Sport, 10, 16); e == nil && n > 0 {
				info.RemoteIp = net.JoinHostPort(addr, v.Sport)
				return
			}
		}
	}
}

func (c *client) legacyConsole(m object) string {
	if field(m, "token") == "" || field(m, "vnc_pass") == "" || field(m, "path") == "" {
		return ""
	}
	q := url.Values{"token": {field(m, "token")}, "vnc_token": {field(m, "vnc_pass")}, "host_token": {field(m, "password")}, "path": {field(m, "path")}, "lang": {"zh-cn"}, "ip": {field(m, "ip")}}
	return c.cfg.BaseURL + "/v1/novnc?" + q.Encode()
}
