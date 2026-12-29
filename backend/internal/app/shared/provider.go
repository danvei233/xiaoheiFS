package shared

import (
	"context"
	"encoding/json"
	"maps"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/pkg/provider"
)

type ProfileSource interface {
	Provider(context.Context) (provider.Schema, error)
}

func Profile(ctx context.Context, client any) (provider.Schema, error) {
	if c, ok := client.(ProfileSource); ok {
		return c.Provider(ctx)
	}
	return provider.Schema{}, nil
}
func Values(raw string) provider.Values {
	var v provider.Values
	_ = json.Unmarshal([]byte(raw), &v)
	return v
}
func Snapshot(raw string) (provider.Values, bool) {
	var s struct {
		Values provider.Values `json:"provider_values"`
	}
	_ = json.Unmarshal([]byte(raw), &s)
	return s.Values, s.Values != nil
}

// Keep unrelated spec fields and retired provider keys across resize and renew.
func WithValues(raw string, v provider.Values) string {
	var s map[string]json.RawMessage
	_ = json.Unmarshal([]byte(raw), &s)
	if s == nil {
		s = map[string]json.RawMessage{}
	}
	old, _ := Snapshot(raw)
	if old == nil {
		old = provider.Values{}
	}
	maps.Copy(old, v)
	s["provider_values"], _ = json.Marshal(old)
	out, _ := json.Marshal(s)
	return string(out)
}
func CheckDisk(p provider.Schema, old, next int) error {
	if next <= 0 || old > 0 && (p.DiskFixed && next != old || !p.Shrink && next < old) {
		return domain.ErrProviderDisk
	}
	return nil
}
func CheckPlan(p provider.Schema, v provider.Values, total int) error {
	if n, ok := p.Resolve(v)["system_disk_size"].(float64); ok && int(n) > total {
		return domain.ErrProviderDisk
	}
	return nil
}
func WireValues(p provider.Schema, v provider.Values) string {
	if len(p.Fields) == 0 {
		return ""
	}
	b, _ := json.Marshal(p.Resolve(v))
	return string(b)
}
func InstancePlan(ctx context.Context, cli any, inst domain.VPSInstance, r *AutomationElasticUpdateRequest) error {
	profile, err := Profile(ctx, cli)
	if err != nil {
		return err
	}
	v, _ := Snapshot(inst.SpecJSON)
	if r.DiskGB != nil {
		if e := CheckDisk(profile, inst.DiskGB, *r.DiskGB); e != nil {
			return e
		}
		if e := CheckPlan(profile, v, *r.DiskGB); e != nil {
			return e
		}
	}
	r.ProviderValuesJSON = WireValues(profile, v)
	return nil
}

// ReplaceValues removes cleared overrides but keeps values from other providers.
func ReplaceValues(raw string, profile provider.Schema, next provider.Values) string {
	old, _ := Snapshot(raw)
	if old == nil {
		old = provider.Values{}
	}
	for _, f := range profile.Fields {
		delete(old, f.Key)
	}
	maps.Copy(old, profile.Resolve(next))
	return SetSnapshot(raw, old)
}
func SetSnapshot(raw string, values provider.Values) string {
	var obj map[string]json.RawMessage
	_ = json.Unmarshal([]byte(raw), &obj)
	if obj == nil {
		obj = map[string]json.RawMessage{}
	}
	delete(obj, "provider_values")
	if values != nil {
		obj["provider_values"], _ = json.Marshal(values)
	}
	data, _ := json.Marshal(obj)
	return string(data)
}

// Bandwidth is the server's outbound rate in the MoFang instance API.
func EffectiveBandwidth(raw string, base int) int {
	if n, ok := Values(raw)["outbound_mbps"].(float64); ok && n > 0 {
		return int(n)
	}
	return base
}
