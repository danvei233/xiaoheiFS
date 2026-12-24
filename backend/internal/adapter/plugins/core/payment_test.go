package plugins

import (
	"testing"
	"xiaoheiplay/internal/app/shared"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestPaymentManifestOperationsAndRefundSwitch(t *testing.T) {
	var m Manifest
	m.PluginID = "ezpay"
	m.Capabilities.Payment = &shared.PluginPaymentCapability{Methods: []string{"alipay"}, Query: true, Refund: true}
	rpc := &pluginv1.Manifest{PluginId: "ezpay", Payment: &pluginv1.PaymentCapability{Methods: []string{"alipay"}, Query: true}}
	if err := validateManifestConsistency(m, rpc); err == nil {
		t.Fatal("conflicting flags accepted")
	}
	rpc.Payment.Refund = true
	if err := validateManifestConsistency(m, rpc); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		cfg  string
		want bool
	}{{"", false}, {`{}`, false}, {`{"refund_enabled":true}`, true}, {`{"refund_enabled":false}`, false}} {
		m.Capabilities.Payment.Refund = true
		restrictEZPayRefund(m.Capabilities.Payment, tc.cfg)
		if m.Capabilities.Payment.Refund != tc.want {
			t.Errorf("unexpected refund capability for %q", tc.cfg)
		}
	}
}
