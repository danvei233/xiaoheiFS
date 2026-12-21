package upstream

import (
	"context"
	"testing"
	p "xiaoheiplay/plugin/v1"
)

type fixture struct {
	p.UnimplementedAutomationServiceServer
}

func (*fixture) CreateInstance(ctx context.Context, r *p.CreateInstanceRequest) (*p.CreateInstanceResponse, error) {
	return &p.CreateInstanceResponse{InstanceId: r.LineId*100 + r.ImageId}, nil
}
func (*fixture) Rebuild(ctx context.Context, r *p.RebuildRequest) (*p.OperationResult, error) {
	return &p.OperationResult{Ok: r.InstanceId == 212 && r.ImageId == 12}, nil
}
func TestScopedCatalog(t *testing.T) {
	c := connector{AutomationServiceServer: &fixture{}, space: 3}
	ctx := context.Background()
	r, e := c.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: 3*span + 2, ImageId: 3*span + 12})
	if e != nil || r.InstanceId != 212 {
		t.Fatal(r, e)
	}
	ok, e := c.Rebuild(ctx, &p.RebuildRequest{InstanceId: 212, ImageId: 3*span + 12})
	if e != nil || !ok.Ok {
		t.Fatal(ok, e)
	}
	if _, e = c.Rebuild(ctx, &p.RebuildRequest{InstanceId: 212, ImageId: 2*span + 12}); e == nil {
		t.Fatal("accepted foreign image")
	}
	c.space = 0
	r, e = c.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: 2, ImageId: 12})
	if e != nil || r.InstanceId != 212 {
		t.Fatal(r, e)
	}
}
