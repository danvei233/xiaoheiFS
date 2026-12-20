package vps_test

import (
	"context"
	"errors"
	"testing"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/app/vps"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

type restoreFake struct {
	testutil.FakeAutomationClient
	calls  int
	result string
}

func (f *restoreFake) RestoreSnapshot(ctx context.Context, host, snapshot int64) error {
	f.calls++
	shared.RecordReceipt(ctx, "873", "pending")
	return nil
}
func (f *restoreFake) QueryTask(ctx context.Context, host int64, id string) (shared.TaskReceipt, error) {
	if host != 52 || id != "873" {
		return shared.TaskReceipt{}, errors.New("bad identifier")
	}
	return shared.TaskReceipt{ID: id, Status: f.result}, nil
}
func TestReconcileRestore(t *testing.T) {
	_, r := testutil.NewTestDB(t, false)
	ctx := context.Background()
	i := domain.VPSInstance{Name: "manual", AutomationInstanceID: "52", UserID: 1, Status: domain.VPSStatusStopped}
	if e := r.CreateInstance(ctx, &i); e != nil {
		t.Fatal(e)
	}
	c := &restoreFake{result: "pending"}
	svc := vps.NewService(r, &testutil.FakeAutomationResolver{Client: c}, nil)
	if e := svc.RestoreSnapshot(ctx, i, 7); e != nil {
		t.Fatal(e)
	}
	if e := svc.RestoreSnapshot(ctx, i, 7); e == nil {
		t.Fatal("duplicate restore allowed")
	}
	filter := domain.TaskFilter{UserID: 1, VPSID: i.ID, Limit: 10}
	check := func(status string) int64 {
		rows, total, e := r.ListAutomationTasks(ctx, filter)
		if e != nil || total != 1 || len(rows) != 1 || rows[0].Status != status || rows[0].UpstreamTaskID != "873" || rows[0].CreatedAt.IsZero() {
			t.Fatalf("want %s, got %+v, %d, err %v", status, rows, total, e)
		}
		return rows[0].ID
	}
	id := check("verifying")
	for _, state := range []string{"pending", "failed"} {
		c.result = state
		if e := r.RecheckAutomationTask(ctx, "operation", id); e != nil {
			t.Fatal(e)
		}
		if e := svc.ProcessAutomationTasks(ctx, 10); e != nil {
			t.Fatal(e)
		}
		if state == "pending" {
			check("verifying")
		}
	}
	check("failed")
	if c.calls != 1 {
		t.Fatal("replayed restore")
	}
	if e := r.RecheckAutomationTask(ctx, "operation", id); e == nil {
		t.Fatal("terminal task reopened")
	}
	filter.UserID = 2
	if _, total, e := r.ListAutomationTasks(ctx, filter); e != nil || total != 0 {
		t.Fatal("leaked task", e)
	}
}
