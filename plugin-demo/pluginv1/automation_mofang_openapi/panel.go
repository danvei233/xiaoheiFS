package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// The finance service resolves the upstream hop itself. Only dispatch an
// unambiguous, declared client button. Never execute arbitrary module actions.
func financePanelButton(data, host fields) string {
	if host["domainstatus"] != "Active" {
		return ""
	}
	raw := first(data, "module_button")
	if raw == nil {
		raw = host["module_button"]
	}
	rows := toSlice(raw)
	groups := toMap(raw)
	for _, key := range []string{"control", "console"} {
		rows = append(rows, toSlice(groups[key])...)
	}
	var selected string
	for _, item := range rows {
		b := toMap(item)
		if !strings.EqualFold(toString(b["type"]), "custom") {
			continue
		}
		fn, ok := first(b, "func", "function").(string)
		if !ok || (b["function"] != nil && b["function"] != fn) {
			return ""
		}
		label := strings.ToLower(strings.ReplaceAll(toString(b["name"]), " ", ""))
		if label == "" || strings.Contains(label, "后台") || strings.Contains(label, "管理端") || strings.Contains(label, "admin") || strings.Contains(label, "vnc") {
			continue
		}
		switch strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(fn)) {
		case "login", "loginpanel", "panellogin", "sso", "ssologin", "oneclicklogin", "logincontrolpanel", "controlpanellogin", "clientlogin", "userlogin", "loginclient", "qzlogin", "loginqz", "lightboatlogin", "loginlightboat", "loginvps", "vpslogin", "logincloud", "cloudlogin", "openpanel", "controlpanel", "panel", "managepanel", "loginpanelurl", "getpanelurl":
		default:
			continue
		}
		if !strings.Contains(label, "登录") && !strings.Contains(label, "登陆") && !strings.Contains(label, "面板") && !strings.Contains(label, "login") && !strings.Contains(label, "panel") {
			continue
		}
		if selected != "" {
			return ""
		}
		selected = fn
	}
	return selected
}

func (c *Client) financePanelURL(ctx context.Context, id int64) (string, error) {
	if !c.finance || c.dryRun || id <= 0 {
		return "", errNotSupported
	}
	h, err := c.hostHeader(ctx, id)
	if err != nil {
		return "", err
	}
	fn := toString(h["upstream_panel_button"])
	if fn == "" {
		return "", errNotSupported
	}
	r, err := c.financeCall(ctx, "/provision/button", fields{"id": id, "func": fn})
	if err != nil {
		return "", err
	}
	link := toString(r["url"])
	if nested := toString(toMap(r["data"])["url"]); nested != "" {
		if link != "" && link != nested {
			return "", fmt.Errorf("上游返回多个不同的面板地址")
		}
		link = nested
	}
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(link, "\\\r\n\t ") {
		return "", fmt.Errorf("上游未返回有效的 HTTPS 实例面板地址")
	}
	return link, nil
}
