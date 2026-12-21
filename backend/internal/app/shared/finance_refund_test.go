package shared

import (
	"context"
	"testing"
)

type guardedRefundClient struct {
	AutomationClient
	allow bool
}

func (c guardedRefundClient) VPSRefundAllowed(context.Context) bool { return c.allow }

type guardedResolver struct{ cli AutomationClient }

func (r guardedResolver) ClientForGoodsType(context.Context, int64) (AutomationClient, error) {
	return r.cli, nil
}
func TestRefundAccess(t *testing.T) {
	for _, allow := range []bool{false, true} {
		r := guardedResolver{guardedRefundClient{allow: allow}}
		if err := CheckVPSRefund(t.Context(), r, 7); (err == nil) != allow {
			t.Error(allow, err)
		}
	}
	if CheckVPSRefund(t.Context(), nil, 7) == nil || CheckVPSRefund(t.Context(), guardedResolver{}, 7) == nil {
		t.Fatal("unknown binding allowed")
	}
}
