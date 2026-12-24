package adminvps_test

import (
	"context"
	"encoding/json"
	"testing"
	"xiaoheiplay/internal/app/adminvps"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestRefreshManualVPS(t *testing.T) {
	_, r := testutil.NewTestDB(t, false)
	ctx := context.Background()
	i := domain.VPSInstance{Name: "manual", AutomationInstanceID: "52", UserID: 1, Status: domain.VPSStatusProvisioning, AccessInfoJSON: `{"os_password":"existing","extra":true}`}
	if e := r.CreateInstance(ctx, &i); e != nil {
		t.Fatal(e)
	}
	c := &testutil.FakeAutomationClient{HostInfo: map[int64]shared.AutomationHostInfo{52: {HostID: 52, State: 2, RemoteIP: "example.test:22", CPU: 2}}}
	svc := adminvps.NewService(r, &testutil.FakeAutomationResolver{Client: c}, nil, nil, nil, nil)
	out, e := svc.Refresh(ctx, 1, i.ID)
	var access map[string]any
	if e != nil || json.Unmarshal([]byte(out.AccessInfoJSON), &access) != nil || access["remote_ip"] != "example.test:22" || access["os_password"] != "existing" || access["extra"] != true || out.CPU != 2 {
		t.Fatalf("refresh failed: %v", e)
	}
	c.HostInfo[52] = shared.AutomationHostInfo{HostID: 52, State: 11}
	failed, e := svc.Refresh(ctx, 1, i.ID)
	if e != nil || failed.Status != "failed" || failed.AccessInfoJSON != out.AccessInfoJSON {
		t.Fatalf("unexpected failed state: %v %v", failed.Status, e)
	}
}
