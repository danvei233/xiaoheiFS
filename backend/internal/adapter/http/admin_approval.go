package http

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"xiaoheiplay/internal/domain"
)

func (h *Handler) approvalPath() string {
	if path := GetAdminPathFromSettings(h.settingsSvc); path != "" {
		return path
	}
	return "admin"
}

// Avoid loading the entire site configuration for each foreground subscription.
func (h *Handler) approvalRequiresMFA(c *gin.Context) bool {
	enabled, configured := h.getSettingBool(c, "auth_2fa_enabled")
	return !configured || enabled
}

func rejectApproval(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": domain.ErrForbidden.Error()})
}

// Bind the App approval privilege to the credentials used at login. A token
// refresh must carry the old binding forward, never reissue it after a reset.
func (h *Handler) appBinding(user domain.User, unlocked bool) string {
	mac := hmac.New(sha256.New, h.jwtSecret)
	mac.Write([]byte("admin-app\x00" + user.PasswordHash))
	if unlocked {
		mac.Write([]byte("\x00" + user.TOTPSecretEnc))
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// Only a password-authenticated administrator App session that has already
// passed the current MFA policy may authorize a browser. API keys, browser
// grants, and password-only pre-MFA sessions cannot approve themselves.
func (h *Handler) approvalActor(c *gin.Context, app bool) (domain.User, bool, bool) {
	raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	if !ok || h.authSvc == nil {
		rejectApproval(c)
		return domain.User{}, false, false
	}
	claims, err := h.parseAccessToken(c.Request.Context(), raw)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": domain.ErrInvalidToken.Error()})
		return domain.User{}, false, false
	}
	if claims["role"] != "admin" || claims["type"] != "access" {
		rejectApproval(c)
		return domain.User{}, false, false
	}
	id, _ := parseMapInt64(claims["user_id"])
	mfa, _ := parseMapInt64(claims["mfa"])
	u, err := h.authSvc.GetUser(c, id)
	if err != nil || u.Role != domain.UserRoleAdmin || u.Status != domain.UserStatusActive || id <= 0 ||
		app && claims["admin_app"] != h.appBinding(u, mfa == 1) ||
		app && h.approvalRequiresMFA(c) && (!u.TOTPEnabled || mfa != 1) {
		rejectApproval(c)
		return domain.User{}, false, false
	}
	return u, mfa == 1, true
}

func (h *Handler) startApproval(c *gin.Context, method, path string, user domain.User) {
	c.Header("Cache-Control", "no-store")
	if h.authSvc == nil || !strings.EqualFold(path, h.approvalPath()) {
		rejectApproval(c)
		return
	}
	agent := c.Request.UserAgent()
	browser := "其他浏览器"
	for _, name := range []string{"Edg", "Firefox", "Chrome", "Safari"} {
		if strings.Contains(agent, name+"/") {
			browser = name
			if name == "Edg" {
				browser = "Edge"
			}
			break
		}
	}
	ch, err := h.approvals.Start(time.Now(), method, path, c.ClientIP(), browser, user)
	if err != nil {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": domain.ErrTooManyAttempts.Error()})
		return
	}
	c.JSON(http.StatusOK, ch)
}

type approvalStart struct {
	AdminPath string `json:"admin_path" validate:"required,max=100"`
	Method    string `json:"method" validate:"omitempty,oneof=qr push"`
}

func (h *Handler) AdminQRLogin(c *gin.Context) {
	var in approvalStart
	if bindJSON(c, &in) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	h.startApproval(c, "qr", in.AdminPath, domain.User{})
}

func (h *Handler) AdminApprovalRequest(c *gin.Context) {
	var in approvalStart
	if bindJSON(c, &in) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	u, _, ok := h.approvalActor(c, false)
	if !ok {
		return
	}
	if in.Method == "" {
		in.Method = "push"
	}
	h.startApproval(c, in.Method, in.AdminPath, u)
}

func (h *Handler) AdminPendingApproval(c *gin.Context) {
	var in struct {
		Wait bool `json:"wait"`
	}
	if bindJSON(c, &in) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	u, _, ok := h.approvalActor(c, true)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 18*time.Second)
	defer cancel()
	info := h.approvals.Pending(ctx, u, in.Wait)
	if info.ID == "" {
		c.JSON(200, gin.H{"status": "idle"})
		return
	}
	c.JSON(200, info)
}

func (h *Handler) AdminApprovalScan(c *gin.Context) {
	var in struct {
		ID string `json:"id" validate:"required,len=32,hexadecimal"`
	}
	if bindJSON(c, &in) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	u, _, ok := h.approvalActor(c, true)
	if !ok {
		return
	}
	info, err := h.approvals.Scan(time.Now(), in.ID, u)
	if err != nil {
		rejectApproval(c)
		return
	}
	c.JSON(200, info)
}

func (h *Handler) AdminApprovalDecision(c *gin.Context) {
	var in struct {
		ID       string `json:"id" validate:"required,len=32,hexadecimal"`
		Decision string `json:"decision" validate:"required,oneof=approve deny"`
	}
	if bindJSON(c, &in) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	u, mfa, ok := h.approvalActor(c, true)
	if !ok {
		return
	}
	if err := h.approvals.Decide(time.Now(), in.ID, u, in.Decision == "approve", mfa); err != nil {
		rejectApproval(c)
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (h *Handler) AdminApprovalResult(c *gin.Context) {
	var in struct {
		ID     string `json:"id" validate:"required,len=32,hexadecimal"`
		Secret string `json:"poll_token" validate:"required,len=64,hexadecimal"`
		Cancel bool   `json:"cancel"`
	}
	if bindJSON(c, &in) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	result, err := h.approvals.Result(time.Now(), in.ID, in.Secret, in.Cancel)
	if err != nil || h.authSvc == nil {
		rejectApproval(c)
		return
	}
	if result.Status != "approved" {
		c.JSON(200, gin.H{"status": result.Status})
		return
	}
	u, err := h.authSvc.GetUser(c, result.AdminID)
	if err != nil || !result.ValidFor(u) || !strings.EqualFold(result.Path, h.approvalPath()) ||
		h.approvalRequiresMFA(c) && (!result.MFA || !u.TOTPEnabled) {
		rejectApproval(c)
		return
	}
	mfa := 0
	if result.MFA {
		mfa = 1
	}
	access, err := h.signAuthTokenWithMFA(u.ID, string(u.Role), 24*time.Hour, "access", mfa, "")
	if err != nil {
		c.JSON(500, gin.H{"error": domain.ErrSignTokenFailed.Error()})
		return
	}
	refresh, err := h.signAuthTokenWithMFA(u.ID, string(u.Role), 7*24*time.Hour, "refresh", mfa, "")
	if err != nil {
		c.JSON(500, gin.H{"error": domain.ErrSignTokenFailed.Error()})
		return
	}
	admin2FAFailureGuard.Reset(normalizeAdminSecurityKey(u.Username))
	c.JSON(200, gin.H{"status": "approved", "access_token": access, "refresh_token": refresh, "expires_in": tokenExpirySeconds,
		"totp_enabled": u.TOTPEnabled, "mfa_unlocked": true, "mfa_required": false, "mfa_bind_required": false,
		"user": gin.H{"id": u.ID, "username": u.Username, "role": u.Role}})
}
