package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Keys are native upstream areas. The catalog namespace is stripped before
// lookup. Never interpret these as financial line IDs or scheduling hints.
func parseNodes(text string) (map[int64][]int64, error) {
	out := map[int64][]int64{}
	if strings.TrimSpace(text) == "" {
		return out, nil
	}
	invalid := fmt.Errorf("镜像节点请按区域填写正整数编号，例如 4=7,9;5=8，区域和同一区域的节点不能重复")
	for _, entry := range strings.Split(text, ";") {
		a, ns, ok := strings.Cut(entry, "=")
		area, err := strconv.ParseInt(strings.TrimSpace(a), 10, 64)
		if !ok || err != nil || area <= 0 || area >= catalogSpan || out[area] != nil {
			return nil, invalid
		}
		seen := map[int64]bool{}
		for _, n := range strings.Split(ns, ",") {
			node, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
			if err != nil || node <= 0 || seen[node] {
				return nil, invalid
			}
			out[area] = append(out[area], node)
			seen[node] = true
		}
	}
	return out, nil
}

func imageFilter(data object, line int64, nodes []int64) (func(object) bool, error) {
	if len(nodes) == 0 {
		return func(img object) bool { return availableInArea(data, img, line) }, nil
	}
	areas, _ := data["area"].([]any)
	stores := map[int64][]any{}
	for _, row := range areas {
		a, _ := row.(object)
		if number(a, "id") != line {
			continue
		}
		ss, _ := a["store"].([]any)
		for _, raw := range ss {
			st, _ := raw.(object)
			id := number(st, "node_id")
			if id > 0 && field(st, "store_id") != "" {
				stores[id] = append(stores[id], st)
			}
		}
	}
	var views []object
	for _, n := range nodes {
		if len(stores[n]) == 0 {
			return nil, fmt.Errorf("区域 %d 未返回节点 %d 的存储，请检查镜像筛选条件", line, n)
		}
		views = append(views, object{"area": []any{object{"id": line, "store": stores[n]}}})
	}
	return func(img object) bool {
		if _, ok := img["info"].([]any); !ok {
			return false
		}
		for _, view := range views {
			if !availableInArea(view, img, line) {
				return false
			}
		}
		return true
	}, nil
}
