package main

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math"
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
	mu              sync.Mutex
	token           string
	cart            chan struct{}
	checkoutBlocked bool // protected by cart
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
// A session refresh may replay a read. A write may already have taken effect.
func financeRead(path string, data fields) bool {
	switch path {
	case "/cart/credit", "/cart/get_shop_data", "/get_invoices", "/get_invoices_detail", "/api/product/prodetail", "/user_info", "/cart/all", "/cart/prolist", "/cart/get_product_config", "/host/header", "/host/list", "/dcim/refresh_power_status":
		return true
	case "/cart/get_total", "/zjmf_api/provision/custom/content":
		return true
	case "/provision/default":
		return data["func"] == "status"
	default:
		return false
	}
}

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
		if status == 404 && (path == "/api/product/prodetail" || path == "/cart/get_product_config") {
			return nil, errCatalogEndpoint
		}
		if (status == 405 || status == 401) && i == 0 {
			c.session.mu.Lock()
			if c.session.token == token {
				c.session.token = ""
			}
			c.session.mu.Unlock()
			if !financeRead(path, data) {
				return nil, fmt.Errorf("魔方财务 %s 鉴权失效，结果未知，请核对上游", path)
			}
			continue
		}
		if status != 200 && !(status == 1001 && (path == "/apply_credit" || path == "/cart/settle" || path == "/host/renew" || strings.HasPrefix(path, "/upgrade/checkout_") || strings.HasSuffix(path, "/actions/upgradeconfig/checkout"))) {
			return nil, fmt.Errorf("魔方财务 %s 请求失败 (status %d)", path, status)
		}
		return r, nil
	}
	return nil, fmt.Errorf("魔方财务鉴权失败")
}
func (c *Client) financeRequest(ctx context.Context, path string, data fields, token string) (fields, error) {
	form := url.Values{}
	encodeForm(form, "", data)
	if path == "/zjmf_api/provision/custom/content" {
		form.Set("now_jwt", token)
	}
	method, target, body := "POST", c.buildURL(path, nil), form.Encode()
	switch path {
	case "/cart/credit", "/cart/get_shop_data", "/get_invoices", "/get_invoices_detail", "/api/product/prodetail", "/user_info", "/cart/all", "/cart/prolist", "/cart/get_product_config", "/host/header", "/host/list":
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
	if (path == "/api/product/prodetail" || path == "/cart/get_product_config") && (resp.StatusCode == 404 || resp.StatusCode == 405) {
		return nil, errCatalogEndpoint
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
	// Groups and products share the products key. Only leaves are orderable.
	seen := map[int64]string{}
	byPID := map[int64]shared.AutomationLine{}
	var walk func([]any, string, int64, int) error
	walk = func(rows []any, path string, groupID int64, depth int) error {
		if depth > 32 {
			return fmt.Errorf("商品目录层级异常")
		}
		for _, row := range rows {
			entry := toMap(row)
			name := strings.TrimSpace(toString(entry["name"]))
			if children, ok := entry["products"].([]any); ok {
				label := strings.Trim(strings.Join([]string{path, name}, " / "), " /")
				if err := walk(children, label, toInt64(first(entry, "id", "gid")), depth+1); err != nil {
					return err
				}
				continue
			}
			pid := toInt64(first(entry, "id", "pid"))
			if pid <= 0 || c.productID > 0 && c.productID != pid {
				continue
			}
			area := groupID
			label := path
			if label == "" {
				label = "未分组"
			}
			if area <= 0 {
				// Keep the legacy ungrouped ID. Distinguish named paths without IDs
				// inside a namespace's ten-digit range and check for collisions below.
				area = 2147483647
				if path != "" {
					area = 5000000000 + int64(crc32.ChecksumIEEE([]byte(path)))
				}
			}
			if old, found := seen[area]; found && old != label {
				return fmt.Errorf("上游分组编号 %d 指向多个目录", area)
			}
			if name == "" {
				name = fmt.Sprintf("商品 %d", pid)
			}
			line := shared.AutomationLine{ID: pid, Name: name, AreaID: area, State: 1}
			if old, found := byPID[pid]; found {
				if old.AreaID != area || old.Name != name {
					return fmt.Errorf("商品编号 %d 的分组或名称冲突", pid)
				}
				continue
			}
			if _, found := seen[area]; !found {
				areas = append(areas, shared.AutomationArea{ID: area, Name: label, State: 1})
				seen[area] = label
			}
			lines = append(lines, line)
			byPID[pid] = line
		}
		return nil
	}
	if err := walk(toSlice(payload(r)["products"]), "", 0, 0); err != nil {
		return nil, nil, err
	}
	if len(lines) == 0 {
		return nil, nil, fmt.Errorf("没有可同步商品，请核对上游分组及 product_id")
	}
	// Enrich only labels. Never import a product solely from /cart/prolist.
	if c.profile == "module_v1" {
		if extra, err := c.financeCall(ctx, "/cart/prolist", nil); err == nil {
			parents := catalogParents(payload(extra))
			byGroup := map[int64]string{}
			for _, line := range lines {
				parent := parents[[2]int64{line.AreaID, line.ID}]
				if old, found := byGroup[line.AreaID]; found && old != parent {
					parent = ""
				}
				byGroup[line.AreaID] = parent
			}
			for i, g := range areas {
				if parent := byGroup[g.ID]; parent != "" && !strings.Contains(g.Name, " / ") {
					areas[i].Name = parent + " / " + g.Name
				}
			}
		}
	}
	return areas, lines, nil
}
func options(d fields) []fields {
	var out []fields
	for _, g := range toSlice(d["config_groups"]) {
		for _, item := range toSlice(toMap(g)["options"]) {
			opt := toMap(item)
			if toInt64(opt["hidden"]) == 0 && opt["hidden"] != true {
				out = append(out, opt)
			}
		}
	}
	return out
}
func financeImages(d fields) ([]shared.AutomationImage, map[int64]string) {
	var out []shared.AutomationImage
	var keys map[int64]string
	for _, opt := range options(d) {
		if toInt64(opt["option_type"]) != 5 {
			continue
		}
		if keys == nil {
			keys = make(map[int64]string)
		}
		key := toString(opt["id"])
		for _, raw := range toSlice(opt["sub"]) {
			m := toMap(raw)
			id := toInt64(m["id"])
			if id <= 0 || toInt64(m["hidden"]) != 0 || m["hidden"] == true {
				continue
			}
			if _, ok := keys[id]; ok {
				keys[id] = ""
				continue
			}
			keys[id] = key
			name := toString(first(m, "option_name", "name"))
			if _, label, ok := strings.Cut(name, "|"); ok && label != "" {
				name = label
			}
			if _, label, ok := strings.Cut(name, "^"); ok && label != "" {
				name = label
			}
			typ := "linux"
			if strings.Contains(strings.ToLower(name), "windows") {
				typ = "windows"
			}
			out = append(out, shared.AutomationImage{ImageID: id, Name: name, Type: typ})
		}
	}
	return out, keys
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
	price := toString(financePricing(d)["monthly"])
	if n, e := strconv.ParseFloat(price, 64); e != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) || n >= math.MaxInt64/100 {
		return nil, fmt.Errorf("商品 %d 缺少可用月付价格", pid)
	}
	product := shared.AutomationProduct{ID: pid, Name: toString(p["name"]), Price: toCents(price), CPU: parseIntFromSpec(p, []string{"cpu", "cores"}), MemoryGB: parseIntFromSpec(p, []string{"memory_gb", "memory", "ram"}), DiskGB: parseIntFromSpec(p, []string{"disk_gb", "disk"}), Bandwidth: parseIntFromSpec(p, []string{"bandwidth", "bw"}), CapacityRemaining: stock(p)}
	for _, opt := range options(d) {
		if resourceKey(opt) == "data_disk_size" {
			continue
		}
		if toString(p["type"]) == "dcimcloud" {
			if choices := visibleChoices(opt); len(choices) == 1 {
				n := choiceUnits(opt, choices[0])
				switch resourceKey(opt) {
				case "cpu":
					if product.CPU == 0 {
						product.CPU = n
					}
				case "memory":
					if product.MemoryGB == 0 {
						product.MemoryGB = n
					}
				case "bw":
					if product.Bandwidth == 0 {
						product.Bandwidth = n
					}
				case "system_disk_size":
					if product.DiskGB == 0 {
						product.DiskGB = n
					}
				}
			}
		}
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
	if product.DiskGB == 0 {
		product.DiskGB = includedDiskGB(p)
	}
	return []shared.AutomationProduct{product}, nil
}

// Only for settlement and credit responses. The legacy /check_order endpoint
// uses 1001 for an unpaid invoice and must never be passed to this function.
func paymentState(r fields, invoice string) (paid, conflict bool) {
	paid = toString(r["status"]) == "1001"
	unpaid, markedPaid := false, false
	nodes := []fields{r, toMap(r["data"])}
	for _, part := range nodes {
		for _, key := range []string{"invoice", "invoices"} {
			node := part[key]
			if node == nil {
				continue
			}
			if rows, ok := node.([]any); ok {
				if len(rows) != 1 {
					return false, true
				}
				node = rows[0]
			}
			switch v := node.(type) {
			case fields:
				nodes = append(nodes, v)
			case string:
				nodes = append(nodes, fields{"status": v})
			default:
				return false, true
			}
		}
	}
	for index, node := range nodes {
		// id on the outer envelope may identify an order or a host.
		keys := []string{"invoiceid", "invoice_id"}
		if index >= 2 {
			keys = append(keys, "id")
		}
		for _, key := range keys {
			if id := toString(node[key]); id != "" {
				if invoice != "" && id != invoice {
					return false, true
				}
				invoice = id
			}
		}
		switch toString(node["paid"]) {
		case "true", "1":
			paid = true
		case "false", "0":
			unpaid = true
		case "":
		default:
			return false, true
		}
		switch strings.ToLower(toString(node["status"])) {
		case "paid":
			markedPaid = true
		case "unpaid":
			unpaid = true
		case "failed", "canceled", "cancelled", "refunded":
			return false, true
		case "":
		default:
			if index >= 2 {
				return false, true
			}
		}
	}
	if markedPaid {
		if !paid && invoice == "" {
			return false, true
		}
		paid = true
	}
	return paid, paid && unpaid
}

func (c *Client) pay(ctx context.Context, order fields, allowZero bool) (fields, error) {
	d := payload(order)
	if ambiguousHosts(d) {
		return nil, fmt.Errorf("结算结果未知，返回多个主机编号")
	}
	invoice := first(d, "invoiceid", "invoice_id")
	settled, conflict := paymentState(order, toString(invoice))
	if conflict {
		return nil, fmt.Errorf("结算返回的付款状态不一致，结果未知，请核查上游")
	}
	if settled {
		return d, nil
	}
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
	settled, conflict = paymentState(r, strconv.FormatInt(id, 10))
	if ambiguousHosts(paid) || !settled || conflict {
		return nil, fmt.Errorf("账单 %d 支付结果未知，请核查上游", id)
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
	if pid <= 0 || c.productID > 0 && c.productID != pid {
		return result, fmt.Errorf("商品编号不匹配")
	}
	select {
	case c.session.cart <- struct{}{}:
		defer func() { <-c.session.cart }()
	case <-ctx.Done():
		return result, ctx.Err()
	}
	jar, _ := cookiejar.New(nil)
	c.http.Jar = jar
	module := c.profile == "module" || c.profile == "module_v1"
	guarded := c.maxOrderCents > 0
	if guarded && c.session.checkoutBlocked {
		return result, fmt.Errorf("上次上游新购结果未确认，请核对上游账单后再重新加载配置")
	}
	if module && !guarded {
		if err := c.clearCart(ctx); err != nil {
			return result, err
		}
	}
	d, e := c.financeConfig(ctx, pid)
	if e != nil {
		return result, e
	}
	if stock(toMap(d["products"])) == 0 {
		return result, fmt.Errorf("商品已售罄")
	}
	config, e := c.purchaseOptions(d, req)
	if e != nil {
		return result, e
	}
	images, keys := financeImages(d)
	if keys != nil {
		matched := false
		selected := req.ImageID
		for _, img := range images {
			if selected == img.ImageID || selected == 0 && strings.EqualFold(req.OS, img.Name) {
				if matched {
					return result, fmt.Errorf("镜像不唯一")
				}
				matched = true
				req.ImageID = img.ImageID
				key := keys[img.ImageID]
				if key == "" {
					return result, fmt.Errorf("镜像的配置项缺失或不唯一")
				}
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
	var currency int64
	if module {
		currency = toInt64(first(financePricing(d), "currency", "currencyid", "currency_id"))
		if currency <= 0 {
			return result, fmt.Errorf("上游商品缺少可核对的币种编号，未提交购买")
		}
	} else {
		user, err := c.financeCall(ctx, "/user_info", nil)
		if err != nil {
			return result, err
		}
		currency = toInt64(toMap(payload(user)["currency"])["id"])
		if currency <= 0 {
			return result, fmt.Errorf("未获取上游账户币种，未提交购买")
		}
		if err := c.clearCart(ctx); err != nil {
			return result, err
		}
	}
	add := fields{"pid": pid, "configoption": config, "billingcycle": cycle, "customfield": renderTemplateMap(c.customFieldTmpl, req), "qty": 1, "host": req.HostName, "password": req.SysPwd, "currencyid": currency, "checkout": 0}
	if req.ImageID > 0 {
		add["os"] = fields{"id": req.ImageID}
	} else if c.osTmpl != nil {
		add["os"] = renderTemplateMap(c.osTmpl, req)
	}
	var quote, receiptHost int64
	if guarded {
		quote, e = c.checkQuote(ctx, add, toString(toMap(d["products"])["name"]))
		if e != nil {
			return result, e
		}
		if e = c.checkEmptyCart(ctx); e != nil {
			return result, e
		}
		c.session.checkoutBlocked = true
	}
	added, e := c.financeCall(ctx, "/cart/add_to_shop", add)
	if e != nil {
		if guarded {
			return result, c.uncertainCheckout(ctx, e)
		}
		return result, e
	}
	pos := first(payload(added), "i", "position")
	if pos == nil {
		pos = added["data"]
	}
	if guarded {
		if e = c.verifyCart(ctx, pos, cycle); e != nil {
			return result, e
		}
		pos = 0
	}
	settle := fields{"pos": []any{toInt64(pos)}, "checkout": 1}
	if !module {
		add["configoptions"] = config
		settle["cart_data"] = add
	}
	order, e := c.financeCall(ctx, "/cart/settle", settle)
	if e != nil {
		return result, c.uncertainCheckout(ctx, e)
	}
	if guarded {
		receiptHost, e = c.checkInvoice(ctx, order, quote, currency)
		if e != nil {
			return result, fmt.Errorf("账单未通过核验，已停止余额支付: %w", e)
		}
	}
	paid, e := c.pay(ctx, order, false)
	if e != nil {
		return result, c.uncertainCheckout(ctx, e)
	}
	result.HostID = financeHostID(paid)
	if guarded {
		if result.HostID > 0 && result.HostID != receiptHost {
			return shared.AutomationCreateHostResult{}, fmt.Errorf("支付结果与账单主机不符，禁止重试")
		}
		result.HostID = receiptHost
		c.session.checkoutBlocked = false
		return result, nil
	}
	if module {
		// Never return a host belonging to a different receipt. On delayed
		// visibility let the worker reconcile by invoice without reordering.
		if result.HostID > 0 {
			h, check := c.hostHeader(ctx, result.HostID)
			if remotePID := toInt64(first(h, "product_id", "productid", "pid")); remotePID > 0 && remotePID != pid {
				return shared.AutomationCreateHostResult{}, fmt.Errorf("付款后上游主机商品不匹配，结果未知，请核对账单")
			}
			if check != nil {
				result.HostID = 0
			}
		}
		// Cleanup is best effort after a confirmed payment. A failed cleanup
		// cannot turn an accepted order into a retryable purchase.
		_ = c.clearCart(ctx)
	}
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
	return c.financeHostDetails(ctx, id, false)
}
func (c *Client) financeHostDetails(ctx context.Context, id int64, includeDisk bool) (shared.AutomationHostInfo, error) {
	var info shared.AutomationHostInfo
	h, e := c.hostHeader(ctx, id)
	if e != nil {
		return info, e
	}
	info = shared.AutomationHostInfo{HostID: id, HostName: toString(h["domain"]), RemoteIP: financeAddress(h), OSPassword: toString(h["password"]), State: statusToState(toString(first(h, "domainstatus", "status"))), CPU: int(toInt64(h["cpu"])), MemoryGB: int(toInt64(first(h, "memory_gb", "memory"))), DiskGB: int(toInt64(first(h, "disk_gb", "disk"))), Bandwidth: int(toInt64(first(h, "bandwidth", "bw")))}
	info.UpstreamPanelAvailable = toString(h["upstream_panel_button"]) != ""
	// An Active subscription can still be powered off. Suspension and
	// termination are authoritative even if a stale power reading says on.
	if info.State == 2 {
		info.State = c.financePower(ctx, id)
		if includeDisk && info.DiskGB == 0 && h["type"] == "dcimcloud" && info.HostName != "" && toInt64(h["orderid"]) > 0 && toInt64(h["productid"]) > 0 {
			// 3.7.6 exposes the system disk only in /host/list. Do not
			// substitute the data disk or use a different host with the same name.
			rows, err := c.financeHosts(ctx, info.HostName)
			if err == nil {
				for _, row := range rows {
					if toInt64(row["id"]) == id && toString(row["domain"]) == info.HostName && toString(row["orderid"]) == toString(h["orderid"]) && toString(row["pid"]) == toString(h["productid"]) {
						info.DiskGB = systemDiskGB(toString(row["system_disk_size"]))
						break
					}
				}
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
	duration := map[string]int{"monthly": 1, "quarterly": 3, "semiannually": 6, "annually": 12, "biennially": 24, "triennially": 36}[cycle]
	if duration == 0 {
		return fmt.Errorf("无效续费周期")
	}
	order, err := c.financeCall(ctx, "/host/renew", fields{"hostid": id, "billingcycles": cycle, "duration": duration})
	if err != nil {
		return err
	}
	_, err = c.pay(ctx, order, true)
	return err
}
func (c *Client) financeResize(ctx context.Context, req shared.AutomationElasticUpdateRequest) error {
	if c.profile == "module" {
		return fmt.Errorf("通用模块未确认支持配置升级，请核对上游版本")
	}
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
	preview, checkout := "/upgrade/upgrade_config_post", "/upgrade/checkout_config_upgrade"
	data := fields{"hid": req.HostID, "configoption": config}
	submit := data
	if c.profile == "module_v1" {
		preview = fmt.Sprintf("/v1/hosts/%d/actions/upgradeconfig", req.HostID)
		checkout = preview + "/checkout"
		data = fields{"configoption": config}
		submit = nil
	}
	if _, err = c.financeCall(ctx, preview, data); err != nil {
		return err
	}
	order, err := c.financeCall(ctx, checkout, submit)
	if err != nil {
		return err
	}
	_, err = c.pay(ctx, order, true)
	return err
}

// An upstream may issue the service ID after balance payment.
// Poll by invoice only. Never replay checkout or bind by list position.
// 3.5.8 uses search/type, while other compatible sites use keywords/show_type.
// Its max_page may vary with the current page. Verify sum and distinct IDs
// across the complete snapshot before accepting a unique invoice match.
func (c *Client) financeHosts(ctx context.Context, search string) ([]fields, error) {
	const limit = 200
	total := -1
	seen := make(map[int64]bool)
	var hosts []fields
	for page := 1; page <= 100; page++ {
		r, err := c.financeCall(ctx, "/host/list", fields{
			"page": page, "limit": limit, "orderby": "id", "sort": "desc",
			"type": "list", "search": search, "show_type": "list", "keywords": search,
		})
		if err != nil {
			return nil, err
		}
		d := payload(r)
		if d["page"] != nil && toString(d["page"]) != strconv.Itoa(page) {
			return nil, fmt.Errorf("上游主机列表页码不一致")
		}
		if count := first(d, "sum", "total"); count != nil {
			n, err := strconv.Atoi(toString(count))
			if err != nil || n < 0 || total >= 0 && total != n {
				return nil, fmt.Errorf("上游主机总数异常或发生变化，请重新查询")
			}
			total = n
		}
		rows, ok := first(d, "list", "host", "hosts").([]any)
		if !ok {
			return nil, fmt.Errorf("上游主机列表格式异常")
		}
		for _, raw := range rows {
			h := toMap(raw)
			id, err := strconv.ParseInt(toString(first(h, "id", "hostid")), 10, 64)
			if err != nil || id <= 0 || seen[id] {
				return nil, fmt.Errorf("上游主机编号无效或分页重复")
			}
			seen[id] = true
			hosts = append(hosts, h)
		}
		if total >= 0 {
			if len(hosts) == total {
				return hosts, nil
			}
			if len(hosts) > total || len(rows) == 0 {
				return nil, fmt.Errorf("上游主机列表与总数不一致")
			}
		} else {
			size := int(toInt64(d["limit"]))
			if size <= 0 {
				size = limit
			}
			if len(rows) < size {
				return hosts, nil
			}
		}
	}
	return nil, fmt.Errorf("上游主机列表超过分页上限，未确认匹配结果")
}

func (a *automationServer) QueryTask(ctx context.Context, r *pluginv1.QueryTaskRequest) (*pluginv1.OperationResult, error) {
	if r.TaskId == "" {
		return nil, status.Error(codes.Unimplemented, "no task to query")
	}
	kind, raw, _ := strings.Cut(r.TaskId, ":")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || raw != strconv.FormatInt(id, 10) || (kind != "zjmf-invoice" && kind != "zjmf-cancel") {
		return nil, fmt.Errorf("invalid finance task reference")
	}
	c, e := a.core.newClient()
	if e != nil {
		return nil, e
	}
	if !c.finance {
		return nil, fmt.Errorf("task lookup requires zjmf mode")
	}
	if kind == "zjmf-cancel" {
		if r.InstanceId != id {
			return nil, fmt.Errorf("取消任务与主机编号不一致")
		}
		h, err := c.hostHeader(ctx, id)
		if err != nil {
			return nil, err
		}
		result := &pluginv1.OperationResult{Ok: true, TaskId: r.TaskId, TaskStatus: "pending", Action: "delete", HostId: id}
		// A cancellation record, missing host, or invoice status is not proof
		// of deletion. Only the matching subscription can confirm termination.
		switch strings.ToLower(toString(h["domainstatus"])) {
		case "deleted", "terminated":
			result.TaskStatus = "succeeded"
			result.Deleted = true
		}
		return result, nil
	}
	hosts, e := c.listHosts(ctx, nil)
	if e != nil {
		return nil, e
	}
	result := &pluginv1.OperationResult{Ok: true, TaskId: r.TaskId, TaskStatus: "pending", Action: "create_host"}
	for _, h := range hosts {
		if toString(first(h, "invoice_id", "invoiceid")) != raw {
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
