// Package provider describes non-secret, per-plan automation options.
// Plugins expose Snapshot under x-provider in Core.GetConfigSchema.
package provider

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"sync"
)

type Values map[string]any
type Field struct {
	Key         string   `json:"key"`
	Group       string   `json:"group,omitempty"`
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Default     any      `json:"default,omitempty"`
	Change      string   `json:"change"`
	Min         *float64 `json:"min,omitempty"`
	Max         *float64 `json:"max,omitempty"`
	Options     []string `json:"options,omitempty"`
}
type Schema struct {
	Fields            []Field  `json:"fields"`
	Disabled          []string `json:"disabled,omitempty"`
	DisabledProtocols []string `json:"disabled_protocols,omitempty"`
	DiskFixed         bool     `json:"disk_fixed,omitempty"`
	// Assigned by the host from the signed manifest, never from runtime data.
	Shrink bool `json:"-"`
}

var keyPattern = regexp.MustCompile("^[a-z][a-z0-9_]{0,63}$")

func (f Field) accepts(v any) bool {
	switch f.Type {
	case "integer", "number":
		n, ok := v.(float64)
		return ok && math.Abs(n) <= 9007199254740991 && (f.Type != "integer" || math.Trunc(n) == n) && (f.Min == nil || n >= *f.Min) && (f.Max == nil || n <= *f.Max)
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "string", "select":
		x, ok := v.(string)
		return ok && len(x) <= 2048 && (f.Type != "select" || slices.Contains(f.Options, x))
	}
	return false
}
func (s Schema) Valid() bool {
	seen := map[string]bool{}
	if len(s.Fields) > 128 {
		return false
	}
	for _, f := range s.Fields {
		numeric := f.Type == "integer" || f.Type == "number"
		if !keyPattern.MatchString(f.Key) || seen[f.Key] || f.Name == "" || !slices.Contains([]string{"integer", "number", "string", "boolean", "select"}, f.Type) ||
			!slices.Contains([]string{"fixed", "increase_only", "decrease_only", "free"}, f.Change) ||
			(!numeric && (f.Change == "increase_only" || f.Change == "decrease_only")) || f.Default != nil && !f.accepts(f.Default) ||
			f.Min != nil && f.Max != nil && *f.Min > *f.Max || f.Type == "select" && len(f.Options) == 0 {
			return false
		}
		seen[f.Key] = true
	}
	return true
}

// Validate only edits. A retired key can survive a save or be explicitly removed.
func (s Schema) Validate(v, previous Values) error {
	raw, e := json.Marshal(v)
	if e != nil || len(raw) > 60000 {
		return fmt.Errorf("套餐高级设置过大")
	}
	for k, x := range v {
		if old, ok := previous[k]; ok && reflect.DeepEqual(old, x) {
			continue
		}
		i := slices.IndexFunc(s.Fields, func(f Field) bool { return f.Key == k })
		if i < 0 || !s.Fields[i].accepts(x) {
			return fmt.Errorf("无效的套餐参数 %q", k)
		}
	}
	return nil
}
func (s Schema) Resolve(v Values) Values {
	out := Values{}
	for _, f := range s.Fields {
		if x, ok := v[f.Key]; ok && f.accepts(x) {
			out[f.Key] = x
		} else if f.Default != nil {
			out[f.Key] = f.Default
		}
	}
	return out
}
func (s Schema) Check(from, to Values, shrink bool) error {
	a, b := s.Resolve(from), s.Resolve(to)
	for _, f := range s.Fields {
		x, y := a[f.Key], b[f.Key]
		if reflect.DeepEqual(x, y) {
			continue
		}
		n, ok := x.(float64)
		m, num := y.(float64)
		if ok && num && m < n && !shrink && (f.Key == "system_disk_size" || f.Key == "data_disk_size") {
			return fmt.Errorf("%s 不支持缩小", f.Name)
		}
		if f.Change == "free" || ok && num && (f.Change == "increase_only" && m >= n || f.Change == "decrease_only" && m <= n) {
			continue
		}
		return fmt.Errorf("%s 不允许此变更", f.Name)
	}
	return nil
}

// Registry is scoped to one configured plugin instance. Replace publishes an
// atomic revision, including runtime feature restrictions.
type Registry struct {
	mu      sync.RWMutex
	profile Schema
}

func clone(s Schema) Schema {
	b, _ := json.Marshal(s)
	var v Schema
	_ = json.Unmarshal(b, &v)
	return v
}
func (r *Registry) Snapshot() Schema { r.mu.RLock(); defer r.mu.RUnlock(); return clone(r.profile) }
func (r *Registry) Replace(s Schema) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	var next Schema
	if json.Unmarshal(b, &next) != nil || !next.Valid() {
		return fmt.Errorf("无效的参数声明")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.profile = next
	return nil
}
func (r *Registry) Put(f Field) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := clone(r.profile)
	v.Fields = slices.DeleteFunc(v.Fields, func(x Field) bool { return x.Key == f.Key })
	v.Fields = append(v.Fields, f)
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if json.Unmarshal(b, &v) != nil || !v.Valid() {
		return fmt.Errorf("无效的参数声明")
	}
	r.profile = v
	return nil
}
func (r *Registry) Remove(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.profile.Fields = slices.DeleteFunc(r.profile.Fields, func(f Field) bool { return f.Key == key })
}
func (s Schema) Attach(raw string) (string, error) {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil || cfg == nil || !s.Valid() {
		return "", fmt.Errorf("无效的参数声明")
	}
	cfg["x-provider"] = s
	b, e := json.Marshal(cfg)
	return string(b), e
}
