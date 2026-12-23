package http_test

import (
	"encoding/json"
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

func TestMaintenanceApprovalIsolation(t *testing.T) {
	env := testutilhttp.NewTestEnv(t, false)
	u := testutil.CreateAdmin(t, env.Repo, "maint-adm", "maint@example.com", "pass", ensureAdminGroup(t, env))
	type obj = map[string]any
	call := func(method, path, token string, body obj, want int) obj {
		t.Helper()
		r := testutil.DoJSON(t, env.Router, method, "/admin/api/v1/"+path, body, token)
		if r.Code != want {
			t.Fatalf("%s got %d want %d", path, r.Code, want)
		}
		var result obj
		if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	login := func(client string) string {
		return call("POST", "auth/login", "", obj{"username": u.Username, "password": "pass", "client": client}, 200)["access_token"].(string)
	}
	phone, web, other := login("admin_app"), login("web"), login("web")
	const base = "operation-auth/"
	status := func(key string) bool { return call("GET", base+"status", key, nil, 200)["verified"] == true }
	if !status(phone) || status(web) {
		t.Fatal("native session isolation")
	}
	for _, method := range []string{"push", "qr"} {
		ch := call("POST", base+"start", web, obj{"method": method}, 200)
		id := ch["id"]
		if method == "qr" {
			scan := call("POST", "auth/approval/scan", phone, obj{"id": id}, 200)
			if scan["purpose"] != "maintenance" {
				t.Fatal("missing purpose")
			}
		}
		poll := obj{"id": id, "poll_token": ch["poll_token"]}
		decision := obj{"id": id, "decision": "approve"}
		call("POST", "auth/approval/decision", phone, decision, 403)
		decision["purpose"] = "maintenance"
		call("POST", "auth/approval/decision", phone, decision, 200)
		call("POST", "auth/approval/result", "", poll, 403)
		call("POST", base+"result", other, poll, 403)
		result := call("POST", base+"result", web, poll, 200)
		if result["status"] != "approved" || result["access_token"] != nil || status(other) || !status(web) {
			t.Fatal("invalid grant")
		}
		call("POST", base+"result", web, poll, 403)
	}
	action := obj{"action": "settings", "settings": obj{"source": "auto", "channel": "release", "auto": true}}
	call("POST", "system-update/action", other, action, 403)
	call("POST", "system-update/action", web, action, 202)
}

func TestNativeMaintenanceSettings(t *testing.T) {
	env := testutilhttp.NewTestEnv(t, false)
	u := testutil.CreateAdmin(t, env.Repo, "maint-native", "native@example.com", "pass", ensureAdminGroup(t, env))
	auth := approvalPost(t, env.Router, "login", "", approvalJSON{"username": u.Username, "password": "pass", "client": "admin_app"}, 200)
	action := approvalJSON{"action": "settings", "settings": approvalJSON{"source": "auto", "channel": "release", "auto": true}}
	rec := testutil.DoJSON(t, env.Router, "POST", "/admin/api/v1/system-update/action", action, auth["access_token"].(string))
	if rec.Code != 202 {
		t.Fatalf("native settings returned %d", rec.Code)
	}
}
