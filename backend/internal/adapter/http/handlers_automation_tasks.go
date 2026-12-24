package http

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"xiaoheiplay/internal/domain"
)

type taskQuery struct {
	UserID  int64  `form:"user_id" binding:"omitempty,gt=0"`
	VPSID   int64  `form:"vps_id" binding:"omitempty,gt=0"`
	OrderID int64  `form:"order_id" binding:"omitempty,gt=0"`
	Status  string `form:"status" binding:"omitempty,oneof=pending running verifying done failed unknown"`
	Kind    string `form:"kind" binding:"omitempty,oneof=provision resize operation"`
	Limit   int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Offset  int    `form:"offset" binding:"min=0"`
}
type taskURI struct {
	Kind string `uri:"kind" binding:"required,oneof=provision resize operation"`
	ID   int64  `uri:"id" binding:"required,gt=0"`
}

func (h *Handler) AdminAutomationTasks(c *gin.Context) {
	var q taskQuery
	if c.ShouldBindQuery(&q) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	h.taskList(c, domain.TaskFilter{UserID: q.UserID, VPSID: q.VPSID, OrderID: q.OrderID, Kind: q.Kind, Status: q.Status, Limit: q.Limit, Offset: q.Offset}, true)
}
func (h *Handler) VPSTasks(c *gin.Context) {
	var uri vpsIDURI
	if c.ShouldBindUri(&uri) != nil || uri.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	user := getUserID(c)
	if _, e := h.vpsSvc.Get(c, uri.ID, user); e != nil || user <= 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	h.taskList(c, domain.TaskFilter{UserID: user, VPSID: uri.ID, Limit: 20}, false)
}
func (h *Handler) taskList(c *gin.Context, f domain.TaskFilter, admin bool) {
	rows, total, e := h.vpsSvc.ListAutomationTasks(c, f)
	if e != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	if !admin {
		for j := range rows {
			rows[j].RequestID = ""
			rows[j].Controller = ""
			rows[j].UpstreamTaskID = ""
			switch rows[j].Status {
			case "failed":
				rows[j].LastError = "操作未完成，请联系支持"
			case "unknown":
				rows[j].LastError = "结果尚未确认，请勿重复操作"
			default:
				rows[j].LastError = ""
			}
		}
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"items": rows, "total": total})
}
func (h *Handler) AdminRecheckAutomationTask(c *gin.Context) {
	var uri taskURI
	if c.ShouldBindUri(&uri) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	if err := h.vpsSvc.RecheckAutomationTask(c, uri.Kind, uri.ID); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "当前任务无法核对，请刷新后重试"})
		return
	}
	h.adminSvc.Audit(c, getUserID(c), "automation.recheck", uri.Kind, strconv.FormatInt(uri.ID, 10), nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
