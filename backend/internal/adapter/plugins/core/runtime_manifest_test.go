package plugins

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestValidateManifestConsistencyCatalogReadonlyMatch(t *testing.T) {
	jsonM := Manifest{
		PluginID: "demo",
		Name:     "Demo Plugin",
		Version:  "1.0.0",
	}
	jsonM.Capabilities.Automation = &struct {
		Features             []string          `json:"features"`
		NotSupportedReason   map[string]string `json:"not_supported_reasons,omitempty"`
		PortMappingProtocols []string          `json:"port_mapping_protocols,omitempty"`
		CatalogReadonly      bool              `json:"catalog_readonly,omitempty"`
	}{
		Features:        []string{"catalog_sync"},
		CatalogReadonly: true,
	}

	grpcM := &pluginv1.Manifest{
		PluginId: "demo",
		Name:     "Demo Plugin",
		Version:  "1.0.0",
		Automation: &pluginv1.AutomationCapability{
			Features:        []pluginv1.AutomationFeature{pluginv1.AutomationFeature_AUTOMATION_FEATURE_CATALOG_SYNC},
			CatalogReadonly: true,
		},
	}

	if err := validateManifestConsistency(jsonM, grpcM); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestValidateManifestConsistencyCatalogReadonlyMismatch(t *testing.T) {
	jsonM := Manifest{
		PluginID: "demo",
		Name:     "Demo Plugin",
		Version:  "1.0.0",
	}
	jsonM.Capabilities.Automation = &struct {
		Features             []string          `json:"features"`
		NotSupportedReason   map[string]string `json:"not_supported_reasons,omitempty"`
		PortMappingProtocols []string          `json:"port_mapping_protocols,omitempty"`
		CatalogReadonly      bool              `json:"catalog_readonly,omitempty"`
	}{
		Features:        []string{"catalog_sync"},
		CatalogReadonly: true,
	}

	grpcM := &pluginv1.Manifest{
		PluginId: "demo",
		Name:     "Demo Plugin",
		Version:  "1.0.0",
		Automation: &pluginv1.AutomationCapability{
			Features:        []pluginv1.AutomationFeature{pluginv1.AutomationFeature_AUTOMATION_FEATURE_CATALOG_SYNC},
			CatalogReadonly: false,
		},
	}

	err := validateManifestConsistency(jsonM, grpcM)
	if err == nil {
		t.Fatalf("expected mismatch error")
	}
	if !strings.Contains(err.Error(), "automation.catalog_readonly") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// These operations are string tags in the disk manifest, not separate
// protobuf enum members. The runtime's gRPC consistency check cannot catch
// missing tags that hide working actions in the console.
func TestBundledAutomationActions(t *testing.T) {
	for _, tc := range []struct {
		id             string
		resize, refund bool
	}{
		{"lightboat", true, true},
		{"openidc_default", true, true},
		{"xiaohei_proxy", true, false},
		{"mofang_openapi", true, false},
		{"mofang_cloud", true, true},
	} {
		t.Run(tc.id, func(t *testing.T) {
			m, err := ReadManifest(filepath.Join("..", "..", "..", "..", "plugins", "automation", tc.id))
			if err != nil {
				t.Fatal(err)
			}
			cap := mapAutomationCapability(m.Capabilities.Automation)
			if m.PluginID != tc.id || cap == nil {
				t.Fatal("missing automation capability or wrong plugin id")
			}
			for action, want := range map[string]bool{
				"panel_login": tc.id != "mofang_cloud" && tc.id != "mofang_openapi" && tc.id != "xiaohei_proxy", "vnc": true, "reinstall": true, "reset_password": true,
				"resize": tc.resize, "refund": tc.refund,
			} {
				if slices.Contains(cap.Features, action) != want || (want && cap.NotSupportedReasons[action] != "") {
					t.Errorf("expected %s support = %t", action, want)
				}
				if !want && cap.NotSupportedReasons[action] == "" {
					t.Errorf("missing explanation for %s", action)
				}
			}
		})
	}
}
