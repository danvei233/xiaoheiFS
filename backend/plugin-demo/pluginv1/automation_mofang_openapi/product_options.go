package main

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"xiaoheiplay/internal/app/shared"
)

var systemDiskLabel = regexp.MustCompile(`系统盘\s*[:：]\s*([1-9][0-9]*)\s*(?i:G(?:i?B)?)\b`)

// Some dcimcloud products publish the included system disk only in the
// product description. Never use the size of a separate data disk for it.
func includedDiskGB(p fields) int {
	if toString(p["type"]) != "dcimcloud" {
		return 0
	}
	matches := systemDiskLabel.FindAllStringSubmatch(html.UnescapeString(toString(p["description"])), 2)
	if len(matches) != 1 {
		return 0
	}
	n, _ := strconv.Atoi(matches[0][1])
	return n
}

func resourceKey(o fields) string {
	key, _, _ := strings.Cut(toString(o["option_name"]), "|")
	return strings.ToLower(strings.TrimSpace(key))
}

func visibleChoices(o fields) []fields {
	var choices []fields
	for _, v := range toSlice(o["sub"]) {
		s := toMap(v)
		if toInt64(s["id"]) > 0 && toInt64(s["hidden"]) == 0 && s["hidden"] != true {
			choices = append(choices, s)
		}
	}
	return choices
}

// In a dcimcloud choice, "4096|4G" means 4096 MiB. Its sub ID, not
// 4096 or 4, is what the cart expects.
func choiceUnits(o, s fields) int {
	raw, label, ok := strings.Cut(toString(s["option_name"]), "|")
	n, e := strconv.Atoi(raw)
	if !ok || e != nil || n <= 0 {
		return 0
	}
	if resourceKey(o) == "memory" {
		if strings.EqualFold(toString(o["unit"]), "GB") || strings.EqualFold(label, raw+"G") || strings.EqualFold(label, raw+"GB") {
			return n
		}
		if n%1024 != 0 {
			return 0
		}
		n /= 1024
	}
	return n
}

func selectChoice(o fields, provided string, target int) (int64, error) {
	var id int64
	for _, s := range visibleChoices(o) {
		if provided != "" && provided != toString(s["id"]) {
			continue
		}
		if target > 0 && choiceUnits(o, s) != target {
			continue
		}
		if id != 0 {
			return 0, fmt.Errorf("配置项 %s 匹配到多个选项，请指定子项编号", toString(o["id"]))
		}
		id = toInt64(s["id"])
	}
	if id == 0 {
		return 0, fmt.Errorf("配置项 %s 不存在匹配规格", toString(o["id"]))
	}
	return id, nil
}

func (c *Client) purchaseOptions(d fields, req shared.AutomationCreateHostRequest) (fields, error) {
	config := renderTemplateMap(c.configOptionTmpl, req)
	cloud := toString(toMap(d["products"])["type"]) == "dcimcloud"
	for _, o := range options(d) {
		id, key, kind := toString(o["id"]), resourceKey(o), toInt64(o["option_type"])
		value, present := config[id]
		if cloud && len(toSlice(o["sub"])) > 0 && (kind == 12 && key == "area" || kind == 6 && key == "cpu" || kind == 8 && key == "memory" || kind == 10 && key == "bw" || kind == 13 && key == "system_disk_size") {
			target := map[string]int{"cpu": req.CPU, "memory": req.MemoryGB, "bw": req.Bandwidth, "system_disk_size": req.DiskGB}[key]
			sub, e := selectChoice(o, toString(value), target)
			if e != nil {
				return nil, e
			}
			config[id] = sub
			continue
		}
		switch kind {
		case 4, 7, 9, 11, 14, 15, 16, 17, 18, 19:
		default:
			continue
		}
		minQty, maxQty, step := toInt64(o["qty_minimum"]), toInt64(o["qty_maximum"]), toInt64(o["qty_stage"])
		if cloud && !present {
			switch key {
			case "bw":
				value = req.Bandwidth
			case "cpu":
				value = req.CPU
			case "system_disk_size":
				value = req.DiskGB
			case "data_disk_size", "ip_num":
				value = minQty
			default:
				continue
			}
			if toInt64(value) == 0 {
				value = minQty
			}
		} else if !present {
			continue
		}
		n, err := strconv.ParseInt(toString(value), 10, 64)
		if err != nil || n < minQty || maxQty > 0 && n > maxQty || step > 1 && (n-minQty)%step != 0 || cloud && key == "ip_num" && maxQty == 0 && minQty == 0 && n != 0 {
			return nil, fmt.Errorf("配置项 %s 超出上游取值范围", id)
		}
		config[id] = n
	}
	return config, nil
}

// Match both the group and product identifiers. Do not infer identity from
// identical display names in different branches of the upstream catalog.
func catalogParents(data fields) map[[2]int64]string {
	parents := map[[2]int64]string{}
	for _, raw := range toSlice(data["fgs"]) {
		fg := toMap(raw)
		name := toString(fg["name"])
		for _, v := range toSlice(fg["group"]) {
			group := toMap(v)
			gid := toInt64(group["id"])
			for _, row := range toSlice(group["products"]) {
				pid := toInt64(toMap(row)["id"])
				if gid <= 0 || pid <= 0 {
					continue
				}
				key := [2]int64{gid, pid}
				if prev, exists := parents[key]; exists && prev != name {
					parents[key] = ""
				} else {
					parents[key] = name
				}
			}
		}
	}
	return parents
}
