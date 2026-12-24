package http_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"

	adapterhttp "xiaoheiplay/internal/adapter/http"
	"xiaoheiplay/internal/adapter/repo/core"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/pkg/config"
	"xiaoheiplay/internal/pkg/db"
	"xiaoheiplay/internal/testutil"
)

func TestInstallRun_SQLite_FullFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmp := chdirTemp(t)
	lockPath := filepath.Join(tmp, "install.lock")

	adapterhttp.SetInstallLockPathForTest(lockPath)
	t.Cleanup(func() { adapterhttp.SetInstallLockPathForTest("") })

	activations := 0
	server := adapterhttp.NewInstallBootstrapServer("test-secret", func() {
		if _, err := os.Stat(lockPath); err != nil {
			t.Fatalf("activation before install lock: %v", err)
		}
		activations++
	})
	sqlitePath := filepath.Join(tmp, "data", "install.db")
	payload := map[string]any{
		"db": map[string]any{
			"type": "sqlite",
			"path": sqlitePath,
		},
		"site": map[string]any{
			"name":       "Install Test",
			"admin_path": "installerBackend88",
			"url":        "http://localhost:8080",
		},
		"admin": map[string]any{
			"username": "installer_admin",
			"password": "password123",
		},
	}

	recCheck := testutil.DoJSON(t, server.Engine, "POST", "/api/v1/install/db/check", map[string]any{
		"db": map[string]any{"type": "sqlite", "path": sqlitePath},
	}, "")
	if recCheck.Code != 200 {
		t.Fatalf("db check status=%d body=%s", recCheck.Code, recCheck.Body.String())
	}

	rec := testutil.DoJSON(t, server.Engine, "POST", "/api/v1/install", payload, "")
	if rec.Code != 200 {
		t.Fatalf("install status=%d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		OK          bool   `json:"ok"`
		ConfigFile  string `json:"config_file"`
		RestartNeed bool   `json:"restart_required"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode install response: %v", err)
	}
	if !resp.OK {
		t.Fatalf("install response not ok: %s", rec.Body.String())
	}
	if resp.RestartNeed {
		t.Fatalf("sqlite installer should activate without a manual restart")
	}
	if strings.TrimSpace(resp.ConfigFile) == "" {
		t.Fatalf("install response missing config_file")
	}

	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("install lock not created: %v", err)
	}

	cfgRaw, err := os.ReadFile(resp.ConfigFile)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var cfg map[string]any
	if err := yaml.Unmarshal(cfgRaw, &cfg); err != nil {
		t.Fatalf("parse config yaml: %v", err)
	}
	dbCfg, ok := cfg["db"].(map[string]any)
	if !ok {
		t.Fatalf("config missing db section: %v", cfg)
	}
	if strings.TrimSpace(asString(dbCfg["type"])) != "sqlite" {
		t.Fatalf("unexpected db.type: %v", dbCfg["type"])
	}
	if strings.TrimSpace(asString(dbCfg["path"])) != sqlitePath {
		t.Fatalf("unexpected db.path: %v", dbCfg["path"])
	}

	conn, err := db.Open(config.Config{DBType: "sqlite", DBPath: sqlitePath})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = conn.SQL.Close() })
	r := repo.NewGormRepo(conn.Gorm)
	setting, err := r.GetSetting(context.Background(), "admin_path")
	if err != nil || setting.ValueJSON != "installerBackend88" {
		t.Fatalf("custom admin path not persisted: %v, got %q", err, setting.ValueJSON)
	}
	admin, err := r.GetUserByUsernameOrEmail(context.Background(), "installer_admin")
	if err != nil {
		t.Fatalf("query admin: %v", err)
	}
	if admin.Role != "admin" || admin.Status != "active" {
		t.Fatalf("unexpected admin role/status: %+v", admin)
	}

	_, total, err := r.ListCMSPosts(context.Background(), shared.CMSPostFilter{PublishedOnly: true, Lang: "zh-CN", Limit: 20})
	if err != nil || total != 16 {
		t.Fatalf("installed portal articles: got %d, err=%v", total, err)
	}

	recStatus := testutil.DoJSON(t, server.Engine, "GET", "/api/v1/install/status", nil, "")
	if recStatus.Code != 200 {
		t.Fatalf("status code=%d body=%s", recStatus.Code, recStatus.Body.String())
	}
	var statusResp struct {
		Installed bool  `json:"installed"`
		Ready     *bool `json:"ready"`
	}
	if err := json.Unmarshal(recStatus.Body.Bytes(), &statusResp); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if !statusResp.Installed || statusResp.Ready == nil || *statusResp.Ready {
		t.Fatalf("bootstrap must report installed but not ready: %s", recStatus.Body)
	}
	for _, path := range []string{"/api/v1/install", "/api/v1/install/db/check"} {
		again := testutil.DoJSON(t, server.Engine, "POST", path, payload, "")
		if again.Code != 409 {
			t.Fatalf("%s: expected conflict after installation, got %d", path, again.Code)
		}
	}
	if activations != 1 {
		t.Fatalf("expected exactly one activation, got %d", activations)
	}
}

func TestInstallRun_MySQL_FullFlow(t *testing.T) {
	testInstallSQL(t, "mysql", "XIAOHEI_TEST_MYSQL_DSN")
}

func TestInstallRun_Postgres_FullFlow(t *testing.T) {
	testInstallSQL(t, "postgresql", "XIAOHEI_TEST_POSTGRES_DSN")
}

func testInstallSQL(t *testing.T, driver, env string) {
	dsn := strings.TrimSpace(os.Getenv(env))
	if dsn == "" {
		t.Skip("set " + env + " to a disposable database")
	}
	gin.SetMode(gin.TestMode)
	tmp := chdirTemp(t)
	lockPath := filepath.Join(tmp, "install.lock")

	adapterhttp.SetInstallLockPathForTest(lockPath)
	t.Cleanup(func() { adapterhttp.SetInstallLockPathForTest("") })

	server := adapterhttp.NewInstallBootstrapServer("test-secret")
	payload := map[string]any{
		"db": map[string]any{
			"type": driver,
			"dsn":  dsn,
		},
		"site": map[string]any{
			"name":       "Install Test MySQL",
			"admin_path": "installerBackend99",
			"url":        "http://localhost:8080",
		},
		"admin": map[string]any{
			"username": "installer_admin_mysql",
			"password": "password123",
		},
	}

	recCheck := testutil.DoJSON(t, server.Engine, "POST", "/api/v1/install/db/check", map[string]any{
		"db": map[string]any{"type": driver, "dsn": dsn},
	}, "")
	if recCheck.Code != 200 {
		t.Fatalf("SQL db check status=%d body=%s", recCheck.Code, recCheck.Body.String())
	}

	rec := testutil.DoJSON(t, server.Engine, "POST", "/api/v1/install", payload, "")
	if rec.Code != 200 {
		t.Fatalf("SQL install status=%d body=%s", rec.Code, rec.Body.String())
	}

	conn, err := db.Open(config.Config{DBType: driver, DBDSN: dsn})
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = conn.SQL.Close() })
	r := repo.NewGormRepo(conn.Gorm)
	admin, err := r.GetUserByUsernameOrEmail(context.Background(), "installer_admin_mysql")
	if err != nil {
		t.Fatalf("query SQL admin: %v", err)
	}
	if admin.Role != "admin" || admin.Status != "active" {
		t.Fatalf("unexpected SQL admin role/status: %+v", admin)
	}
	_, total, err := r.ListCMSPosts(context.Background(), shared.CMSPostFilter{PublishedOnly: true, Lang: "zh-CN", Limit: 20})
	if err != nil || total != 16 {
		t.Fatalf("%s portal articles: got %d, err=%v", driver, total, err)
	}
}

func chdirTemp(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(wd)
	})
	return tmp
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
