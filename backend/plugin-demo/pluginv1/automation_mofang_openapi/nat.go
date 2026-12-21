package main

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"

	"xiaoheiplay/internal/app/shared"
)

// The dcimcloud module returns the same HTML table as the customer portal.
// Read data only. Never execute scripts or follow URLs supplied by the page.
func parseNATPage(page string) ([]shared.AutomationPortMapping, error) {
	root, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return nil, err
	}
	var mappings []shared.AutomationPortMapping
	seen := map[int64]bool{}
	found := false
	for table := range root.Descendants() {
		if table.Type != html.ElementNode || table.Data != "table" {
			continue
		}
		var headers []string
		for n := range table.Descendants() {
			if n.Data == "th" && n.Type == html.ElementNode {
				headers = append(headers, nodeText(n))
			}
		}
		if len(headers) != 5 || !slices.Equal(headers[:4], []string{"名称", "外部端口", "内部端口", "协议"}) || (headers[4] != "管理" && headers[4] != "操作") {
			continue
		}
		if found {
			return nil, fmt.Errorf("上游返回多个 NAT 表格")
		}
		found = true
		for row := range table.Descendants() {
			if row.Type != html.ElementNode || row.Data != "tr" {
				continue
			}
			var cells []*html.Node
			for n := range row.ChildNodes() {
				if n.Type == html.ElementNode && n.Data == "td" {
					cells = append(cells, n)
				}
			}
			if len(cells) == 0 {
				continue
			}
			if len(cells) != 5 {
				return nil, fmt.Errorf("上游 NAT 行格式异常")
			}
			var id int64
			for n := range cells[4].Descendants() {
				if n.Type != html.ElementNode || n.Data != "button" {
					continue
				}
				var class, key string
				for _, attr := range n.Attr {
					switch attr.Key {
					case "data-id":
						key = attr.Val
					case "class":
						class = attr.Val
					}
				}
				if !slices.Contains(strings.Fields(class), "deleteNAT") {
					continue
				}
				if id != 0 {
					return nil, fmt.Errorf("NAT 行包含多个操作编号")
				}
				id, err = strconv.ParseInt(key, 10, 64)
				if err != nil || id < 1 {
					return nil, fmt.Errorf("NAT 规则编号无效")
				}
			}
			addr, sport, e := net.SplitHostPort(nodeText(cells[1]))
			dport := nodeText(cells[2])
			proto := strings.ToLower(nodeText(cells[3]))
			if id <= 0 || seen[id] || e != nil || net.ParseIP(addr) == nil || !validNATPort(sport) || !validNATPort(dport) || !slices.Contains([]string{"tcp", "udp", "tcp+udp"}, proto) {
				return nil, fmt.Errorf("无法核对上游 NAT 规则")
			}
			seen[id] = true
			mappings = append(mappings, shared.AutomationPortMapping{"id": id, "name": nodeText(cells[0]), "sport": sport, "dport": toInt64(dport), "protocol": proto})
		}
	}
	if !found {
		return nil, fmt.Errorf("上游未提供可识别的 NAT 表格")
	}
	return mappings, nil
}

func validNATPort(s string) bool {
	n, e := strconv.ParseUint(s, 10, 16)
	return e == nil && n > 0
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	for item := range n.Descendants() {
		if item.Type == html.TextNode {
			b.WriteString(item.Data)
		}
	}
	return strings.TrimSpace(b.String())
}

func (c *Client) checkNAT(ctx context.Context, id int64) error {
	if !c.finance || !c.dcimNAT {
		return errNotSupported
	}
	h, e := c.hostHeader(ctx, id)
	if e != nil {
		return e
	}
	if h["type"] != "dcimcloud" || h["domainstatus"] != "Active" || h["nat_acl_supported"] != true {
		return errNotSupported
	}
	return nil
}

func (c *Client) ListPortMappings(ctx context.Context, id int64) ([]shared.AutomationPortMapping, error) {
	if e := c.checkNAT(ctx, id); e != nil {
		return nil, e
	}
	path := fmt.Sprintf("/provision/custom/%d", id)
	r, e := c.financeCall(ctx, "/zjmf_api/provision/custom/content", fields{"id": id, "key": "nat_acl", "api_url": c.buildURL(path, nil)})
	if e != nil {
		return nil, e
	}
	return parseNATPage(toString(payload(r)["html"]))
}

func (c *Client) AddPortMapping(ctx context.Context, req shared.AutomationPortMappingCreate) error {
	if !c.finance || !c.dcimNAT {
		return errNotSupported
	}
	name, port := strings.TrimSpace(req.Name), strings.TrimSpace(req.Sport)
	if name == "" || utf8.RuneCountInString(name) > 255 || strings.ContainsAny(name, "<>\r\n\x00") || port != "" && !validNATPort(port) || req.Dport < 1 || req.Dport > 65535 {
		return fmt.Errorf("请填写有效名称及端口，外部端口可留空自动分配")
	}
	if e := c.checkNAT(ctx, req.HostID); e != nil {
		return e
	}
	_, e := c.financeCall(ctx, fmt.Sprintf("/provision/custom/%d", req.HostID), fields{"func": "addNatAcl", "name": name, "int_port": req.Dport, "ext_port": port, "select-protocol": 1})
	return e
}

func (c *Client) DeletePortMapping(ctx context.Context, id, mappingID int64) error {
	rows, e := c.ListPortMappings(ctx, id)
	if e != nil {
		return e
	}
	for _, row := range rows {
		if toInt64(row["id"]) == mappingID {
			_, e = c.financeCall(ctx, fmt.Sprintf("/provision/custom/%d", id), fields{"func": "delNatAcl", "id": mappingID})
			return e
		}
	}
	return fmt.Errorf("当前实例未找到该 NAT 规则")
}
