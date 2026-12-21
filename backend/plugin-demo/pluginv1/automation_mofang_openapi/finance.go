package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pluginv1 "xiaoheiplay/plugin/v1"

	shared "xiaoheiplay/internal/app/shared"
)

type fields = map[string]any

type session struct {
	mu    sync.Mutex
	token string
	cart  chan struct{}
}

func newSession() *session { return &session{cart: make(chan struct{}, 1)} }

func encodeForm(v url.Values, key string, value any) {
	switch t := value.(type) {
	case fields:
		for k, item := range t {
			n := k
			if key != "" {
				n = key + "[" + k + "]"
			}
			encodeForm(v, n, item)
		}
	case []any:
		for i, item := range t {
			encodeForm(v, fmt.Sprintf("%s[%d]", key, i), item)
		}
	case nil:
	default:
		v.Set(key, fmt.Sprint(t))
	}
}

// The legacy finance API uses a form-encoded PHP array protocol, not JSON.
// Only an explicit expired-token response allows replay of a write.
func (c *Client) financeCall(ctx context.Context, path string, data fields) (fields, error) {
	for i := 0; i < 2; i++ {
		token, err := c.ensureToken(ctx)
		if err != nil {
			return nil, err
		}
		r, err := c.financeRequest(ctx, path, data, token)
		if err != nil {
			return nil, err
		}
		status := toInt64(r["status"])
		if status == 405 && i == 0 {
			c.session.mu.Lock()
			if c.session.token == token {
				c.session.token = ""
			}
			c.session.mu.Unlock()
			continue
		}
		if status != 200 && !(status == 1001 && (path == "/apply_credit" || path == "/cart/settle" || path == "/host/renew" || strings.HasPrefix(path, "/upgrade/checkout_"))) {
			return nil, fmt.Errorf("魔方财务 %s 请求失败 (status %d)", path, status)
		}
		return r, nil
	}
	return nil, fmt.Errorf("魔方财务鉴权失败")
}
func (c *Client) financeRequest(ctx context.Context, path string, data fields, token string) (fields, error) {
	form := url.Values{}
	encodeForm(form, "", data)
	method, target, body := "POST", c.buildURL(path, nil), form.Encode()
	switch path {
	case "/user_info", "/cart/all", "/cart/get_product_config", "/host/header", "/host/list":
		method = "GET"
		if body != "" {
			target += "?" + body
		}
		body = ""
	}
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "application/json")
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s 结果未知: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized && token != "" {
		return fields{"status": 405}, nil
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s 结果未知: HTTP %d", path, resp.StatusCode)
	}
	var result fields
	dec := json.NewDecoder(io.LimitReader(resp.Body, 16<<20))
	dec.UseNumber()
	if err = dec.Decode(&result); err != nil || result["status"] == nil {
		return nil, fmt.Errorf("%s 结果未知: invalid response", path)
	}
	return result, nil
}
func first(m fields, keys ...string) any {
	for _, k := range keys {
		if v := m[k]; v != nil && toString(v) != "" {
			return v
		}
	}
	return nil
}
func payload(r fields) fields {
	data := toMap(r["data"])
	for _, k := range []string{"invoiceid", "invoice_id", "hostid", "host_id", "hostids", "i", "position"} {
		if data[k] == nil && r[k] != nil {
			data[k] = r[k]
		}
	}
	return data
}
func ambiguousHosts(d fields) bool {
	for _, k := range []string{"hostid", "host_id", "hostids"} {
		if ids, ok := d[k].([]any); ok && len(ids) > 1 {
			return true
		}
	}
	return false
}
func financeHostID(d fields) int64 {
	id := first(d, "hostid", "host_id", "hostids")
	if arr, ok := id.([]any); ok {
		if len(arr) != 1 {
			return 0
		}
		id = arr[0]
	}
	n, _ := strconv.ParseInt(toString(id), 10, 64)
	return n
}

func (c *Client) financeCatalog(ctx context.Context) ([]shared.AutomationArea, []shared.AutomationLine, error) {
	r, e := c.financeCall(ctx, "/cart/all", nil)
	if e != nil {
		return nil, nil, e
	}
	var areas []shared.AutomationArea
	var lines []shared.AutomationLine
	seen := map[int64]bool{}
	for _, item := range toSlice(payload(r)["products"]) {
		group := toMap(item)
		area := toInt64(group["id"])
		if area <= 0 {
			area = 2147483647
		}
		if !seen[area] {
			areas = append(areas, shared.AutomationArea{ID: area, Name: toString(group["name"]), State: 1})
			seen[area] = true
		}
		for _, raw := range toSlice(group["products"]) {
			p := toMap(raw)
			pid := toInt64(first(p, "id", "pid"))
			if pid <= 0 || c.productID > 0 && c.productID != pid {
				continue
			}
			lines = append(lines, shared.AutomationLine{ID: pid, Name: toString(p["name"]), AreaID: area, State: 1})
		}
	}
	if len(lines) == 0 {
		return nil, nil, fmt.Errorf("没有可同步商品，请核对上游分组及 product_id")
	}
	return areas, lines, nil
}
func (c *Client) financeConfig(ctx context.Context, pid int64) (fields, error) {
	if pid <= 0 || c.productID > 0 && c.productID != pid {
		return nil, fmt.Errorf("invalid upstream product %d", pid)
	}
	r, e := c.financeCall(ctx, "/cart/get_product_config", fields{"pid": pid})
	if e != nil {
		return nil, e
	}
	d := payload(r)
	p := toMap(d["products"])
	if toInt64(first(p, "id", "pid")) != pid {
		return nil, fmt.Errorf("商品详情 ID 不匹配")
	}
	return d, nil
}

func options(d fields) []fields {
	var out []fields
	for _, g := range toSlice(d["config_groups"]) {
		for _, item := range toSlice(toMap(g)["options"]) {
			opt := toMap(item)
			if toInt64(opt["hidden"]) == 0 {
				out = append(out, opt)
			}
		}
	}
	return out
}
func financeImages(d fields) ([]shared.AutomationImage, string) {
	var out []shared.AutomationImage
	var key string
	for _, opt := range options(d) {
		if toInt64(opt["option_type"]) != 5 {
			continue
		}
		key = toString(opt["id"])
		for _, raw := range toSlice(opt["sub"]) {
			m := toMap(raw)
			id := toInt64(m["id"])
			if id <= 0 || toInt64(m["hidden"]) != 0 {
				continue
			}
			name := toString(first(m, "option_name", "name"))
			if _, label, ok := strings.Cut(name, "|"); ok && label != "" {
				name = label
			}
			typ := "linux"
			if strings.Contains(strings.ToLower(name), "windows") {
				typ = "windows"
			}
			out = append(out, shared.AutomationImage{ImageID: id, Name: name, Type: typ})
		}
	}
	return out, key
}
func stock(p fields) int {
	if toInt64(p["stock_control"]) == 1 || p["stock_control"] == true {
		return max(0, int(toInt64(p["qty"])))
	}
	return -1
}
func (c *Client) financeProduct(ctx context.Context, pid int64) ([]shared.AutomationProduct, error) {
	d, err := c.financeConfig(ctx, pid)
	if err != nil {
		return nil, err
	}
	p := toMap(d["products"])
	pricing := toSlice(d["product_pricings"])
	var price string
	for _, v := range pricing {
		m := toMap(v)
		if len(pricing) == 1 || toString(m["currency"]) == "1" || toInt64(m["is_default"]) == 1 {
			price = toString(m["monthly"])
			break
		}
	}
	if n, e := strconv.ParseFloat(price, 64); e != nil || n < 0 {
		return nil, fmt.Errorf("商品 %d 缺少可用月付价格", pid)
	}
	product := shared.AutomationProduct{ID: pid, Name: toString(p["name"]), Price: toCents(price), CPU: parseIntFromSpec(p, []string{"cpu", "cores"}), MemoryGB: parseIntFromSpec(p, []string{"memory_gb", "memory", "ram"}), DiskGB: parseIntFromSpec(p, []string{"disk_gb", "disk"}), Bandwidth: parseIntFromSpec(p, []string{"bandwidth", "bw"}), CapacityRemaining: stock(p)}
	for _, opt := range options(d) {
		n := int(toInt64(opt["qty_minimum"]))
		if n <= 0 {
			continue
		}
		switch toInt64(opt["option_type"]) {
		case 4:
			// The compatibility API uses type 4 for any numeric range.
			// Prefer the operator's explicit template over a guessed unit or resource.
			switch toString(toMap(c.configOptionTmpl)[toString(opt["id"])]) {
			case "{{cpu}}":
				if product.CPU == 0 {
					product.CPU = n
				}
			case "{{memory_gb}}":
				if product.MemoryGB == 0 {
					product.MemoryGB = n
				}
			case "{{disk_gb}}":
				if product.DiskGB == 0 {
					product.DiskGB = n
				}
			case "{{bandwidth}}":
				if product.Bandwidth == 0 {
					product.Bandwidth = n
				}
			}
		case 6, 7, 16:
			if product.CPU == 0 {
				product.CPU = n
			}
		case 8, 9, 17:
			if product.MemoryGB == 0 {
				if strings.EqualFold(toString(opt["unit"]), "MB") {
					n /= 1024
				}
				product.MemoryGB = n
			}
		case 10, 11, 18:
			if product.Bandwidth == 0 {
				product.Bandwidth = n
			}
		case 13, 14, 19:
			if product.DiskGB == 0 {
				product.DiskGB = n
			}
		}
	}
	return []shared.AutomationProduct{product}, nil
}
func (c *Client) pay(ctx context.Context, order fields, allowZero bool) (fields, error) {
	d := payload(order)
	if ambiguousHosts(d) {
		return nil, fmt.Errorf("结算结果未知，返回多个主机编号")
	}
	if toInt64(order["status"]) == 1001 {
		return d, nil
	}
	invoice := first(d, "invoiceid", "invoice_id")
	if invoice != nil && toString(invoice) == "0" && allowZero {
		return d, nil
	}
	id, err := strconv.ParseInt(toString(invoice), 10, 64)
	if err != nil || id <= 0 {
		return nil, fmt.Errorf("结算结果未知，请核对上游账单")
	}
	r, err := c.financeCall(ctx, "/apply_credit", fields{"invoiceid": id, "use_credit": 1, "enough": 1})
	if err != nil {
		return nil, fmt.Errorf("账单 %d 支付未确认成功: %w", id, err)
	}
	paid := payload(r)
	if ambiguousHosts(paid) || (toInt64(r["status"]) != 1001 && toInt64(paid["paid"]) != 1 && paid["paid"] != true) {
		return nil, fmt.Errorf("账单 %d 支付结果未知，请核查上游", id)
	}
	if other := toInt64(first(paid, "invoiceid", "invoice_id")); other > 0 && other != id {
		return nil, fmt.Errorf("支付结果未知，账单不一致")
	}
	if financeHostID(paid) > 0 {
		if h := financeHostID(d); h > 0 && h != financeHostID(paid) {
			return nil, fmt.Errorf("支付结果未知，主机编号不一致")
		}
		return paid, nil
	}
	return d, nil
}

func (c *Client) financeCreate(ctx context.Context, req shared.AutomationCreateHostRequest) (shared.AutomationCreateHostResult, error) {
	var result shared.AutomationCreateHostResult
	pid := req.PackageID
	if pid <= 0 {
		pid = req.LineID
	}
	if pid <= 0 {
		pid = c.productID
	}
	if req.LineID > 0 && req.LineID != pid {
		return result, fmt.Errorf("商品与线路不匹配")
	}
	d, e := c.financeConfig(ctx, pid)
	if e != nil {
		return result, e
	}
	if stock(toMap(d["products"])) == 0 {
		return result, fmt.Errorf("商品已售罄")
	}
	config := renderTemplateMap(c.configOptionTmpl, req)
	for _, opt := range options(d) {
		id := toString(opt["id"])
		if toInt64(opt["option_type"]) != 4 {
			continue
		}
		value, present := config[id]
		if !present {
			continue
		}
		n := toInt64(value)
		minQty, maxQty, step := toInt64(opt["qty_minimum"]), toInt64(opt["qty_maximum"]), toInt64(opt["qty_stage"])
		if n < minQty || maxQty > 0 && n > maxQty || step > 1 && (n-minQty)%step != 0 {
			return result, fmt.Errorf("配置项 %s 超出上游取值范围", id)
		}
	}
	images, key := financeImages(d)
	if key != "" {
		matched := false
		selected := req.ImageID
		for _, img := range images {
			if selected == img.ImageID || selected == 0 && strings.EqualFold(req.OS, img.Name) {
				if matched {
					return result, fmt.Errorf("镜像不唯一")
				}
				matched = true
				req.ImageID = img.ImageID
				config[key] = img.ImageID
			}
		}
		if !matched {
			return result, fmt.Errorf("所选镜像不属于当前商品")
		}
	}
	cycle, e := c.cycle(time.Now(), req.ExpireTime)
	if e != nil {
		return result, e
	}
	select {
	case c.session.cart <- struct{}{}:
		defer func() { <-c.session.cart }()
	case <-ctx.Done():
		return result, ctx.Err()
	}
	jar, _ := cookiejar.New(nil)
	c.http.Jar = jar
	user, e := c.financeCall(ctx, "/user_info", nil)
	if e != nil {
		return result, e
	}
	currency := toInt64(toMap(payload(user)["currency"])["id"])
	if currency == 0 {
		currency = 1
	}
	add := fields{"pid": pid, "configoption": config, "billingcycle": cycle, "customfield": renderTemplateMap(c.customFieldTmpl, req), "qty": 1, "host": req.HostName, "password": req.SysPwd, "currencyid": currency, "checkout": 0}
	if req.ImageID > 0 {
		add["os"] = fields{"id": req.ImageID}
	} else if c.osTmpl != nil {
		add["os"] = renderTemplateMap(c.osTmpl, req)
	}
	clear, e := c.financeCall(ctx, "/cart/clear", nil)
	if e != nil {
		return result, e
	}
	if prev := payload(clear); financeHostID(prev) > 0 || toInt64(first(prev, "invoiceid", "invoice_id")) > 0 {
		return result, fmt.Errorf("上游已有订单，结果未知，请检查专用账号")
	}
	added, e := c.financeCall(ctx, "/cart/add_to_shop", add)
	if e != nil {
		return result, e
	}
	pos := first(payload(added), "i", "position")
	if pos == nil {
		pos = added["data"]
	}
	cart := fields{}
	for k, v := range add {
		cart[k] = v
	}
	cart["configoptions"] = config
	order, e := c.financeCall(ctx, "/cart/settle", fields{"pos": []any{toInt64(pos)}, "checkout": 1, "cart_data": cart})
	if e != nil {
		return result, e
	}
	paid, e := c.pay(ctx, order, false)
	if e != nil {
		return result, e
	}
	result.HostID = financeHostID(paid)
	if result.HostID <= 0 {
		c.invoiceID = toInt64(first(payload(order), "invoiceid", "invoice_id"))
		if c.invoiceID <= 0 {
			return result, fmt.Errorf("付款后开通结果未知，未返回主机或账单编号，请核对上游")
		}
	}
	return result, nil
}
func (c *Client) cycle(start, end time.Time) (string, error) {
	if end.IsZero() {
		return c.billingCycle, nil
	}
	months := int(end.Sub(start).Hours()/24/30.4375 + 0.5)
	if months < 1 {
		return "", fmt.Errorf("invalid billing period")
	}
	if months == 1 {
		return "monthly", nil
	}
	cycle := map[int]string{3: "quarterly", 6: "semiannually", 12: "annually", 24: "biennially", 36: "triennially"}[months]
	if cycle == "" {
		return "", fmt.Errorf("魔方不支持 %d 个月的周期", months)
	}
	return cycle, nil
}
func (c *Client) financeHost(ctx context.Context, id int64) (shared.AutomationHostInfo, error) {
	var info shared.AutomationHostInfo
	r, e := c.financeCall(ctx, "/host/header", fields{"host_id": id, "source": "API"})
	if e != nil {
		return info, e
	}
	h := toMap(first(payload(r), "host_data", "host"))
	if id <= 0 || toInt64(first(h, "id", "hostid")) != id {
		return info, fmt.Errorf("主机编号不匹配")
	}
	info = shared.AutomationHostInfo{HostID: id, HostName: toString(h["domain"]), RemoteIP: pickRemoteIP(h), OSPassword: toString(h["password"]), State: statusToState(toString(first(h, "domainstatus", "status"))), CPU: int(toInt64(h["cpu"])), MemoryGB: int(toInt64(first(h, "memory_gb", "memory"))), DiskGB: int(toInt64(first(h, "disk_gb", "disk"))), Bandwidth: int(toInt64(first(h, "bandwidth", "bw")))}
	// An Active subscription can still be powered off. Suspension and
	// termination are authoritative even if a stale power reading says on.
	if info.State == 2 {
		if power, e := c.financeCall(ctx, "/dcim/refresh_power_status", fields{"id": id, "is_api": 1}); e == nil {
			switch strings.ToLower(toString(first(payload(power), "power_status", "status"))) {
			case "off", "power_off", "shutdown", "stopped":
				info.State = 3
			case "task", "installing", "pending", "processing":
				info.State = 0
			}
		}
	}
	if exp := parseTimeFlex(h["nextduedate"]); !exp.IsZero() {
		info.ExpireAt = &exp
	}
	return info, nil
}
func (c *Client) financeRenew(ctx context.Context, id int64, next time.Time) error {
	h, err := c.financeHost(ctx, id)
	if err != nil {
		return err
	}
	if h.ExpireAt == nil {
		return fmt.Errorf("上游未提供到期时间")
	}
	if !next.After(*h.ExpireAt) {
		return nil
	}
	start := *h.ExpireAt
	if now := time.Now(); start.Before(now) {
		start = now
	}
	cycle, err := c.cycle(start, next)
	if err != nil {
		return err
	}
	order, err := c.financeCall(ctx, "/host/renew", fields{"hostid": id, "billingcycles": cycle})
	if err != nil {
		return err
	}
	_, err = c.pay(ctx, order, true)
	return err
}
func (c *Client) financeResize(ctx context.Context, req shared.AutomationElasticUpdateRequest) error {
	h, err := c.financeHost(ctx, req.HostID)
	if err != nil {
		return err
	}
	config, err := c.resizeOptions(req, h)
	if err != nil || len(config) == 0 {
		return err
	}
	select {
	case c.session.cart <- struct{}{}:
		defer func() { <-c.session.cart }()
	case <-ctx.Done():
		return ctx.Err()
	}
	c.http.Jar, _ = cookiejar.New(nil)
	data := fields{"hid": req.HostID, "configoption": config}
	if _, err = c.financeCall(ctx, "/upgrade/upgrade_config_post", data); err != nil {
		return err
	}
	order, err := c.financeCall(ctx, "/upgrade/checkout_config_upgrade", data)
	if err != nil {
		return err
	}
	_, err = c.pay(ctx, order, true)
	return err
}

// An upstream may issue the service ID after balance payment.
// Poll by invoice only. Never replay checkout or bind by list position.
func (a *automationServer) QueryTask(ctx context.Context, r *pluginv1.QueryTaskRequest) (*pluginv1.OperationResult, error) {
	if r.TaskId == "" {
		return nil, status.Error(codes.Unimplemented, "no invoice to query")
	}
	var invoice int64
	if _, e := fmt.Sscanf(r.TaskId, "zjmf-invoice:%d", &invoice); e != nil || invoice <= 0 || r.TaskId != fmt.Sprintf("zjmf-invoice:%d", invoice) {
		return nil, fmt.Errorf("invalid invoice reference")
	}
	c, e := a.core.newClient()
	if e != nil {
		return nil, e
	}
	if !c.finance {
		return nil, fmt.Errorf("invoice lookup requires zjmf mode")
	}
	hosts, e := c.listHosts(ctx, nil)
	if e != nil {
		return nil, e
	}
	result := &pluginv1.OperationResult{Ok: true, TaskId: r.TaskId, TaskStatus: "pending", Action: "create_host"}
	for _, h := range hosts {
		if toInt64(first(h, "invoice_id", "invoiceid")) != invoice {
			continue
		}
		id := toInt64(first(h, "id", "hostid"))
		if id <= 0 || result.HostId != 0 && result.HostId != id || r.InstanceId > 0 && r.InstanceId != id {
			return nil, fmt.Errorf("发票对应的上游主机不唯一或不一致")
		}
		result.HostId = id
		result.TaskStatus = "succeeded"
	}
	return result, nil
}

func (c *Client) resizeOptions(req shared.AutomationElasticUpdateRequest, h shared.AutomationHostInfo) (fields, error) {
	if req.PortNum != nil && *req.PortNum > 0 {
		return nil, fmt.Errorf("魔方财务不支持调整端口配额")
	}
	options := fields{}
	for _, item := range []struct {
		key     string
		current int
		target  *int
	}{
		{"{{cpu}}", h.CPU, req.CPU}, {"{{memory_gb}}", h.MemoryGB, req.MemoryGB}, {"{{disk_gb}}", h.DiskGB, req.DiskGB}, {"{{bandwidth}}", h.Bandwidth, req.Bandwidth},
	} {
		if item.target == nil || item.current == *item.target {
			continue
		}
		if *item.target <= 0 || item.current <= 0 {
			return nil, fmt.Errorf("缺少当前配置或目标规格 %s，无法核实升降配", item.key)
		}
		matched := false
		for k, v := range toMap(c.configOptionTmpl) {
			if toString(v) == item.key && toInt64(k) > 0 {
				options[k] = *item.target
				matched = true
			}
		}
		if !matched {
			return nil, fmt.Errorf("请先配置 configoption_template 中的 %s", item.key)
		}
	}
	return options, nil
}
