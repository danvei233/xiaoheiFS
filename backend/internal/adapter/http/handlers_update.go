package http

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"net/http"
	"time"
	"xiaoheiplay/internal/app/sysupdate"
	"xiaoheiplay/internal/domain"
)

var updateAttempts = rate.NewLimiter(rate.Every(12*time.Second), 5)

func (h *Handler) updateAdmin(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if h.updates == nil || h.permissionSvc == nil || h.authSvc == nil || h.adminSvc == nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	id := getUserID(c)
	primary, err := h.permissionSvc.IsPrimaryAdmin(c, id)
	user, userErr := h.authSvc.GetUser(c, id)
	if err != nil || !primary || userErr != nil || user.Status != domain.UserStatusActive {
		c.AbortWithStatusJSON(403, gin.H{"error": "仅主管理员可进行系统更新"})
		return
	}
	c.Next()
}
func (h *Handler) updateStatus(c *gin.Context) { c.JSON(200, h.updates.Status()) }
func (h *Handler) updateCheck(c *gin.Context) {
	if e := h.updates.Check(); e != nil {
		c.JSON(409, gin.H{"error": e.Error()})
		return
	}
	c.JSON(202, h.updates.Status())
}
func (h *Handler) updateAction(c *gin.Context) {
	var input struct {
		Action   string              `json:"action" validate:"required,oneof=settings install rollback"`
		Code     string              `json:"code" validate:"omitempty,len=6,numeric"`
		Tag      string              `json:"tag" validate:"required_unless=Action settings,max=110"`
		Backup   string              `json:"backup" validate:"required_if=Action rollback,excluded_unless=Action rollback,max=64"`
		Settings *sysupdate.Settings `json:"settings" validate:"required_if=Action settings,excluded_unless=Action settings"`
	}
	if bindJSON(c, &input) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	id := getUserID(c)
	finish, ok := h.authorizeMaintenance(c, input.Code, "system.update", input.Action)
	if !ok {
		return
	}
	var err error
	if input.Action == "settings" {
		err = h.updates.Configure(*input.Settings)
	} else {
		err = h.updates.Begin(id, input.Tag, input.Backup)
	}
	h.adminSvc.Audit(c, id, "system.update."+input.Action, "system", sysupdate.Version, map[string]any{"target": input.Tag, "settings": input.Settings, "backup": input.Backup, "accepted": err == nil})
	if err != nil {
		c.JSON(409, gin.H{"error": err.Error()})
		return
	}
	finish()
	c.JSON(202, h.updates.Status())
}
