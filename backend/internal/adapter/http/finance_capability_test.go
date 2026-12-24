package http

import (
	"testing"
	appshared "xiaoheiplay/internal/app/shared"
)

func TestStaleAccessCannotEnableFinanceRefund(t *testing.T) {
	cap := &VPSAutomationCapabilityDTO{Features: []string{"lifecycle"}, NotSupportedReasons: map[string]string{"refund": appshared.FinanceRefundDisabled}}
	dynamic := parseDynamicAutomationCapability(`{"capabilities":{"automation":{"features":["refund"],"add_features":["refund_request","refund"]}}}`)
	out := mergeAutomationCapabilities(cap, dynamic)
	if featureAllowedByCapability(out, "refund", false) {
		t.Fatal("stale instance enabled refund")
	}
}
