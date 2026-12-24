package http_test

import (
	"encoding/json"
	"strings"
	"testing"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
	"xiaoheiplay/internal/testutilhttp"
)

func TestAdminApprovalFlow(t *testing.T) {
	env := testutilhttp.NewTestEnv(t, false)
	gid := ensureAdminGroup(t, env)
	u := testutil.CreateAdmin(t, env.Repo, "app-approve", "app-approve@example.com", "pass", gid)
	u.TOTPEnabled = true
	u.TOTPSecretEnc = "JBSWY3DPEHPK3PXP"
	if err := env.Repo.UpdateUser(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	if err := env.AdminSvc.UpdateSetting(t.Context(), 1, "auth_2fa_enabled", "true"); err != nil {
		t.Fatal(err)
	}
	type obj = map[string]any
	call := func(path, token string, body obj, want int) obj {
		t.Helper()
		rec := testutil.DoJSON(t, env.Router, "POST", "/admin/api/v1/auth/"+path, body, token)
		if rec.Code != want {
			t.Fatalf("%s got %d want %d", path, rec.Code, want)
		}
		var out obj
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	creds := obj{"username": u.Username, "password": "pass", "client": "admin_app"}
	locked := call("login", "", creds, 200)["access_token"].(string)
	call("approval/pending", locked, obj{}, 403)
	call("approval/pending", "expired", obj{}, 401)
	app := call("2fa/unlock", locked, obj{"totp_code": generateCurrentTOTPCode(t, u.TOTPSecretEnc)}, 200)
	phone := call("refresh", "", obj{"refresh_token": app["refresh_token"]}, 200)["access_token"].(string)
	call("approval/qr", "", obj{"admin_path": "incorrect"}, 403)
	qr := call("approval/qr", "", obj{"admin_path": "admin"}, 200)
	id := qr["id"]
	poll := obj{"id": id, "poll_token": qr["poll_token"]}
	approve := obj{"id": id, "decision": "approve"}
	call("approval/decision", phone, approve, 403)
	call("approval/scan", locked, obj{"id": id}, 403)
	scan := call("approval/scan", phone, obj{"id": id}, 200)
	if scan["number"] != qr["number"] || scan["poll_token"] != nil {
		t.Fatal("invalid scan details")
	}
	call("approval/decision", phone, approve, 200)
	call("approval/result", "", obj{"id": id, "poll_token": strings.Repeat("0", 64)}, 403)
	login := call("approval/result", "", poll, 200)
	if login["mfa_unlocked"] != true || login["mfa_required"] != false || login["access_token"] == nil {
		t.Fatal("QR did not unlock")
	}
	web := login["access_token"].(string)
	call("approval/pending", web, obj{}, 403)
	if rec := testutil.DoJSON(t, env.Router, "GET", "/admin/api/v1/profile", nil, web); rec.Code != 200 {
		t.Fatalf("profile after QR: %d", rec.Code)
	}
	call("approval/result", "", poll, 403)
	call("approval/decision", phone, approve, 403)
	challenge := call("approval/request", locked, obj{"admin_path": "admin"}, 200)
	call("approval/request", locked, obj{"admin_path": "admin"}, 429)
	pending := call("approval/pending", phone, obj{}, 200)
	if pending["id"] != challenge["id"] || pending["poll_token"] != nil {
		t.Fatal("invalid pending")
	}
	call("approval/decision", phone, obj{"id": challenge["id"], "decision": "deny"}, 200)
	rejected := call("approval/result", "", obj{"id": challenge["id"], "poll_token": challenge["poll_token"]}, 200)
	if rejected["status"] != "denied" || rejected["access_token"] != nil {
		t.Fatal("denied request granted access")
	}
	qr = call("approval/qr", "", obj{"admin_path": "admin"}, 200)
	call("approval/scan", phone, obj{"id": qr["id"]}, 200)
	call("approval/decision", phone, obj{"id": qr["id"], "decision": "approve"}, 200)
	if err := env.Repo.UpdateUserPassword(t.Context(), u.ID, "changed"); err != nil {
		t.Fatal(err)
	}
	call("approval/pending", phone, obj{}, 403)
	if err := env.Repo.UpdateUserPassword(t.Context(), u.ID, u.PasswordHash); err != nil {
		t.Fatal(err)
	}
	u.Status = domain.UserStatusDisabled
	if err := env.Repo.UpdateUser(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	call("approval/result", "", obj{"id": qr["id"], "poll_token": qr["poll_token"]}, 403)
}

func TestAdminAppLoginWithoutTOTP(t *testing.T) {
	env := testutilhttp.NewTestEnv(t, false)
	u := testutil.CreateAdmin(t, env.Repo, "mobile-push", "push@example.com", "pass", ensureAdminGroup(t, env))
	type obj = map[string]any
	post := func(path, token string, in obj) obj {
		t.Helper()
		res := testutil.DoJSON(t, env.Router, "POST", "/admin/api/v1/auth/"+path, in, token)
		if res.Code != 200 {
			t.Fatalf("%s code %d", path, res.Code)
		}
		var out obj
		if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	app := post("login", "", obj{"username": u.Username, "password": "pass", "client": "admin_app"})["access_token"].(string)
	browser := post("login", "", obj{"username": u.Username, "password": "pass", "app_approval": true})
	if browser["access_token"] != nil || browser["id"] == nil {
		t.Fatal("unexpected login before approval")
	}
	pending := post("approval/pending", app, obj{"wait": true})
	if pending["id"] != browser["id"] {
		t.Fatal("pending request missing")
	}
	post("approval/decision", app, obj{"id": pending["id"], "decision": "approve"})
	res := post("approval/result", "", obj{"id": browser["id"], "poll_token": browser["poll_token"]})
	if res["access_token"] == nil || res["status"] != "approved" {
		t.Fatal("approval did not issue browser session")
	}
}
