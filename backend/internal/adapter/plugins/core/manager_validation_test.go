package plugins

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/cryptox"
)

func TestMissingRequiredConfigFields(t *testing.T) {
	schema := `{
		"type":"object",
		"properties":{
			"base_url":{"type":"string"},
			"api_key":{"type":"string"}
		},
		"required":["base_url","api_key"]
	}`

	got := missingRequiredConfigFields(schema, `{}`)
	want := []string{"api_key", "base_url"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("missing fields mismatch: got=%v want=%v", got, want)
	}

	got = missingRequiredConfigFields(schema, `{"base_url":"https://example.com","api_key":""}`)
	want = []string{"api_key"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("missing fields mismatch after partial config: got=%v want=%v", got, want)
	}
}

func TestParseMissingFieldsFromError(t *testing.T) {
	got := parseMissingFieldsFromError("base_url/api_key required")
	want := []string{"api_key", "base_url"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parse missing fields mismatch: got=%v want=%v", got, want)
	}
}

func TestAsConfigValidationError(t *testing.T) {
	err := &ConfigValidationError{Code: "missing_required_config", Message: "base_url required"}
	wrapped := fmt.Errorf("%s", "wrap: "+err.Error())
	if _, ok := AsConfigValidationError(wrapped); ok {
		t.Fatal("expected false for non-wrapped error type")
	}
	wrappedTyped := fmt.Errorf("wrapped: %w", err)
	if cfgErr, ok := AsConfigValidationError(wrappedTyped); !ok || cfgErr == nil || cfgErr.Code != "missing_required_config" {
		t.Fatalf("expected wrapped config validation error, got ok=%v err=%v", ok, cfgErr)
	}
	if cfgErr, ok := AsConfigValidationError(err); !ok || cfgErr == nil || cfgErr.Code != "missing_required_config" {
		t.Fatalf("expected config validation error, got ok=%v err=%v", ok, cfgErr)
	}
}

type fakePluginInstallationRepo struct {
	inst domain.PluginInstallation
}

func (f *fakePluginInstallationRepo) UpdatePluginSignatureStatus(_ context.Context, category, pluginID string, status domain.PluginSignatureStatus) error {
	if f.inst.Category == category && f.inst.PluginID == pluginID {
		f.inst.SignatureStatus = status
	}
	return nil
}

func (f *fakePluginInstallationRepo) UpsertPluginInstallation(_ context.Context, inst *domain.PluginInstallation) error {
	if inst == nil {
		return fmt.Errorf("nil installation")
	}
	f.inst = *inst
	return nil
}

func (f *fakePluginInstallationRepo) GetPluginInstallation(_ context.Context, category, pluginID, instanceID string) (domain.PluginInstallation, error) {
	if f.inst.Category == category && f.inst.PluginID == pluginID && f.inst.InstanceID == instanceID {
		return f.inst, nil
	}
	return domain.PluginInstallation{}, fmt.Errorf("not found")
}

func (f *fakePluginInstallationRepo) ListPluginInstallations(context.Context) ([]domain.PluginInstallation, error) {
	return []domain.PluginInstallation{f.inst}, nil
}

func (f *fakePluginInstallationRepo) DeletePluginInstallation(context.Context, string, string, string) error {
	return nil
}

func TestAutomationConfigSchemaIsBuiltIn(t *testing.T) {
	m := NewManager(t.TempDir(), nil, nil, nil)
	schemaJSON, uiJSON, err := m.GetConfigSchemaInstance(context.Background(), "automation", "lightboat", "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if uiJSON != "{}" {
		t.Fatalf("unexpected ui schema: %q", uiJSON)
	}
	var schema map[string]any
	if err := json.Unmarshal([]byte(schemaJSON), &schema); err != nil {
		t.Fatalf("invalid schema json: %v", err)
	}
	if schema["type"] != "object" {
		t.Fatalf("unexpected schema type: %v", schema["type"])
	}
	props, _ := schema["properties"].(map[string]any)
	if _, ok := props["base_url"]; !ok {
		t.Fatalf("schema missing base_url: %v", props)
	}
	if _, ok := props["api_key"]; !ok {
		t.Fatalf("schema missing api_key: %v", props)
	}
}

func TestAutomationUpdateConfigBypassesPluginValidation(t *testing.T) {
	key := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	cipher, err := cryptox.NewAESGCM(key)
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	repo := &fakePluginInstallationRepo{
		inst: domain.PluginInstallation{
			Category:   "automation",
			PluginID:   "lightboat",
			InstanceID: "default",
			Enabled:    false,
		},
	}
	m := NewManager(t.TempDir(), repo, cipher, nil)

	if err := m.UpdateConfigInstance(context.Background(), "automation", "lightboat", "default", `{"base_url":"https://api.example.com","api_key":"secret","timeout_sec":10}`); err != nil {
		t.Fatalf("update config: %v", err)
	}

	got, err := m.GetConfigInstance(context.Background(), "automation", "lightboat", "default")
	if err != nil {
		t.Fatalf("get config: %v", err)
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(got), &cfg); err != nil {
		t.Fatalf("invalid config json: %v", err)
	}
	if cfg["base_url"] != "https://api.example.com" {
		t.Fatalf("unexpected base_url: %v", cfg["base_url"])
	}
	if cfg["api_key"] != "" {
		t.Fatalf("unexpected api_key: %v", cfg["api_key"])
	}
}

func TestAutomationGetConfigFallsBackWhenCipherKeyChanged(t *testing.T) {
	oldKey := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	oldCipher, err := cryptox.NewAESGCM(oldKey)
	if err != nil {
		t.Fatalf("new old cipher: %v", err)
	}
	ct, err := oldCipher.EncryptToString([]byte(`{"base_url":"https://old.example.com","api_key":"old"}`))
	if err != nil {
		t.Fatalf("encrypt old config: %v", err)
	}

	newKey := base64.RawURLEncoding.EncodeToString([]byte("fedcba9876543210fedcba9876543210"))
	newCipher, err := cryptox.NewAESGCM(newKey)
	if err != nil {
		t.Fatalf("new new cipher: %v", err)
	}
	repo := &fakePluginInstallationRepo{
		inst: domain.PluginInstallation{
			Category:     "automation",
			PluginID:     "lightboat",
			InstanceID:   "default",
			Enabled:      false,
			ConfigCipher: ct,
		},
	}
	m := NewManager(t.TempDir(), repo, newCipher, nil)

	// Old ciphertext cannot be decrypted with the new key. We should still
	// return an editable empty config so admin can recover by saving new values.
	got, err := m.GetConfigInstance(context.Background(), "automation", "lightboat", "default")
	if err != nil {
		t.Fatalf("get config with mismatched key: %v", err)
	}
	if got != "{}" {
		t.Fatalf("expected empty config fallback, got: %s", got)
	}
}

func TestValidatePluginConfigJSONStrict(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "object", raw: `{"a":1}`, wantErr: false},
		{name: "array", raw: `[1,2,3]`, wantErr: true},
		{name: "scalar string", raw: `"abc"`, wantErr: true},
		{name: "double encoded object", raw: `"{\"a\":1}"`, wantErr: true},
		{name: "invalid json", raw: `{`, wantErr: true},
	}
	for _, tc := range cases {
		err := validatePluginConfigJSONStrict(tc.raw)
		if tc.wantErr && err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
		if !tc.wantErr && err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
	}
}

func TestUpstreamConfigSchemaAndSecrets(t *testing.T) {
	key := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	cipher, err := cryptox.NewAESGCM(key)
	if err != nil {
		t.Fatal(err)
	}
	for id, field := range map[string]string{"mofang_cloud": "secret", "mofang_openapi": "api_password", "xiaohei_proxy": "open_key"} {
		t.Run(id, func(t *testing.T) {
			m := NewManager("../../../../plugins", nil, cipher, nil)
			ctx := context.Background()
			schema, _, e := m.GetConfigSchemaInstance(ctx, "automation", id, "default")
			if e != nil || !strings.Contains(schema, field) {
				t.Fatal("missing schema field", field, e)
			}
			old := `{"base_url":"https://example.test","` + field + `":"sensitive"}`
			safe, e := m.redactSecretFields(ctx, "automation", id, old)
			if e != nil || strings.Contains(safe, "sensitive") {
				t.Fatal("credential was not redacted", e)
			}
			merged, e := m.mergeSecretFields(ctx, "automation", id, old, safe)
			if e != nil || !strings.Contains(merged, "sensitive") {
				t.Fatal("credential lost", e)
			}
			moved := strings.ReplaceAll(safe, "example.test", "other.test")
			merged, e = m.mergeSecretFields(ctx, "automation", id, old, moved)
			if e == nil && strings.Contains(merged, "sensitive") {
				t.Fatal("credential reused at changed endpoint")
			}
		})
	}
}

func TestFinanceResizeProfile(t *testing.T) {
	for _, tc := range []struct {
		profile string
		enabled bool
	}{{"module", false}, {"module_v1", true}, {"dcim", true}, {"", true}} {
		var m Manifest
		if err := json.Unmarshal([]byte(`{"capabilities":{"automation":{"features":["resize"]}}}`), &m); err != nil {
			t.Fatal(err)
		}
		restrictFinanceResize(&m, fmt.Sprintf(`{"api_mode":"zjmf","zjmf_profile":%q,"configoption_template":{"101":"{{cpu}}"}}`, tc.profile))
		if (len(m.Capabilities.Automation.Features) > 0) != tc.enabled {
			t.Error(tc.profile, "wrong capability")
		}
	}
}

func TestFinanceNATCapability(t *testing.T) {
	for _, tc := range []struct {
		config  string
		enabled bool
	}{
		{`{"api_mode":"zjmf","zjmf_profile":"module","enable_dcimcloud_nat":true}`, true},
		{`{"api_mode":"zjmf","zjmf_profile":"module_v1","enable_dcimcloud_nat":true}`, true},
		{`{"api_mode":"zjmf","zjmf_profile":"module_v1"}`, false},
		{`{"api_mode":"zjmf","enable_dcimcloud_nat":true}`, false},
		{`{"api_mode":"v1","enable_dcimcloud_nat":true,"zjmf_profile":"module"}`, false},
		{"invalid", false},
	} {
		var m Manifest
		if err := json.Unmarshal([]byte(`{"capabilities":{"automation":{"features":["lifecycle","port_mapping"]}}}`), &m); err != nil {
			t.Fatal(err)
		}
		restrictFinanceNAT(&m, tc.config)
		a := m.Capabilities.Automation
		if (len(a.Features) == 2) != tc.enabled || (a.NotSupportedReason["port_mapping"] == "") != tc.enabled || a.Features[0] != "lifecycle" {
			t.Errorf("unexpected NAT capability for %s", tc.config)
		}
	}
}

func TestFinanceRefundOptIn(t *testing.T) {
	const statement = "我已确认魔方退款行为可能会带来资源和财产损失，我愿承担所有后果且此行为和小黑财务无关。"
	for _, tc := range []struct {
		cfg  string
		want bool
	}{
		{"{}", false}, {"invalid", false}, {`{"force_enable_refund":true}`, false},
		{fmt.Sprintf(`{"force_enable_refund":false,"refund_confirmation":%q}`, statement), false},
		{fmt.Sprintf(`{"force_enable_refund":true,"refund_confirmation":%q}`, statement+" "), false},
		{fmt.Sprintf(`{"force_enable_refund":true,"refund_confirmation":%q}`, statement), true},
	} {
		var m Manifest
		if err := json.Unmarshal([]byte(`{"capabilities":{"automation":{"features":["lifecycle","refund"],"not_supported_reasons":{"refund":"off"}}}}`), &m); err != nil {
			t.Fatal(err)
		}
		restrictFinanceRefund(&m, tc.cfg)
		cap := m.Capabilities.Automation
		if (len(cap.Features) == 2) != tc.want || (cap.NotSupportedReason["refund"] == "") != tc.want {
			t.Errorf("wrong refund capability %s", tc.cfg)
		}
	}
}

func TestRejectFinanceRefundWithoutConsentBeforeSave(t *testing.T) {
	repo := &fakePluginInstallationRepo{inst: domain.PluginInstallation{Category: "automation", PluginID: "mofang_openapi", InstanceID: "demo", ConfigCipher: "unchanged"}}
	m := NewManager(t.TempDir(), repo, nil, nil)
	err := m.UpdateConfigInstance(t.Context(), "automation", "mofang_openapi", "demo", `{"force_enable_refund":true}`)
	if _, ok := AsConfigValidationError(err); !ok || repo.inst.ConfigCipher != "unchanged" {
		t.Fatal("unsafe save", err)
	}
}

func TestGoodsFinanceRefundIsolatedAndRequiresEnabledPlugin(t *testing.T) {
	cipher, err := cryptox.NewAESGCM(base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager("../../../../plugins", nil, cipher, nil)
	raw, err := m.encryptConfig(`{"force_enable_refund":true,"refund_confirmation":"我已确认魔方退款行为可能会带来资源和财产损失，我愿承担所有后果且此行为和小黑财务无关。"}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		config        string
		enabled, want bool
	}{{raw, true, true}, {"", true, false}, {raw, false, false}} {
		cap, err := m.GoodsCapabilities(domain.GoodsType{AutomationPluginID: "mofang_openapi", AutomationConfigCipher: tc.config}, tc.enabled)
		if err != nil || cap == nil {
			t.Fatal(err)
		}
		if slices.Contains(cap.Features, "refund") != tc.want {
			t.Errorf("refund opt-in crossed binding or enabled state: %v", cap.Features)
		}
	}
}
