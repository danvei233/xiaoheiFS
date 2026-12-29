package http

import (
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

// Plugin transport errors can contain upstream URLs, headers and entire HTTP traces.
func userOperationError(err error) string {
	if errors.Is(err, domain.ErrPortProtocolUnsupported) {
		return domain.ErrPortProtocolUnsupported.Error()
	}
	if errors.Is(err, domain.ErrConflict) {
		return "已有任务在处理或等待核实，请先查看实例任务"
	}
	if errors.Is(err, domain.ErrAutomationTaskFailed) {
		return "上游执行失败，请联系支持"
	}
	text := err.Error()
	lower := strings.ToLower(text)
	for _, marker := range []string{"http_trace", "rpc error", "http://", "https://", "dial tcp", "unexpected eof", "context deadline exceeded", "sqlstate", "authorization:", "api_key", "apikey"} {
		if strings.Contains(lower, marker) {
			return domain.ErrServiceUnavailable.Error()
		}
	}
	return text
}

type vpsFirewallRuleCreatePayload struct {
	Direction string `json:"direction" binding:"required,max=32"`
	Protocol  string `json:"protocol" binding:"required,max=32"`
	Method    string `json:"method" binding:"required,max=32"`
	Port      string `json:"port" binding:"required,max=64"`
	IP        string `json:"ip" binding:"required,max=128"`
	Priority  *int   `json:"priority"`
}

type vpsIDURI struct {
	ID int64 `uri:"id" binding:"required,gt=0"`
}

type vpsSnapshotURI struct {
	ID         int64 `uri:"id" binding:"required,gt=0"`
	SnapshotID int64 `uri:"snapshotId" binding:"required,gt=0"`
}

type vpsBackupURI struct {
	ID       int64 `uri:"id" binding:"required,gt=0"`
	BackupID int64 `uri:"backupId" binding:"required,gt=0"`
}

type vpsFirewallRuleURI struct {
	ID     int64 `uri:"id" binding:"required,gt=0"`
	RuleID int64 `uri:"ruleId" binding:"required,gt=0"`
}

type vpsPortMappingURI struct {
	ID        int64 `uri:"id" binding:"required,gt=0"`
	MappingID int64 `uri:"mappingId" binding:"required,gt=0"`
}

type vpsKeywordsQuery struct {
	Keywords string `form:"keywords" binding:"omitempty,max=128"`
}

type ticketStatusQuery struct {
	Status string `form:"status" binding:"omitempty,max=32"`
}

func (h *Handler) VPSList(c *gin.Context) {
	items, err := h.vpsSvc.ListByUser(c, getUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrVpsListError.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": h.toVPSInstanceDTOsWithLifecycle(c, items)})
}

func (h *Handler) VPSDetail(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	c.JSON(http.StatusOK, h.toVPSInstanceDTOWithLifecycle(c, inst))
}

func (h *Handler) VPSRefresh(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	updated, err := h.vpsSvc.RefreshStatus(c, inst)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, h.toVPSInstanceDTOWithLifecycle(c, updated))
}

// Browser clients authenticate via header. Keep redirect support for existing apps.
func sendConsoleLink(c *gin.Context, link string) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
	u, err := url.Parse(link)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || strings.Contains(link, "\\") {
		c.JSON(http.StatusBadGateway, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	if c.Query("format") == "json" {
		c.JSON(http.StatusOK, gin.H{"url": link})
		return
	}
	c.Redirect(http.StatusFound, link)
}

func (h *Handler) VPSPanel(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	// Legacy direct integrations without capability metadata retain their
	// existing behavior. Signed calls require an explicit host capability.
	cap := h.resolveVPSAutomationFeatures(c, inst)
	policy := h.getGoodsTypeCapabilityPolicy(c, h.capabilityPolicyGoodsTypeID(c, inst))
	if slices.Contains(policy.Disabled, "panel_login") ||
		(cap != nil || c.GetInt64("user_api_key_id") > 0) && !featureAllowedByCapability(cap, "panel_login", false) {
		c.JSON(http.StatusForbidden, gin.H{"error": domain.ErrForbidden.Error()})
		return
	}
	url, err := h.vpsSvc.GetPanelURL(c, inst)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	sendConsoleLink(c, url)
}

func (h *Handler) VPSMonitor(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	refreshed, refreshErr := h.vpsSvc.RefreshStatus(c, inst)
	if refreshErr == nil {
		inst = refreshed
	}
	payload := gin.H{
		"status":           string(inst.Status),
		"automation_state": inst.AutomationState,
		"access_info":      parseMapJSON(inst.AccessInfoJSON),
		"spec":             parseRawJSON(inst.SpecJSON),
	}
	for _, notice := range []error{domain.ErrCloudHostRecycled, domain.ErrCloudHostNotFound} {
		if errors.Is(refreshErr, notice) {
			c.JSON(http.StatusOK, gin.H{"status": inst.Status, "automation_state": inst.AutomationState, "upstream_notice": notice.Error(), "monitor_error": "上游未提供监控数据"})
			return
		}
	}
	monitor, err := h.vpsSvc.Monitor(c, inst)
	if err != nil {
		if strings.Contains(err.Error(), "创建中") {
			_ = h.vpsSvc.SetStatus(c, inst, domain.VPSStatusProvisioning, 0)
			payload["status"] = string(domain.VPSStatusProvisioning)
			payload["automation_state"] = 0
		}
		payload["monitor_error"] = "监控数据暂不可用"
		payload["cpu"] = 0
		payload["memory"] = 0
		payload["bytes_in"] = int64(0)
		payload["bytes_out"] = int64(0)
		payload["storage"] = 0
		c.JSON(http.StatusOK, payload)
		return
	}
	payload["cpu"] = monitor.CPUPercent
	payload["memory"] = monitor.MemoryPercent
	payload["bytes_in"] = monitor.BytesIn
	payload["bytes_out"] = monitor.BytesOut
	payload["storage"] = monitor.StoragePercent
	c.JSON(http.StatusOK, payload)
}

func (h *Handler) VPSVNC(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if inst.Status == domain.VPSStatusLocked || inst.Status == domain.VPSStatusExpiredLocked {
		c.JSON(http.StatusForbidden, gin.H{"error": domain.ErrForbidden.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "vnc", "VNC") {
		return
	}
	url, err := h.vpsSvc.VNCURL(c, inst)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	sendConsoleLink(c, url)
}

func (h *Handler) VPSStart(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if err := h.vpsSvc.Start(c, inst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSShutdown(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if err := h.vpsSvc.Shutdown(c, inst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSReboot(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if err := h.vpsSvc.Reboot(c, inst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSResetOS(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "reinstall", "重装系统") {
		return
	}
	var payload map[string]any
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	parseInt := func(val any) int64 {
		switch v := val.(type) {
		case float64:
			return int64(v)
		case string:
			parsed, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			return parsed
		default:
			return 0
		}
	}
	hostID := parseInt(payload["host_id"])
	templateID := parseInt(payload["template_id"])
	password, _ := payload["password"].(string)
	if hostID != 0 && hostID != uri.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	if templateID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	var matchedSystemID int64
	// Validate template against instance line to prevent cross-line image reinstall.
	lineID := inst.LineID
	if lineID <= 0 && inst.PackageID > 0 {
		if pkg, pkgErr := h.catalogSvc.GetPackage(c, inst.PackageID); pkgErr == nil && pkg.PlanGroupID > 0 {
			if plan, planErr := h.catalogSvc.GetPlanGroup(c, pkg.PlanGroupID); planErr == nil {
				lineID = plan.LineID
			}
		}
	}
	if lineID > 0 {
		allowedImages, listErr := h.catalogSvc.ListSystemImages(c, lineID)
		if listErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
			return
		}
		allowed := false
		for _, img := range allowedImages {
			if !img.Enabled {
				continue
			}
			if img.ImageID == templateID || img.ID == templateID {
				allowed = true
				matchedSystemID = img.ID
				break
			}
		}
		if !allowed {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
			return
		}
	}
	if matchedSystemID == 0 {
		if img, imgErr := h.catalogSvc.GetSystemImage(c, templateID); imgErr == nil && img.ID > 0 {
			matchedSystemID = img.ID
		}
	}
	if err := h.vpsSvc.ResetOS(c, inst, templateID, strings.TrimSpace(password)); err != nil {
		if err == appshared.ErrInvalidInput {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	if matchedSystemID > 0 && h.vpsSvc != nil {
		_ = h.vpsSvc.UpdateLocalSystemID(c, inst, matchedSystemID)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSResetOSPassword(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "reset_password", "重置密码") {
		return
	}
	var payload struct {
		Password string `json:"password"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if err := h.vpsSvc.ResetOSPassword(c, inst, strings.TrimSpace(payload.Password)); err != nil {
		if err == appshared.ErrInvalidInput {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSSnapshots(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "snapshot", "快照") {
		return
	}
	switch c.Request.Method {
	case http.MethodGet:
		items, err := h.vpsSvc.ListSnapshots(c, inst)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": items})
	case http.MethodPost:
		if err := h.vpsSvc.CreateSnapshot(c, inst); err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": domain.ErrMethodNotAllowed.Error()})
	}
}

func (h *Handler) VPSSnapshotDelete(c *gin.Context) {
	var uri vpsSnapshotURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "snapshot", "快照") {
		return
	}
	if err := h.vpsSvc.DeleteSnapshot(c, inst, uri.SnapshotID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, appshared.ErrNotSupported) {
			status = http.StatusNotImplemented
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSSnapshotRestore(c *gin.Context) {
	var uri vpsSnapshotURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "snapshot", "快照") {
		return
	}
	if err := h.vpsSvc.RestoreSnapshot(c, inst, uri.SnapshotID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, appshared.ErrNotSupported) {
			status = http.StatusNotImplemented
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSBackups(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "backup", "备份") {
		return
	}
	switch c.Request.Method {
	case http.MethodGet:
		items, err := h.vpsSvc.ListBackups(c, inst)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": items})
	case http.MethodPost:
		if err := h.vpsSvc.CreateBackup(c, inst); err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": domain.ErrMethodNotAllowed.Error()})
	}
}

func (h *Handler) VPSBackupDelete(c *gin.Context) {
	var uri vpsBackupURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "backup", "备份") {
		return
	}
	if err := h.vpsSvc.DeleteBackup(c, inst, uri.BackupID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, appshared.ErrNotSupported) {
			status = http.StatusNotImplemented
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSBackupRestore(c *gin.Context) {
	var uri vpsBackupURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "backup", "备份") {
		return
	}
	if err := h.vpsSvc.RestoreBackup(c, inst, uri.BackupID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, appshared.ErrNotSupported) {
			status = http.StatusNotImplemented
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSFirewallRules(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "firewall", "防火墙") {
		return
	}
	switch c.Request.Method {
	case http.MethodGet:
		items, err := h.vpsSvc.ListFirewallRules(c, inst)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": items})
	case http.MethodPost:
		var payload vpsFirewallRuleCreatePayload
		if err := bindJSON(c, &payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
			return
		}
		req := appshared.AutomationFirewallRuleCreate{
			Direction: strings.TrimSpace(payload.Direction),
			Protocol:  strings.TrimSpace(payload.Protocol),
			Method:    strings.TrimSpace(payload.Method),
			Port:      strings.TrimSpace(payload.Port),
			IP:        strings.TrimSpace(payload.IP),
		}
		if payload.Priority != nil {
			req.Priority = *payload.Priority
		}
		if req.Direction == "" || req.Protocol == "" || req.Method == "" || req.Port == "" || req.IP == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
			return
		}
		if err := h.vpsSvc.AddFirewallRule(c, inst, req); err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": domain.ErrMethodNotAllowed.Error()})
	}
}

func (h *Handler) VPSFirewallDelete(c *gin.Context) {
	var uri vpsFirewallRuleURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "firewall", "防火墙") {
		return
	}
	if err := h.vpsSvc.DeleteFirewallRule(c, inst, uri.RuleID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, appshared.ErrNotSupported) {
			status = http.StatusNotImplemented
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSPortMappings(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "port_mapping", "端口映射") {
		return
	}
	switch c.Request.Method {
	case http.MethodGet:
		items, err := h.vpsSvc.ListPortMappings(c, inst)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": items})
	case http.MethodPost:
		var payload portMappingPayload
		if err := bindJSON(c, &payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
			return
		}
		cap := h.resolveVPSAutomationCapability(c, inst)
		if payload.Protocol == "" && cap != nil && len(cap.PortMappingProtocols) > 0 {
			if !slices.Contains(cap.PortMappingProtocols, "tcp") {
				c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrPortProtocolUnsupported.Error()})
				return
			}
			payload.Protocol = "tcp"
		}
		if payload.Protocol != "" {
			if cap == nil || !slices.Contains(cap.PortMappingProtocols, payload.Protocol) {
				c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrPortProtocolUnsupported.Error()})
				return
			}
		}
		req := appshared.AutomationPortMappingCreate{
			Protocol: payload.Protocol,
			Name:     strings.TrimSpace(payload.Name),
			Sport:    payload.Sport.String(),
			Dport:    int64(payload.Dport),
		}
		if err := h.vpsSvc.AddPortMapping(c, inst, req); err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, appshared.ErrNotSupported) {
				status = http.StatusNotImplemented
			}
			c.JSON(status, gin.H{"error": userOperationError(err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": domain.ErrMethodNotAllowed.Error()})
	}
}

type portMappingPayload struct {
	Protocol string      `json:"protocol" validate:"omitempty,oneof=tcp udp tcp+udp"`
	Name     string      `json:"name"`
	Sport    mappingPort `json:"sport" validate:"omitempty,min=1,max=65535"`
	Dport    mappingPort `json:"dport" validate:"required,min=1,max=65535"`
}

// Older clients send quoted ports. An omitted or blank external port requests
// automatic allocation. Never truncate a fractional port to another service.
type mappingPort int64

func (p *mappingPort) UnmarshalJSON(raw []byte) error {
	text := string(raw)
	if text == "null" {
		text = ""
	} else if raw[0] == '"' {
		if err := json.Unmarshal(raw, &text); err != nil {
			return err
		}
		text = strings.TrimSpace(text)
	}
	if text == "" {
		*p = 0
		return nil
	}
	n, err := strconv.ParseUint(text, 10, 16)
	if err != nil || n == 0 {
		return domain.ErrInvalidBody
	}
	*p = mappingPort(n)
	return nil
}

func (p mappingPort) String() string {
	if p == 0 {
		return ""
	}
	return strconv.FormatInt(int64(p), 10)
}

func (h *Handler) VPSPortCandidates(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "port_mapping", "端口映射") {
		return
	}
	var query vpsKeywordsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	keywords := strings.TrimSpace(query.Keywords)
	items, err := h.vpsSvc.FindPortCandidates(c, inst, keywords)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, appshared.ErrNotSupported) {
			status = http.StatusNotImplemented
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) VPSPortMappingDelete(c *gin.Context) {
	var uri vpsPortMappingURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "port_mapping", "端口映射") {
		return
	}
	if err := h.vpsSvc.DeletePortMapping(c, inst, uri.MappingID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, appshared.ErrNotSupported) {
			status = http.StatusNotImplemented
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) TicketCreate(c *gin.Context) {
	var payload struct {
		Subject   string `json:"subject"`
		Content   string `json:"content"`
		Resources []struct {
			ResourceType string `json:"resource_type"`
			ResourceID   int64  `json:"resource_id"`
			ResourceName string `json:"resource_name"`
		} `json:"resources"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	resources := make([]domain.TicketResource, 0, len(payload.Resources))
	for _, res := range payload.Resources {
		resources = append(resources, domain.TicketResource{ResourceType: res.ResourceType, ResourceID: res.ResourceID, ResourceName: res.ResourceName})
	}
	ticket, messages, resItems, err := h.ticketSvc.Create(c, getUserID(c), payload.Subject, payload.Content, resources)
	if err != nil {
		if err == appshared.ErrInvalidInput {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	msgDTOs := make([]TicketMessageDTO, 0, len(messages))
	for _, msg := range messages {
		msgDTOs = append(msgDTOs, toTicketMessageDTO(msg, msg.SenderName, msg.SenderQQ))
	}
	resDTOs := make([]TicketResourceDTO, 0, len(resItems))
	for _, res := range resItems {
		resDTOs = append(resDTOs, toTicketResourceDTO(res))
	}
	c.JSON(http.StatusOK, gin.H{"ticket": toTicketDTO(ticket), "messages": msgDTOs, "resources": resDTOs})
}

func (h *Handler) TicketList(c *gin.Context) {
	var query ticketStatusQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	status := strings.TrimSpace(query.Status)
	limit, offset := paging(c)
	userID := getUserID(c)
	filter := appshared.TicketFilter{UserID: &userID, Status: status, Limit: limit, Offset: offset}
	items, total, err := h.ticketSvc.List(c, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": userOperationError(err)})
		return
	}
	resp := make([]TicketDTO, 0, len(items))
	for _, item := range items {
		resp = append(resp, toTicketDTO(item))
	}
	c.JSON(http.StatusOK, gin.H{"items": resp, "total": total})
}

func (h *Handler) TicketDetail(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	ticket, messages, resources, err := h.ticketSvc.GetDetail(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if ticket.UserID != getUserID(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": domain.ErrForbidden.Error()})
		return
	}
	msgDTOs := make([]TicketMessageDTO, 0, len(messages))
	for _, msg := range messages {
		msgDTOs = append(msgDTOs, toTicketMessageDTO(msg, msg.SenderName, msg.SenderQQ))
	}
	resDTOs := make([]TicketResourceDTO, 0, len(resources))
	for _, res := range resources {
		resDTOs = append(resDTOs, toTicketResourceDTO(res))
	}
	c.JSON(http.StatusOK, gin.H{"ticket": toTicketDTO(ticket), "messages": msgDTOs, "resources": resDTOs})
}

func (h *Handler) TicketMessageCreate(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	ticket, err := h.ticketSvc.Get(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if ticket.UserID != getUserID(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": domain.ErrForbidden.Error()})
		return
	}
	var payload struct {
		Content string `json:"content"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	msg, err := h.ticketSvc.AddMessage(c, ticket, getUserID(c), "user", payload.Content)
	if err != nil {
		if err == appshared.ErrForbidden {
			c.JSON(http.StatusForbidden, gin.H{"error": domain.ErrTicketClosed.Error()})
			return
		}
		if err == appshared.ErrInvalidInput {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, toTicketMessageDTO(msg, msg.SenderName, msg.SenderQQ))
}

func (h *Handler) TicketClose(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	ticket, err := h.ticketSvc.Get(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if err := h.ticketSvc.Close(c, ticket, getUserID(c)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": domain.ErrForbidden.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) VPSEmergencyRenew(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	_, err = h.orderSvc.CreateEmergencyRenewOrder(c, getUserID(c), inst.ID)
	if err != nil {
		status := http.StatusBadRequest
		if err == appshared.ErrConflict {
			status = http.StatusConflict
		} else if err == appshared.ErrForbidden {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	updated, _ := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	c.JSON(http.StatusOK, h.toVPSInstanceDTOWithLifecycle(c, updated))
}

func (h *Handler) VPSRenewOrder(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		RenewDays      int `json:"renew_days"`
		DurationMonths int `json:"duration_months"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	order, err := h.orderSvc.CreateRenewOrder(c, getUserID(c), uri.ID, payload.RenewDays, payload.DurationMonths)
	if err != nil {
		status := http.StatusBadRequest
		if err == appshared.ErrRealNameRequired || err == appshared.ErrForbidden {
			status = http.StatusForbidden
		} else if errors.Is(err, appshared.ErrConflict) {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, toOrderDTO(order))
}

func (h *Handler) VPSResizeOrder(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		Spec            *appshared.CartSpec `json:"spec"`
		TargetPackageID int64               `json:"target_package_id"`
		ResetAddons     bool                `json:"reset_addons"`
		ScheduledAt     string              `json:"scheduled_at"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	var scheduledAt *time.Time
	if strings.TrimSpace(payload.ScheduledAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.ScheduledAt))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidScheduledAt.Error()})
			return
		}
		scheduledAt = &t
	}
	order, _, err := h.orderSvc.CreateResizeOrder(c, getUserID(c), uri.ID, payload.Spec, payload.TargetPackageID, payload.ResetAddons, scheduledAt)
	if err != nil {
		status := http.StatusBadRequest
		if err == appshared.ErrRealNameRequired || err == appshared.ErrForbidden || err == appshared.ErrResizeDisabled {
			status = http.StatusForbidden
		} else if err == appshared.ErrResizeInProgress || err == appshared.ErrConflict {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": toOrderDTO(order)})
}

func (h *Handler) VPSResizeQuote(c *gin.Context) {
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		Spec            *appshared.CartSpec `json:"spec"`
		TargetPackageID int64               `json:"target_package_id"`
		ResetAddons     bool                `json:"reset_addons"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	quote, targetSpec, err := h.orderSvc.QuoteResizeOrder(c, getUserID(c), uri.ID, payload.Spec, payload.TargetPackageID, payload.ResetAddons)
	if err != nil {
		status := http.StatusBadRequest
		if err == appshared.ErrRealNameRequired || err == appshared.ErrForbidden || err == appshared.ErrResizeDisabled {
			status = http.StatusForbidden
		} else if err == appshared.ErrResizeInProgress || err == appshared.ErrConflict {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	resp := quote.ToPayload(uri.ID, targetSpec)
	resp["charge_amount"] = centsToFloat(quote.ChargeAmount)
	resp["refund_amount"] = centsToFloat(quote.RefundAmount)
	c.JSON(http.StatusOK, gin.H{"quote": resp})
}

func (h *Handler) VPSRefund(c *gin.Context) {
	if h.orderSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrOrdersDisabled.Error()})
		return
	}
	var uri vpsIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	inst, err := h.vpsSvc.Get(c, uri.ID, getUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if h.denyIfFeatureDisabled(c, inst, "refund", "退款") {
		return
	}
	var payload struct {
		Reason string `json:"reason"`
	}
	if err := bindJSONOptional(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	order, amount, err := h.orderSvc.CreateRefundOrder(c, getUserID(c), uri.ID, payload.Reason)
	if err != nil {
		status := http.StatusBadRequest
		if err == appshared.ErrForbidden {
			status = http.StatusForbidden
		} else if err == appshared.ErrConflict {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": userOperationError(err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": toOrderDTO(order), "refund_amount": centsToFloat(amount)})
}

func (h *Handler) denyIfFeatureDisabled(c *gin.Context, inst domain.VPSInstance, feature, label string) bool {
	if h.packageFeatureAllowed(c, inst, feature, true) {
		return false
	}
	c.JSON(http.StatusForbidden, gin.H{"error": label + "功能未启用"})
	return true
}
