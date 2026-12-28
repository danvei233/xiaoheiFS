package http

import (
	"context"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"time"
	"xiaoheiplay/internal/app/market"
	"xiaoheiplay/internal/domain"
)

type MarketService interface {
	CachedView() market.View
	InvalidateView()
	Summary() market.Summary
	Reviews() market.Reviews
	RefreshReviews(context.Context) bool
	Jobs() []market.Job
	BeginCheck()
	CheckState() (bool, bool)
	Plan(string, string, string, market.Preference) (market.Plan, error)
	Begin(string) (market.Job, error)
	Cancel(string) error
	Configure(market.Config) error
	Approve(string, string, string) error
	Refresh(context.Context, bool) bool
}

var marketChecks = rate.NewLimiter(rate.Every(10*time.Second), 3)

func (h *Handler) marketAdmin(c *gin.Context) {
	if h.market == nil {
		c.AbortWithStatusJSON(503, gin.H{"error": "插件市场初始化失败，请检查服务器日志"})
		return
	}
	h.updateAdmin(c)
}
func (h *Handler) marketView(c *gin.Context) { c.JSON(200, h.market.CachedView()) }
func (h *Handler) marketJobs(c *gin.Context) {
	checking, failed := h.market.CheckState()
	c.JSON(200, gin.H{"jobs": h.market.Jobs(), "checking": checking, "failed": failed})
}
func (h *Handler) marketCheck(c *gin.Context) {
	if !marketChecks.Allow() {
		c.JSON(429, gin.H{"error": "请稍后再刷新"})
		return
	}
	if c.Query("async") == "1" {
		h.market.BeginCheck()
		c.JSON(202, gin.H{"accepted": true})
		return
	}
	ok := h.market.Refresh(c.Request.Context(), true)
	c.JSON(200, gin.H{"fresh": ok})
}
func (h *Handler) marketPlan(c *gin.Context) {
	var input struct {
		ID      string `json:"id" validate:"required,max=129"`
		Version string `json:"version" validate:"required,max=110"`
		Backup  string `json:"backup" validate:"omitempty,len=32,hexadecimal"`
		Mode    string `json:"mode" validate:"omitempty,oneof=only prefer auto"`
		Source  string `json:"source" validate:"max=64"`
	}
	if bindJSON(c, &input) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	p, err := h.market.Plan(input.ID, input.Version, input.Backup, market.Preference{Mode: input.Mode, Source: input.Source})
	if err != nil {
		c.JSON(409, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, p)
}
func (h *Handler) marketAction(c *gin.Context) {
	var input struct {
		Action       string         `json:"action" validate:"required,oneof=install settings cancel trust"`
		Code         string         `json:"code" validate:"omitempty,len=6,numeric"`
		Token        string         `json:"token" validate:"required_if=Action install,required_if=Action cancel,omitempty,len=32,hexadecimal"`
		Settings     *market.Config `json:"settings" validate:"required_if=Action settings,excluded_unless=Action settings"`
		ID           string         `json:"id" validate:"required_if=Action trust,max=129"`
		Hash         string         `json:"hash" validate:"required_if=Action trust,omitempty,len=64,hexadecimal"`
		Confirmation string         `json:"confirmation" validate:"required_if=Action trust,max=64"`
	}
	if bindJSON(c, &input) != nil {
		c.JSON(400, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	id := getUserID(c)
	finish, ok := h.authorizeMaintenance(c, input.Code, "market", input.Action)
	if !ok {
		return
	}
	var job market.Job
	var err error
	audit := map[string]any{"id": input.ID, "job": input.Token, "hash": input.Hash}
	switch input.Action {
	case "settings":
		err = h.market.Configure(*input.Settings)
		audit["channel"] = input.Settings.Channel
		audit["index"] = input.Settings.Index
		audit["local"] = input.Settings.AllowLocal
	case "install":
		job, err = h.market.Begin(input.Token)
		audit["id"] = job.Plugin
		audit["version"] = job.Version
	case "cancel":
		err = h.market.Cancel(input.Token)
	case "trust":
		err = h.market.Approve(input.ID, input.Hash, input.Confirmation)
	}
	audit["accepted"] = err == nil
	h.adminSvc.Audit(c, id, "market."+input.Action, "plugin", job.Plugin, audit)
	if err != nil {
		c.JSON(409, gin.H{"error": err.Error()})
		return
	}
	finish()
	c.JSON(202, gin.H{"job": job})
}
func (h *Handler) marketReviews(c *gin.Context) { c.JSON(200, h.market.Reviews()) }
func (h *Handler) marketSummary(c *gin.Context) { c.JSON(200, h.market.Summary()) }

func (h *Handler) marketRefreshReviews(c *gin.Context) {
	ok := h.market.RefreshReviews(c.Request.Context())
	c.JSON(200, gin.H{"fresh": ok, "reviews": h.market.Reviews()})
}
