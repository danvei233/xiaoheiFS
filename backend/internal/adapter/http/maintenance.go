package http

import (
	"crypto/sha256"
	"github.com/gin-gonic/gin"
	"sync"
	"time"
	"xiaoheiplay/internal/domain"
)

const maintenanceTTL = 30 * time.Minute

// Grants are local to the process and the exact authenticated session.
type maintenanceWindows struct {
	mu    sync.Mutex
	until map[[32]byte]time.Time
}

func maintenanceKey(token string, u domain.User) [32]byte {
	return sha256.Sum256([]byte(token + "\x00" + u.PasswordHash + "\x00" + u.TOTPSecretEnc))
}
func (w *maintenanceWindows) expiry(key [32]byte, now time.Time) int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if t := w.until[key]; t.After(now) {
		return t.Unix()
	}
	return 0
}
func (w *maintenanceWindows) grant(key [32]byte, now time.Time) int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.until == nil {
		w.until = make(map[[32]byte]time.Time)
	}
	for k, t := range w.until {
		if !t.After(now) {
			delete(w.until, k)
		}
	}
	if _, exists := w.until[key]; !exists && len(w.until) >= 1024 {
		return 0
	}
	t := now.Add(maintenanceTTL)
	w.until[key] = t
	return t.Unix()
}
func (h *Handler) maintenanceActor(c *gin.Context) (domain.User, [32]byte, bool) {
	s, status, _ := h.approvalSession(c, false)
	if status != 0 || s.user.ID != getUserID(c) {
		c.JSON(403, gin.H{"error": "请重新登录管理员账号"})
		return domain.User{}, [32]byte{}, false
	}
	return s.user, maintenanceKey(c.GetHeader("Authorization"), s.user), true
}
func (h *Handler) maintenanceNative(c *gin.Context) bool {
	s, status, _ := h.approvalSession(c, true)
	return status == 0 && s.user.ID == getUserID(c)
}
func (h *Handler) maintenanceStatus(c *gin.Context) {
	_, key, ok := h.maintenanceActor(c)
	if !ok {
		return
	}
	until := h.maintenance.expiry(key, time.Now())
	native := h.maintenanceNative(c)
	c.JSON(200, gin.H{"verified": native || until > 0, "native": native, "expires_at": until})
}
func (h *Handler) maintenanceStart(c *gin.Context) {
	var input struct {
		Method string `json:"method" validate:"required,oneof=push qr"`
	}
	if bindJSON(c, &input) != nil {
		c.JSON(400, gin.H{"error": "请选择手机确认或扫码"})
		return
	}
	u, key, ok := h.maintenanceActor(c)
	if !ok {
		return
	}
	ch, err := h.approvals.StartMaintenance(time.Now(), input.Method, h.approvalPath(), c.ClientIP(), approvalBrowser(c), u, key)
	if err != nil {
		c.JSON(429, gin.H{"error": "请求过于频繁，请稍后再试"})
		return
	}
	c.JSON(200, ch)
}
func (h *Handler) maintenanceResult(c *gin.Context) {
	var input struct {
		ID     string `json:"id" validate:"required,len=32,hexadecimal"`
		Secret string `json:"poll_token" validate:"required,len=64,hexadecimal"`
		Cancel bool   `json:"cancel"`
	}
	if bindJSON(c, &input) != nil {
		c.JSON(400, gin.H{"error": "请求不完整"})
		return
	}
	u, key, ok := h.maintenanceActor(c)
	if !ok {
		return
	}
	r, err := h.approvals.MaintenanceResult(time.Now(), input.ID, input.Secret, input.Cancel, key)
	if err != nil {
		approvalChallengeError(c, err)
		return
	}
	var until int64
	if r.Status == "approved" {
		if !r.ValidFor(u) || r.Path != h.approvalPath() || h.approvalRequiresMFA(c) && (!r.MFA || !u.TOTPEnabled) {
			approvalError(c, 403, "approval_mismatch")
			return
		}
		until = h.maintenance.grant(key, time.Now())
	}
	if r.Status != "pending" && r.Status != "scanned" {
		h.adminSvc.Audit(c, u.ID, "maintenance."+r.Status, "system", "app", nil)
	}
	c.JSON(200, gin.H{"status": r.Status, "expires_at": until})
}

// Only invoke the closure after successful acceptance, never on polls or failures.
func (h *Handler) authorizeMaintenance(c *gin.Context, code, area, action string) (func(), bool) {
	u, key, ok := h.maintenanceActor(c)
	if !ok {
		return nil, false
	}
	if h.maintenanceNative(c) {
		return func() {}, true
	}
	if h.maintenance.expiry(key, time.Now()) == 0 {
		if code == "" {
			c.JSON(403, gin.H{"error": "请先完成操作验证"})
			return nil, false
		}
		if !updateAttempts.Allow() {
			c.JSON(429, gin.H{"error": "验证过于频繁，请稍后重试"})
			return nil, false
		}
		if err := h.authSvc.VerifyTOTP(c, u.ID, code); err != nil {
			h.adminSvc.Audit(c, u.ID, area+".denied", "system", action, nil)
			c.JSON(403, gin.H{"error": "动态验证码无效，请重试或使用管理员 App 确认"})
			return nil, false
		}
	}
	return func() { h.maintenance.grant(key, time.Now()) }, true
}
