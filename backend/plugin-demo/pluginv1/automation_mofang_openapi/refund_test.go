package main

import (
	"encoding/json"
	"testing"
	p "xiaoheiplay/plugin/v1"
)

func TestRefundConsent(t *testing.T) {
	const statement = "我已确认魔方退款行为可能会带来资源和财产损失，我愿承担所有后果且此行为和小黑财务无关。"
	core := &coreServer{}
	schema, _ := core.GetConfigSchema(t.Context(), nil)
	var doc map[string]any
	if err := json.Unmarshal([]byte(schema.JsonSchema), &doc); err != nil {
		t.Fatal(err)
	}
	fields := toMap(doc["properties"])
	if toMap(fields["force_enable_refund"])["default"] != false || toMap(fields["refund_confirmation"])["x-confirm-text"] != statement {
		t.Fatal("wrong confirmation schema")
	}
	for _, tc := range []struct {
		enable bool
		text   string
		valid  bool
	}{
		{false, "", true}, {true, "", false}, {true, "我已确认", false}, {true, statement + " ", false}, {true, statement + "\n", false}, {true, statement, true},
	} {
		raw, _ := json.Marshal(map[string]any{"base_url": "https://example.test", "account": "demo", "api_password": "fixture", "force_enable_refund": tc.enable, "refund_confirmation": tc.text})
		check, _ := core.ValidateConfig(t.Context(), &p.ValidateConfigRequest{ConfigJson: string(raw)})
		init, _ := core.Init(t.Context(), &p.InitRequest{ConfigJson: string(raw)})
		if check.Ok != tc.valid || init.Ok != tc.valid {
			t.Errorf("enable %v text %q validated=%v init=%v", tc.enable, tc.text, check.Ok, init.Ok)
		}
	}
}
