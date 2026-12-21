package order

import (
	"testing"
	"xiaoheiplay/internal/app/shared"
)

func TestProxyHostIdentity(t *testing.T) {
	for _, tc := range []struct {
		controller, id string
		want           bool
	}{
		{"xiaohei_proxy/alpha", "xh-create:8:1", true},
		{"mofang_openapi/beta", "zjmf-invoice:7", true},
		{"mofang_openapi/beta", "xh-create:8:1", false},
		{"lightboat/default", "zjmf-invoice:7", false},
		{"xiaohei_proxy/alpha", "", false},
	} {
		receipt := shared.TaskReceipt{Controller: tc.controller, ID: tc.id}
		result := shared.TaskReceipt{ID: tc.id, HostID: 42, Status: "succeeded"}
		if proxyHostConfirmed(receipt, result, 42, 42) != tc.want {
			t.Errorf("unexpected identity for %s %s", tc.controller, tc.id)
		}
		if proxyHostConfirmed(receipt, result, 43, 42) || proxyHostConfirmed(receipt, result, 42, 43) {
			t.Error("different host must not match")
		}
		result.ID += "1"
		if proxyHostConfirmed(receipt, result, 42, 42) {
			t.Error("different receipt must not match")
		}
	}
}
