package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// Mutating calls always use exactly one configured dialect. Retrying a command
// against a different route after an ambiguous response can issue it twice.
func (c *Client) moduleAction(ctx context.Context, id int64, action string, extra fields) (fields, error) {
	if id <= 0 {
		return nil, fmt.Errorf("无效主机编号")
	}
	data := fields{"id": id, "is_api": 1}
	for k, v := range extra {
		data[k] = v
	}
	if c.profile == "module" || c.profile == "module_v1" {
		data["func"] = action
		switch action {
		case "vnc":
			data["more"] = 1
		case "reinstall":
			delete(data, "password")
		}
		return c.financeCall(ctx, "/provision/default", data)
	}
	switch action {
	case "status":
		action = "refresh_power_status"
	case "vnc":
		action = "novnc"
	}
	return c.financeCall(ctx, "/dcim/"+action, data)
}

var errCatalogEndpoint = errors.New("上游未提供该商品详情接口")

// Some versions return a keyed collection and others a single product.
// Require a unique matching ID; never substitute the first product.
func productEnvelope(data fields, pid int64) (fields, error) {
	var row fields
	key := strconv.FormatInt(pid, 10)
	if keyed := toMap(data["detail"]); keyed[key] != nil {
		row = toMap(keyed[key])
		if len(row) > 0 && row["id"] == nil && row["pid"] == nil {
			row["id"] = pid
		}
	} else {
		for _, raw := range []any{data["products"], data["product"], data["info"], data} {
			rows := toSlice(raw)
			if rows == nil || len(rows) == 0 {
				rows = []any{raw}
			}
			for _, v := range rows {
				r := toMap(v)
				if toString(first(r, "id", "pid")) != key {
					continue
				}
				if row != nil {
					return nil, fmt.Errorf("上游商品编号重复")
				}
				row = r
			}
			if row != nil {
				break
			}
		}
	}
	if toString(first(row, "id", "pid")) != key {
		return nil, fmt.Errorf("商品详情 ID 不匹配")
	}
	result := fields{"products": row}
	for _, k := range []string{"product_pricings", "config_groups", "customfields", "config_links", "advanced"} {
		result[k] = row[k]
		if result[k] == nil {
			result[k] = data[k]
		}
	}
	return result, nil
}

func (c *Client) financeConfig(ctx context.Context, pid int64) (fields, error) {
	if pid <= 0 || c.productID > 0 && c.productID != pid {
		return nil, fmt.Errorf("invalid upstream product %d", pid)
	}
	modern := c.profile == "module"
	for attempt := 0; attempt < 2; attempt++ {
		path, args := "/cart/get_product_config", fields{"pid": pid}
		if modern {
			path, args = "/api/product/prodetail", fields{"pids": []any{pid}}
		}
		r, err := c.financeCall(ctx, path, args)
		if errors.Is(err, errCatalogEndpoint) && attempt == 0 {
			modern = !modern
			continue
		}
		if err != nil {
			return nil, err
		}
		return productEnvelope(payload(r), pid)
	}
	return nil, errCatalogEndpoint
}

func (c *Client) financePower(ctx context.Context, id int64) int {
	power, err := c.moduleAction(ctx, id, "status", nil)
	if err != nil {
		return 0
	}
	switch strings.ToLower(toString(first(payload(power), "power_status", "status"))) {
	case "on", "power_on", "running", "started", "online":
		return 2
	case "off", "power_off", "shutdown", "stopped", "offline":
		return 3
	case "locked", "suspended", "paused":
		return 10
	}
	// A paid subscription alone does not prove that the VM is running.
	return 0
}

// Choose the same price row for catalog display and purchase.
func financePricing(d fields) fields {
	rows := toSlice(d["product_pricings"])
	for _, row := range rows {
		m := toMap(row)
		if len(rows) == 1 || toInt64(m["is_default"]) == 1 || m["is_default"] == true {
			return m
		}
	}
	for _, row := range rows {
		m := toMap(row)
		if toInt64(first(m, "currency", "currencyid", "currency_id")) == 1 {
			return m
		}
	}
	return nil
}

func (c *Client) clearCart(ctx context.Context) error {
	clear, e := c.financeCall(ctx, "/cart/clear", nil)
	if e != nil {
		return e
	}
	if prev := payload(clear); financeHostID(prev) > 0 || toInt64(first(prev, "invoiceid", "invoice_id")) > 0 {
		return fmt.Errorf("上游已有订单，结果未知，请检查专用账号")
	}
	return nil
}

func (c *Client) hostHeader(ctx context.Context, id int64) (fields, error) {
	if id <= 0 {
		return nil, fmt.Errorf("无效主机编号")
	}
	r, e := c.financeCall(ctx, "/host/header", fields{"host_id": id, "source": "API"})
	if e != nil {
		return nil, e
	}
	h := toMap(first(payload(r), "host_data", "host"))
	// 3.5.8 selects orderid, productid and domain but omits h.id. The
	// controller's dcimid must never substitute for the finance host ID.
	if h["id"] == nil && h["hostid"] == nil && h["host_id"] == nil {
		name := toString(h["domain"])
		pid, order := toString(h["productid"]), toString(h["orderid"])
		if name == "" || toInt64(pid) <= 0 || toInt64(order) <= 0 {
			return nil, fmt.Errorf("缺少主机身份信息")
		}
		rows, err := c.financeHosts(ctx, name)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if toString(row["domain"]) != name || toString(row["orderid"]) != order || toString(first(row, "pid", "productid", "product_id")) != pid {
				continue
			}
			if h["id"] != nil {
				return nil, fmt.Errorf("主机匹配不唯一")
			}
			h["id"] = first(row, "id", "hostid")
		}
	}
	for _, k := range []string{"id", "hostid", "host_id"} {
		if h[k] != nil && toString(h[k]) != strconv.FormatInt(id, 10) {
			return nil, fmt.Errorf("主机编号不匹配")
		}
	}
	if first(h, "id", "hostid", "host_id") == nil {
		return nil, fmt.Errorf("主机编号不匹配")
	}
	dcimCloudDetail(h, payload(r))
	h["upstream_panel_button"] = financePanelButton(payload(r), h)
	return h, nil
}

// Preserve an explicit endpoint, including its port. The host's reported
// login port does not establish that a separate NAT mapping exists.
func financeAddress(h fields) string {
	if endpoint := toString(h["nat_endpoint"]); endpoint != "" {
		return endpoint
	}
	addr := pickRemoteIP(h)
	if addr == "" {
		return ""
	}
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	port, err := strconv.ParseUint(toString(h["port"]), 10, 16)
	if err != nil || port == 0 {
		return addr
	}
	return net.JoinHostPort(strings.Trim(addr, "[]"), strconv.FormatUint(port, 10))
}

// A NAT-only dcimcloud host has no dedicated IP. The public login endpoint
// belongs to dcimcloud.nat_acl, while resource quantities live in config_options.
func dcimCloudDetail(h, data fields) {
	if h["type"] != "dcimcloud" {
		return
	}
	h["nat_acl_supported"] = false
	for _, m := range toSlice(data["module_client_area"]) {
		if toMap(m)["key"] == "nat_acl" {
			h["nat_acl_supported"] = true
		}
	}
	raw := toString(toMap(data["dcimcloud"])["nat_acl"])
	if addr, port, err := net.SplitHostPort(raw); err == nil && net.ParseIP(addr) != nil {
		if n, e := strconv.ParseUint(port, 10, 16); e == nil && n > 0 {
			h["nat_endpoint"] = raw
		}
	}
	for _, item := range toSlice(data["config_options"]) {
		opt := toMap(item)
		key := toString(opt["name_k"])
		s := strings.ToUpper(toString(opt["sub_name"]))
		var suffix string
		switch key {
		case "cpu":
			suffix = "核"
		case "bw":
			suffix = "MBPS"
		case "memory":
			key = "memory_gb"
			suffix = "G"
		case "system_disk_size":
			key = "disk_gb"
			suffix = "G"
		default:
			continue
		}
		if suffix == "G" {
			s = strings.TrimSuffix(s, "B")
		}
		val, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(s, suffix)))
		if err == nil && val > 0 && toInt64(h[key]) == 0 {
			h[key] = val
		}
	}
}

// Sizes can be provided for both operating systems (Lin30G,Win30G).
// Don't infer the installed OS from a display string when the sizes differ.
func systemDiskGB(label string) int {
	var size int
	for _, part := range strings.Split(strings.ToUpper(label), ",") {
		v := strings.TrimSpace(part)
		if strings.HasPrefix(v, "LIN") || strings.HasPrefix(v, "WIN") {
			v = v[3:]
		}
		v = strings.TrimSuffix(v, "B")
		if !strings.HasSuffix(v, "G") {
			return 0
		}
		n, err := strconv.ParseUint(strings.TrimSpace(strings.TrimSuffix(v, "G")), 10, 31)
		if err != nil || n == 0 || size != 0 && size != int(n) {
			return 0
		}
		size = int(n)
	}
	return size
}
