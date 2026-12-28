package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	p "xiaoheiplay/plugin/v1"
)

// The legacy console returns percentages and decimal bit rates, not byte counters.
// -1 means unavailable. In particular, disk throughput is not disk occupancy.
func percent(raw string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(raw), "%"), 64)
	if err != nil || math.IsNaN(v) || v < 0 || v > 100 {
		return -1
	}
	return v
}
func rate(raw string) int64 {
	for i, unit := range []string{"bps", "Kbps", "Mbps", "Gbps", "Tbps"} {
		s := strings.TrimSpace(raw)
		if len(s) <= len(unit) || !strings.EqualFold(s[len(s)-len(unit):], unit) {
			continue
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(s[:len(s)-len(unit)]), 64)
		if err != nil {
			continue
		}
		v := math.Round(n * math.Pow(1000, float64(i)) / 8)
		if math.IsNaN(v) || v < 0 || v >= math.MaxInt64 {
			return -1
		}
		return int64(v)
	}
	return -1
}
func (s *server) GetMonitor(ctx context.Context, r *p.GetMonitorRequest) (*p.GetMonitorResponse, error) {
	c, err := s.client()
	if err != nil {
		return nil, err
	}
	id := r.GetInstanceId()
	if c.cfg.Mode != "legacy" || id <= 0 {
		return nil, fmt.Errorf("当前接口不支持此实例的实时监控")
	}
	m, err := c.request(ctx, "POST", "/clouds/real_data", object{"id[]": id})
	if err != nil {
		return nil, err
	}
	rows, _ := m["rows"].([]object)
	for _, row := range rows {
		if number(row, "id") != id {
			continue
		}
		cpu, mem := percent(field(row, "cpu_usage")), percent(field(row, "memory_usage"))
		in, out := rate(field(row, "current_in_bw")), rate(field(row, "current_out_bw"))
		if cpu < 0 && mem < 0 && in < 0 && out < 0 {
			break
		}
		data, e := json.Marshal(object{"CpuStats": cpu, "MemoryStats": mem, "StorageStats": -1, "NetworkStats": object{"BytesReceivedPersec": in, "BytesSentPersec": out}})
		if e != nil {
			return nil, e
		}
		return &p.GetMonitorResponse{RawJson: string(data)}, nil
	}
	return nil, fmt.Errorf("魔方云未返回此实例的实时采样")
}
