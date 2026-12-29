package shared

import (
	"testing"
	"xiaoheiplay/pkg/provider"
)

func TestPlanSnapshots(t *testing.T) {
	raw := WithValues(`{"period":7}`, provider.Values{"port_count": float64(0), "retired": "keep"})
	v, ok := Snapshot(raw)
	if !ok || v["port_count"] != float64(0) {
		t.Fatal(raw)
	}
	merged := WithValues(raw, provider.Values{"port_count": float64(20)})
	v, _ = Snapshot(merged)
	if v["retired"] != "keep" {
		t.Fatal(merged)
	}
	if CheckDisk(provider.Schema{}, 70, 40) == nil || CheckDisk(provider.Schema{Shrink: true}, 70, 40) != nil || CheckDisk(provider.Schema{DiskFixed: true}, 70, 90) == nil {
		t.Fatal("disk policy")
	}
}

func TestChangedProfileKeepsRetiredFieldsLocal(t *testing.T) {
	profile := provider.Schema{Fields: []provider.Field{
		{Key: "port_count", Name: "端口数", Change: "fixed", Type: "integer"},
		{Key: "system_disk_size", Name: "系统盘", Change: "increase_only", Type: "integer"},
	}}
	next := provider.Values{"port_count": float64(0), "system_disk_size": float64(30)}
	raw := ReplaceValues(`{"provider_values":{"legacy":true,"port_count":42},"add_cores":1}`, profile, next)
	v, ok := Snapshot(raw)
	if !ok || v["legacy"] != true || Values(raw)["add_cores"] != float64(1) {
		t.Fatal(raw)
	}
	sent := Values(WireValues(profile, v))
	if _, found := sent["legacy"]; found || sent["port_count"] != float64(0) {
		t.Fatal(sent)
	}
	if CheckPlan(profile, v, 29) == nil || CheckPlan(profile, v, 30) != nil {
		t.Fatal("system disk bounds")
	}
	if EffectiveBandwidth(`{"inbound_mbps":200,"outbound_mbps":20}`, 10) != 20 {
		t.Fatal("wrong outbound bandwidth")
	}
}
