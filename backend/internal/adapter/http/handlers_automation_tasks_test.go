package http_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/permissions"
	"xiaoheiplay/internal/testutil"
	"xiaoheiplay/internal/testutilhttp"
)

func TestAutomationTaskRoutes(t *testing.T) {
	env := testutilhttp.NewTestEnv(t, false)
	ctx := context.Background()
	user := testutil.CreateUser(t, env.Repo, "taskowner", "owner@example.com", "pass")
	other := testutil.CreateUser(t, env.Repo, "taskother", "other@example.com", "pass")
	inst := domain.VPSInstance{UserID: user.ID, Name: "task", AutomationInstanceID: "100"}
	if e := env.Repo.CreateInstance(ctx, &inst); e != nil {
		t.Fatal(e)
	}
	op := domain.InstanceOperation{AutomationTask: domain.AutomationTask{UserID: user.ID, VPSID: inst.ID, Kind: "operation", Status: "verifying", Action: "restore_snapshot", UpstreamTaskID: "private-id", Controller: "private-controller", RequestID: "private-request"}, HostID: 100}
	if e := env.Repo.BeginOperation(ctx, &op); e != nil {
		t.Fatal(e)
	}
	owner := testutil.IssueJWT(t, env.JWTSecret, user.ID, "user", time.Hour)
	path := "/api/v1/vps/" + testutil.Itoa(inst.ID) + "/tasks"
	rec := testutil.DoJSON(t, env.Router, "GET", path, nil, owner)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "restore_snapshot") || strings.Contains(rec.Body.String(), "private-") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if got := testutil.DoJSON(t, env.Router, "GET", path, nil, testutil.IssueJWT(t, env.JWTSecret, other.ID, "user", time.Hour)); got.Code != 404 {
		t.Fatal(got.Code)
	}
	base := "/admin/api/v1/automation-tasks"
	if code, _ := permissions.InferPermissionCode("GET", base); code != "audit_log.view" {
		t.Fatal(code)
	}
	if code, _ := permissions.InferPermissionCode("POST", base+"/:kind/:id/recheck"); code != "vps.update" {
		t.Fatal(code)
	}
	if got := testutil.DoJSON(t, env.Router, "GET", base, nil, owner); got.Code == 200 {
		t.Fatal("user admin access")
	}
	admin := testutil.CreateAdmin(t, env.Repo, "adminops", "adminops@example.com", "pass", ensureAdminGroup(t, env))
	token := testutil.IssueJWT(t, env.JWTSecret, admin.ID, "admin", time.Hour)
	if got := testutil.DoJSON(t, env.Router, "GET", base+"?kind=operation&status=verifying", nil, token); got.Code != 200 || !strings.Contains(got.Body.String(), "private-id") || !strings.Contains(got.Body.String(), "private-controller") || !strings.Contains(got.Body.String(), "private-request") {
		t.Fatal(got.Code, got.Body.String())
	}
	if got := testutil.DoJSON(t, env.Router, "POST", base+"/operation/"+testutil.Itoa(op.ID)+"/recheck", nil, token); got.Code != 200 {
		t.Fatal(got.Code, got.Body.String())
	}
}
