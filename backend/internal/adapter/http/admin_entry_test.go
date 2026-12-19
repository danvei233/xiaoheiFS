package http_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
	"xiaoheiplay/internal/testutilhttp"
)

func TestAdminEntry(t *testing.T) {
	e := testutilhttp.NewTestEnv(t, false)
	a := issueSettingsAdminToken(t, e)
	user := testutil.CreateUser(t, e.Repo, "entryuser", "entry@example.com", "pass")
	u := testutil.IssueJWT(t, e.JWTSecret, user.ID, "user", time.Hour)
	for _, path := range []string{"", "customPortal77"} {
		if err := e.Repo.UpsertSetting(context.Background(), domain.Setting{Key: "admin_path", ValueJSON: path}); err != nil {
			t.Fatal(err)
		}
		want := path
		if want == "" {
			want = "admin"
		}
		for _, token := range []string{a, u} {
			r := testutil.DoJSON(t, e.Router, "GET", "/api/v1/me", nil, token)
			if r.Code != 200 || strings.Contains(r.Body.String(), `"admin_path":"`+want+`"`) != (token == a) || token == u && strings.Contains(r.Body.String(), "admin_path") {
				t.Errorf("wrong admin entry, admin=%v status=%d", token == a, r.Code)
			}
		}
		login := func(p string) int {
			return testutil.DoJSON(t, e.Router, "POST", "/admin/api/v1/auth/login", map[string]any{"username": "admin-settings", "password": "pass", "admin_path": p}, "").Code
		}
		if code := login(want); code != 200 {
			t.Errorf("login %s: %d", want, code)
		}
		if path != "" && login("admin") == 200 {
			t.Error("default route accepted despite custom setting")
		}
	}
}
