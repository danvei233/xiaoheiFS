package http_test

import (
	"testing"
	"time"
	"xiaoheiplay/internal/testutil"
	"xiaoheiplay/internal/testutilhttp"
)

func TestSystemUpdateAccess(t *testing.T) {
	env := testutilhttp.NewTestEnv(t, false)
	groupID := ensureAdminGroup(t, env)
	token := func(name string) string {
		a := testutil.CreateAdmin(t, env.Repo, name, name+"@example.invalid", "pass", groupID)
		return testutil.IssueJWT(t, env.JWTSecret, a.ID, "admin", time.Hour)
	}
	root, second := token("primary"), token("secondary")
	const path = "/admin/api/v1/system-update/"
	for _, key := range []string{"", second, root} {
		rec := testutil.DoJSON(t, env.Router, "GET", path+"status", nil, key)
		if key == root && rec.Code != 200 || key != root && rec.Code != 401 && rec.Code != 403 {
			t.Fatalf("status %d %s", rec.Code, rec.Body.String())
		}
	}
	for _, a := range []string{"settings", "install", "rollback"} {
		in := map[string]any{"action": a, "code": "123456"}
		if a == "settings" {
			in["settings"] = map[string]any{"source": "auto", "channel": "release", "auto": true}
		} else {
			in["tag"] = "v1.1.0"
		}
		if a == "rollback" {
			in["backup"] = "task-1"
		}
		rec := testutil.DoJSON(t, env.Router, "POST", path+"action", in, root)
		if rec.Code != 403 {
			t.Fatalf("%s missing second factor: %d %s", a, rec.Code, rec.Body.String())
		}
	}
}
