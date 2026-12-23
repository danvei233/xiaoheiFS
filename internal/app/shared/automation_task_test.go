package shared_test

import (
	"context"
	"errors"
	"testing"
	s "xiaoheiplay/internal/app/shared"
)

type reader struct {
	s.AutomationClient
	calls  int
	result s.TaskReceipt
}

func (*reader) ControllerID() string { return "lightboat/default" }
func (r *reader) LookupTask(_ context.Context, h int64, id, request string) (s.TaskReceipt, error) {
	r.calls++
	if request != "lost" || id != "" || h != 123 {
		return s.TaskReceipt{}, errors.New("wrong query")
	}
	return r.result, nil
}
func TestQueryByRequestOnly(t *testing.T) {
	r := &reader{result: s.TaskReceipt{HostID: 123, ID: "99", Action: "elastic_update", Status: "succeeded"}}
	q := s.TaskReceipt{Controller: r.ControllerID(), RequestID: "lost", Action: "elastic_update"}
	resolve := func() s.TaskReceipt { v, _ := s.ResolveTask(context.Background(), r, 123, q); return v }
	if v := resolve(); v.Status != "succeeded" || v.ID != "99" {
		t.Fatal(v)
	}
	r.result.HostID = 222
	if resolve().Status != "unknown" {
		t.Fatal("wrong host")
	}
	r.result.HostID = 123
	r.result.Action = "reboot"
	if resolve().Status != "unknown" {
		t.Fatal("wrong operation")
	}
	q.Controller = "other"
	if resolve().Status != "unknown" || r.calls != 3 {
		t.Fatal("queried another controller")
	}
}
func TestActualConfigUnits(t *testing.T) {
	var r s.TaskReceipt
	if err := r.DecodeActual(`{"source":"controller","memory_mb":1024,"bandwidth":0}`); err != nil {
		t.Fatal(err)
	}
	one, zero := 1, 0
	q := s.AutomationElasticUpdateRequest{MemoryGB: &one, Bandwidth: &zero}
	if !r.Actual.Matches(q) {
		t.Fatal("1 GiB and unlimited bandwidth")
	}
	q.CPU = &one
	if r.Actual.Matches(q) {
		t.Fatal("missing CPU accepted")
	}
	q.CPU = nil
	one = 1024
	if r.Actual.Matches(q) {
		t.Fatal("incorrect unit accepted")
	}
}
