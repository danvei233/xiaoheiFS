package vps_test

import (
	"context"
	"errors"
	"testing"
	"time"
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

type deletionFake struct {
	testutil.FakeAutomationClient
	deleted bool
}

func (f *deletionFake) ControllerID() string { return "lightboat/default" }
func (f *deletionFake) LookupTask(_ context.Context, host int64, id, req string) (shared.TaskReceipt, error) {
	if host != 52 || id != "999" || req == "" {
		return shared.TaskReceipt{}, errors.New("wrong task")
	}
	return shared.TaskReceipt{HostID: host, Action: "delete", ID: id, Status: "succeeded", Deleted: f.deleted}, nil
}
func TestDeleteWaitsForConfirmation(t *testing.T) {
	_, r := testutil.NewTestDB(t, false)
	ctx := context.Background()
	i := domain.VPSInstance{Name: "test", AutomationInstanceID: "52", UserID: 1, Status: domain.VPSStatusStopped}
	if e := r.CreateInstance(ctx, &i); e != nil {
		t.Fatal(e)
	}
	c := &deletionFake{}
	svc := vps.NewService(r, &testutil.FakeAutomationResolver{Client: c}, nil)
	done, e := vps.SubmitOperation(ctx, r, c, i, "delete", nil, func(call context.Context) error {
		shared.RecordReceipt(call, "999", "pending")
		return nil
	})
	if done || e != nil {
		t.Fatal("premature removal", e)
	}
	rows, _, e := r.ListAutomationTasks(ctx, domain.TaskFilter{VPSID: i.ID, Limit: 1})
	if e != nil || len(rows) != 1 {
		t.Fatal(rows, e)
	}
	for _, confirmed := range []bool{false, true} {
		c.deleted = confirmed
		if e := r.RecheckAutomationTask(ctx, "operation", rows[0].ID); e != nil {
			t.Fatal(e)
		}
		if e := svc.ProcessAutomationTasks(ctx, 1); e != nil {
			t.Fatal(e)
		}
		if _, e := r.GetInstance(ctx, i.ID); errors.Is(e, domain.ErrNotFound) != confirmed {
			t.Fatalf("deleted=%v err=%v", confirmed, e)
		}
	}
}

func TestRenewAndDeleteExcludeEachOther(t *testing.T) {
	ctx := t.Context()
	_, r := testutil.NewTestDB(t, false)
	past := time.Now().Add(-48 * time.Hour)
	i := domain.VPSInstance{UserID: 1, Name: "expired", AutomationInstanceID: "52", ExpireAt: &past}
	if err := r.CreateInstance(ctx, &i); err != nil {
		t.Fatal(err)
	}
	i, _ = r.GetInstance(ctx, i.ID)
	c := &deletionFake{}
	op := domain.InstanceOperation{AutomationTask: domain.AutomationTask{VPSID: i.ID, Action: "renew", Status: "running"}}
	if err := r.BeginOperation(ctx, &op); err != nil {
		t.Fatal(err)
	}
	remove := func() error {
		_, err := vps.SubmitOperation(ctx, r, c, i, "delete", nil, func(context.Context) error { t.Fatal("deleted after renewal"); return nil })
		return err
	}
	if err := remove(); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
	future := time.Now().Add(24 * time.Hour)
	if err := r.UpdateInstanceExpireAt(ctx, i.ID, future); err != nil {
		t.Fatal(err)
	}
	op.Status = "done"
	if err := r.SaveOperation(ctx, op); err != nil {
		t.Fatal(err)
	}
	if err := remove(); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
}
