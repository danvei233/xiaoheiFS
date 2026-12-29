package main

import (
	"encoding/json"
	"fmt"
	"xiaoheiplay/pkg/provider"
	p "xiaoheiplay/plugin/v1"
)

func (c config) planSchema() provider.Schema {
	s := provider.Schema{DiskFixed: true}
	add := func(key, name, group, hint, rule string, min, max float64) {
		s.Fields = append(s.Fields, provider.Field{Key: key, Name: name, Group: group, Description: hint, Change: rule, Type: "integer", Min: &min, Max: &max})
	}
	add("inbound_mbps", "下行带宽 (Mbps)", "带宽", "流入服务器，留空沿用套餐带宽", "free", 1, 1000000)
	add("outbound_mbps", "上行带宽 (Mbps)", "带宽", "流出服务器，留空沿用套餐带宽", "free", 1, 1000000)
	if c.Mode == "dcims" {
		s.Disabled = []string{"port_mapping"}
		return s
	}
	add("system_disk_size", "系统盘 (GB)", "存储", "留空时全部作为系统盘。填 30 且总磁盘为 70 时，另建 40 GB 数据盘。", "fixed", 1, 1048576)
	add("snapshot_count", "快照数量", "存储", "留空沿用上游配额", "fixed", 0, 65535)
	add("backup_count", "备份数量", "存储", "留空沿用上游配额", "fixed", 0, 65535)
	if c.Network == "nat" {
		add("port_count", "NAT 端口数量", "网络", "留空沿用套餐端口数，0 表示明确传 0", "fixed", 0, 65535)
		add("nat_domain_count", "NAT 建站数量", "网络", "仅在节点支持 NAT 建站时填写", "fixed", 0, 65535)
	} else {
		if c.Network == "public" {
			s.Disabled = []string{"port_mapping"}
		}
		add("ipv4_count", "独立 IPv4 数量", "网络", "留空沿用商品类型的 IP 数量和分组", "fixed", 1, 65535)
	}
	return s
}
func (c config) plan(raw string) (map[string]int32, error) {
	v := map[string]int32{}
	if raw != "" {
		var values provider.Values
		if json.Unmarshal([]byte(raw), &values) != nil || c.planSchema().Validate(values, nil) != nil || json.Unmarshal([]byte(raw), &v) != nil {
			return nil, fmt.Errorf("魔方云套餐高级参数无效")
		}
	}
	return v, nil
}
func (c config) applyPlan(d object, r *p.CreateInstanceRequest) error {
	v, e := c.plan(r.ProviderValuesJson)
	if e != nil {
		return e
	}
	if c.Mode == "legacy" {
		d["system_disk_size"] = r.DiskGb
		if size, ok := v["system_disk_size"]; ok {
			if size > r.DiskGb {
				return fmt.Errorf("系统盘不能大于总磁盘")
			}
			d["system_disk_size"] = size
			if size < r.DiskGb {
				d["data_disk_size"] = r.DiskGb - size
			}
		}
		for k, dest := range map[string]string{"snapshot_count": "snap_num", "backup_count": "backup_num", "port_count": "nat_acl_limit", "nat_domain_count": "nat_web_limit", "ipv4_count": "ip_num"} {
			if n, ok := v[k]; ok {
				d[dest] = n
			}
		}
	}
	if n, ok := v["inbound_mbps"]; ok {
		d["in_bw"] = n
	} else if r.BandwidthMbps > 0 {
		d["in_bw"] = r.BandwidthMbps
	}
	if n, ok := v["outbound_mbps"]; ok {
		d["out_bw"] = n
	} else if r.BandwidthMbps > 0 {
		d["out_bw"] = r.BandwidthMbps
	}
	return nil
}
