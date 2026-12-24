package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"xiaoheiplay/internal/adapter/repo/core"
	"xiaoheiplay/internal/adapter/seed"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/config"
	"xiaoheiplay/internal/pkg/db"

	"github.com/gin-gonic/gin"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/yaml.v3"
)

const installConfigPath = "app.config.yaml"

var installLockPathOverride string
var installation sync.Mutex

func installLockPath() string {
	if strings.TrimSpace(installLockPathOverride) != "" {
		return strings.TrimSpace(installLockPathOverride)
	}
	if configPath := strings.TrimSpace(config.LocalConfigPath()); configPath != "" {
		return filepath.Join(filepath.Dir(configPath), "install.lock")
	}
	return "install.lock"
}

func (h *Handler) IsInstalled() bool {
	// Keep existing test suite behavior: tests run without an install.lock by default.
	// Installer behavior is covered by explicit tests that override the lock path.
	if gin.Mode() == gin.TestMode && strings.TrimSpace(installLockPathOverride) == "" {
		return true
	}
	_, err := os.Stat(installLockPath())
	return err == nil
}

func (h *Handler) InstallStatus(c *gin.Context) {
	installed := h.IsInstalled()
	c.JSON(http.StatusOK, gin.H{"installed": installed, "ready": installed && h.settingsSvc != nil})
}

func (h *Handler) InstallGenerateAdminPath(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) ValidateAdminPathHandler(c *gin.Context) {
	var payload struct {
		Path string `json:"path"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}

	if err := ValidateAdminPath(payload.Path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"valid": true})
}

func (h *Handler) CheckAdminPath(c *gin.Context) {
	var payload struct {
		Path string `json:"path"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}

	path := strings.TrimSpace(payload.Path)
	if path == "" {
		c.JSON(http.StatusOK, gin.H{"is_admin": false})
		return
	}

	// 获取配置的管理端路径
	configuredPath := GetAdminPathFromSettings(h.settingsSvc)

	// 如果没有配置，默认是 admin
	if configuredPath == "" {
		configuredPath = "admin"
	}

	isAdmin := strings.EqualFold(path, configuredPath)
	c.JSON(http.StatusOK, gin.H{"is_admin": isAdmin})
}

type installDB struct {
	Type string `json:"type" validate:"required,oneof=sqlite mysql postgres postgresql"`
	Path string `json:"path" validate:"required_if=Type sqlite"`
	DSN  string `json:"dsn" validate:"required_unless=Type sqlite"`
}

func (v installDB) config() config.Config {
	if v.Type == "postgresql" {
		v.Type = "postgres"
	}
	cfg := config.Config{DBType: v.Type}
	if v.Type == "sqlite" {
		cfg.DBPath = strings.TrimSpace(v.Path)
		if cfg.DBPath != "" && !filepath.IsAbs(cfg.DBPath) {
			cfg.DBPath = filepath.Join(filepath.Dir(config.LocalConfigPath()), cfg.DBPath)
		}
	} else {
		cfg.DBDSN = strings.TrimSpace(v.DSN)
	}
	return cfg
}
func (h *Handler) InstallDBCheck(c *gin.Context) {
	if h.IsInstalled() {
		c.JSON(http.StatusConflict, gin.H{"error": domain.ErrAlreadyInstalled.Error()})
		return
	}
	var payload struct {
		DB installDB `json:"db" validate:"required"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}

	cfg := payload.DB.config()
	conn, err := db.Open(cfg)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": domain.ErrInstallDB.Error()})
		return
	}
	defer conn.SQL.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := conn.SQL.PingContext(ctx); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": domain.ErrInstallDB.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) InstallRun(c *gin.Context) {
	if !installation.TryLock() {
		c.JSON(http.StatusConflict, gin.H{"error": domain.ErrConflict.Error()})
		return
	}
	defer installation.Unlock()
	if h.IsInstalled() {
		c.JSON(http.StatusConflict, gin.H{"error": domain.ErrAlreadyInstalled.Error()})
		return
	}

	var payload struct {
		DB   installDB `json:"db" validate:"required"`
		Site struct {
			Name      string `json:"name"`
			URL       string `json:"url"`
			AdminPath string `json:"admin_path"`
		} `json:"site"`
		Admin struct {
			Username string `json:"username"`
			Password string `json:"password" validate:"required,min=6,max=72"`
		} `json:"admin"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}

	siteName := strings.TrimSpace(payload.Site.Name)
	siteURL := strings.TrimSpace(payload.Site.URL)
	adminPath := strings.TrimSpace(payload.Site.AdminPath)
	adminUser := strings.TrimSpace(payload.Admin.Username)
	adminPass := payload.Admin.Password
	if siteName == "" || adminUser == "" || adminPass == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrSiteNameAdminUsernameAdminPasswordRequired.Error()})
		return
	}
	if len(adminPass) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrAdminPasswordTooShort.Error()})
		return
	}

	// 校验管理端路径
	if err := ValidateAdminPath(adminPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cfg := payload.DB.config()
	conn, err := db.Open(cfg)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInstallDB.Error()})
		return
	}
	defer conn.SQL.Close()

	if err := repo.Migrate(conn.Gorm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrMigrate.Error() + err.Error()})
		return
	}
	if err := seed.EnsureSettings(conn.Gorm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrSeedSettings.Error() + err.Error()})
		return
	}
	if err := seed.EnsurePermissionDefaults(conn.Gorm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrSeedPermissionDefaults.Error() + err.Error()})
		return
	}
	if err := seed.EnsurePermissionGroups(conn.Gorm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrSeedPermissionGroups.Error() + err.Error()})
		return
	}
	// CMS defaults and base seed (only if empty) to keep install snappy and idempotent.
	if err := seed.EnsureCMSDefaults(conn.Gorm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrSeedCmsDefaults.Error() + err.Error()})
		return
	}
	if err := seed.SeedIfEmpty(conn.Gorm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrSeed.Error() + err.Error()})
		return
	}

	ctx := context.Background()
	repoAny := repo.NewGormRepo(conn.Gorm)

	for k, v := range map[string]string{"site_name": siteName, "site_url": siteURL, "admin_path": adminPath} {
		if v != "" {
			if err := repoAny.UpsertSetting(ctx, domain.Setting{Key: k, ValueJSON: v}); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrInstallSetting.Error()})
				return
			}
		}
	}

	existingAdmin, adminLookupErr := repoAny.GetUserByUsernameOrEmail(ctx, adminUser)
	if adminLookupErr != nil && !errors.Is(adminLookupErr, appshared.ErrNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrQueryAdminFailed.Error() + adminLookupErr.Error()})
		return
	}

	groups, err := repoAny.ListPermissionGroups(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrPermissionGroupQueryFailed.Error() + err.Error()})
		return
	}
	superAdminGroupID, ok := findSuperAdminGroupID(groups)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrPermissionGroupMissing.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrHashFailed.Error()})
		return
	}
	if adminLookupErr == nil {
		existingAdmin.Username = adminUser
		if strings.TrimSpace(existingAdmin.Email) == "" {
			existingAdmin.Email = adminUser + "@local"
		}
		existingAdmin.Role = domain.UserRoleAdmin
		existingAdmin.Status = domain.UserStatusActive
		existingAdmin.PermissionGroupID = &superAdminGroupID
		if err := repoAny.UpdateUser(ctx, existingAdmin); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrUpdateAdminFailed.Error() + err.Error()})
			return
		}
		if err := repoAny.UpdateUserPassword(ctx, existingAdmin.ID, string(hash)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrUpdateAdminPasswordFailed.Error() + err.Error()})
			return
		}
	} else {
		user := &domain.User{
			Username:          adminUser,
			Email:             adminUser + "@local",
			PasswordHash:      string(hash),
			Role:              domain.UserRoleAdmin,
			Status:            domain.UserStatusActive,
			PermissionGroupID: &superAdminGroupID,
		}
		if err := repoAny.CreateUser(ctx, user); err != nil {
			if isDuplicateEntryError(err) {
				adminNow, getErr := repoAny.GetUserByUsernameOrEmail(ctx, adminUser)
				if getErr == nil {
					adminNow.Role = domain.UserRoleAdmin
					adminNow.Status = domain.UserStatusActive
					adminNow.PermissionGroupID = &superAdminGroupID
					if strings.TrimSpace(adminNow.Email) == "" {
						adminNow.Email = adminUser + "@local"
					}
					if updateErr := repoAny.UpdateUser(ctx, adminNow); updateErr == nil {
						if passErr := repoAny.UpdateUserPassword(ctx, adminNow.ID, string(hash)); passErr == nil {
							goto persistConfig
						}
					}
				}
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

persistConfig:
	// Persist DB config to the same config file that loader currently resolves,
	// so subsequent restarts do not fall back to sqlite due to CWD differences.
	configPath := strings.TrimSpace(config.LocalConfigPath())
	if configPath == "" {
		if exePath, err := os.Executable(); err == nil {
			configPath = filepath.Join(filepath.Dir(exePath), installConfigPath)
		} else {
			configPath = installConfigPath
		}
	}
	if dir := filepath.Dir(configPath); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}

	out := map[string]any{}
	if existing, err := os.ReadFile(configPath); err == nil {
		if yaml.Unmarshal(existing, &out) != nil || out == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrInstallConfig.Error()})
			return
		}
	}
	// These values are NOT persisted in the config file. They are created/managed via install + DB settings.
	delete(out, "admin")
	delete(out, "automation")
	out["db"] = map[string]any{
		"type": cfg.DBType,
		"path": cfg.DBPath,
		"dsn":  cfg.DBDSN,
	}

	if err := config.WriteInstallConfig(configPath, out); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrInstallConfig.Error()})
		return
	}
	lockPath := installLockPath()
	if dir := filepath.Dir(lockPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrLockDirError.Error()})
			return
		}
	}
	if err := os.WriteFile(lockPath, []byte(time.Now().Format(time.RFC3339)), 0o644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrWriteLockFailed.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":               true,
		"restart_required": false,
		"config_file":      configPath,
	})
	if h.installed != nil {
		h.installed()
	}
}

func isDuplicateEntryError(err error) bool {
	if err == nil {
		return false
	}
	var me *mysqlDriver.MySQLError
	if errors.As(err, &me) {
		return me.Number == 1062
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "constraint failed")
}

func findSuperAdminGroupID(groups []domain.PermissionGroup) (int64, bool) {
	if len(groups) == 0 {
		return 0, false
	}
	for _, group := range groups {
		var perms []string
		if json.Unmarshal([]byte(group.PermissionsJSON), &perms) != nil {
			continue
		}
		for _, p := range perms {
			if strings.TrimSpace(p) == "*" {
				return group.ID, true
			}
		}
	}
	for _, group := range groups {
		name := strings.ToLower(strings.TrimSpace(group.Name))
		if strings.Contains(name, "admin") || strings.Contains(name, "管理员") {
			return group.ID, true
		}
	}
	return groups[0].ID, true
}
