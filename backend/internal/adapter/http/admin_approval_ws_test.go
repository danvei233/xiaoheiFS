package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"xiaoheiplay/internal/testutil"
	"xiaoheiplay/internal/testutilhttp"
)

type approvalJSON = map[string]any

const approvalBase = "/admin/api/v1/auth/"

func approvalPost(t *testing.T, router http.Handler, path, token string, body approvalJSON, status int) approvalJSON {
	t.Helper()
	w := testutil.DoJSON(t, router, "POST", approvalBase+path, body, token)
	if w.Code != status {
		t.Fatalf("%s: got %d want %d", path, w.Code, status)
	}
	var v approvalJSON
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestAdminApprovalLegacyMobile(t *testing.T) {
	e := testutilhttp.NewTestEnv(t, false)
	u := testutil.CreateAdmin(t, e.Repo, "legacy-mobile", "legacy-mobile@example.com", "pass", ensureAdminGroup(t, e))
	u.TOTPEnabled = true
	u.TOTPSecretEnc = "JBSWY3DPEHPK3PXP"
	if err := e.Repo.UpdateUser(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	if err := e.AdminSvc.UpdateSetting(t.Context(), 1, "auth_2fa_enabled", "true"); err != nil {
		t.Fatal(err)
	}
	issue := func(kind string, days, mfa int, marker bool, now time.Time) string {
		c := jwt.MapClaims{"role": "admin", "type": kind, "user_id": u.ID, "iat": float64(now.UnixNano()) / 1e9, "exp": now.Add(time.Duration(days) * 24 * time.Hour).Unix(), "mfa": mfa}
		if marker {
			c["admin_app"] = ""
		}
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(e.JWTSecret))
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	// Leave a clear boundary between the previous account update and token issuance.
	stored, err := e.Repo.GetUserByID(t.Context(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Until(stored.UpdatedAt.Add(2 * time.Millisecond)))
	now := time.Now()
	old := issue("access", 1, 1, false, now)
	if got := approvalPost(t, e.Router, "approval/pending", old, approvalJSON{}, 401); got["code"] != "approval_refresh_required" {
		t.Fatal("missing refresh signal")
	}
	refresh := func(raw string) string {
		v := approvalPost(t, e.Router, "refresh", "", approvalJSON{"refresh_token": raw}, 200)
		return v["access_token"].(string)
	}
	for _, raw := range []string{issue("refresh", 7, 1, false, now), issue("refresh", 120, 0, false, now), issue("refresh", 120, 1, true, now), issue("refresh", 120, 1, false, now.Add(-time.Hour))} {
		approvalPost(t, e.Router, "approval/pending", refresh(raw), approvalJSON{}, 403)
	}
	phone := refresh(issue("refresh", 120, 1, false, now))
	approvalPost(t, e.Router, "approval/pending", phone, approvalJSON{}, 200)
	qr := approvalPost(t, e.Router, "approval/qr", "", approvalJSON{"admin_path": "admin"}, 200)
	for range 2 {
		approvalPost(t, e.Router, "approval/scan", phone, approvalJSON{"id": qr["id"]}, 200)
	}
	approvalPost(t, e.Router, "approval/decision", phone, approvalJSON{"id": qr["id"], "decision": "approve"}, 200)
}

func TestAdminApprovalWebSocket(t *testing.T) {
	e := testutilhttp.NewTestEnv(t, false)
	u := testutil.CreateAdmin(t, e.Repo, "ws-admin", "ws@example.com", "pass", ensureAdminGroup(t, e))
	s := httptest.NewServer(e.Router)
	defer s.Close()
	url := "ws" + strings.TrimPrefix(s.URL, "http") + approvalBase + "approval/ws"
	login := func(client string) string {
		return approvalPost(t, e.Router, "login", "", approvalJSON{"username": u.Username, "password": "pass", "client": client}, 200)["access_token"].(string)
	}
	dial := func(token string, expected int) *websocket.Conn {
		h := http.Header{}
		if token != "" {
			h.Set("Authorization", "Bearer "+token)
		}
		c, res, err := websocket.DefaultDialer.Dial(url, h)
		if res == nil || res.StatusCode != expected {
			t.Fatalf("unexpected handshake: %v %v", res, err)
		}
		if c != nil {
			t.Cleanup(func() { c.Close() })
		}
		return c
	}
	dial("", 403)
	dial(login("web"), 403)
	phone := login("admin_app")
	ws := dial(phone, 101)
	read := func(conn *websocket.Conn, want any) {
		t.Helper()
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var msg approvalJSON
		if err := conn.ReadJSON(&msg); err != nil {
			t.Fatal(err)
		}
		if msg["type"] != "approval.sync" || msg["server_time"] == nil {
			t.Fatal("missing sync")
		}
		if want == nil {
			if v, ok := msg["pending"]; !ok || v != nil {
				t.Fatal("expected empty")
			}
			return
		}
		req := msg["pending"].(map[string]any)
		if req["id"] != want || req["number"] == nil || req["poll_token"] != nil {
			t.Fatal("invalid push")
		}
	}
	read(ws, nil)
	push := approvalPost(t, e.Router, "login", "", approvalJSON{"username": u.Username, "password": "pass", "app_approval": true}, 200)
	read(ws, push["id"])
	ws2 := dial(phone, 101)
	read(ws2, push["id"])
	approvalPost(t, e.Router, "approval/result", "", approvalJSON{"id": push["id"], "poll_token": push["poll_token"], "cancel": true}, 200)
	read(ws, nil)
	read(ws2, nil)
	// A different account must not wake the first pair with its data.
	other := testutil.CreateAdmin(t, e.Repo, "ws-other", "other@example.com", "pass", ensureAdminGroup(t, e))
	otherLogin := approvalPost(t, e.Router, "login", "", approvalJSON{"username": other.Username, "password": "pass", "client": "admin_app"}, 200)
	otherWS := dial(otherLogin["access_token"].(string), 101)
	read(otherWS, nil)

	otherPush := approvalPost(t, e.Router, "login", "", approvalJSON{"username": other.Username, "password": "pass", "app_approval": true}, 200)
	read(otherWS, otherPush["id"])
	decision := approvalJSON{"id": otherPush["id"], "decision": "deny"}
	wrong := approvalPost(t, e.Router, "approval/decision", phone, decision, 403)
	if wrong["code"] != "approval_mismatch" {
		t.Fatal("wrong administrator was not distinguished")
	}
	approvalPost(t, e.Router, "approval/decision", otherLogin["access_token"].(string), decision, 200)
	read(otherWS, nil)

	// A cancelled request can't be revived by a delayed confirmation.
	gone := approvalPost(t, e.Router, "approval/decision", otherLogin["access_token"].(string), approvalJSON{"id": push["id"], "decision": "approve"}, 403)
	if gone["code"] != "approval_inactive" {
		t.Fatal("missing cancelled response")
	}
}
