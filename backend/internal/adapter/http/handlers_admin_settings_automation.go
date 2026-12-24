package http

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"

	"strings"

	"xiaoheiplay/internal/domain"
)

func (h *Handler) AdminAPIKeys(c *gin.Context) {
	limit, offset := paging(c)
	items, total, err := h.adminSvc.ListAPIKeys(c, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": toAPIKeyDTOs(items), "total": total})
}

func (h *Handler) AdminAPIKeyCreate(c *gin.Context) {
	var payload struct {
		Name              string   `json:"name"`
		PermissionGroupID *int64   `json:"permission_group_id"`
		Scopes            []string `json:"scopes"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	raw, key, err := h.adminSvc.CreateAPIKey(c, getUserID(c), payload.Name, payload.PermissionGroupID, payload.Scopes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"api_key": raw, "record": toAPIKeyDTO(key)})
}

func (h *Handler) AdminAPIKeyUpdate(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		Status string `json:"status"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	status := domain.APIKeyStatus(payload.Status)
	if err := h.adminSvc.UpdateAPIKeyStatus(c, getUserID(c), uri.ID, status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminSettingsList(c *gin.Context) {
	items, err := h.adminSvc.ListSettings(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": toSettingDTOs(items)})
}

func (h *Handler) AdminSettingsUpdate(c *gin.Context) {
	var payload struct {
		Key   string `json:"key"`
		Value string `json:"value"`
		Items []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"items"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}

	// 批量更新模式
	if len(payload.Items) > 0 {
		normalizedItems := make([]struct {
			Key   string
			Value string
		}, 0, len(payload.Items))

		// 验证所有配置项
		for _, item := range payload.Items {
			if strings.TrimSpace(item.Key) == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidKey.Error()})
				return
			}
			normalizedValue, err := validateAndNormalizeSettingValue(item.Key, item.Value)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			normalizedItems = append(normalizedItems, struct {
				Key   string
				Value string
			}{
				Key:   item.Key,
				Value: normalizedValue,
			})
		}

		// 执行更新
		for _, item := range normalizedItems {
			if err := h.adminSvc.UpdateSetting(c, getUserID(c), item.Key, item.Value); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
		}
	} else {
		// 单个更新模式
		if strings.TrimSpace(payload.Key) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidKey.Error()})
			return
		}

		normalizedValue, err := validateAndNormalizeSettingValue(payload.Key, payload.Value)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := h.adminSvc.UpdateSetting(c, getUserID(c), payload.Key, normalizedValue); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func validateAndNormalizeSettingValue(key, value string) (string, error) {
	switch key {
	case "copyright_text":
		if strings.TrimSpace(value) == "" {
			return "", domain.ErrCopyrightRequired
		}
		if len([]rune(value)) > 200 {
			return "", domain.ErrCopyrightTooLong
		}
		return value, nil
	case "beian_info_list":
		if err := validateBeianInfoList(value); err != nil {
			return "", err
		}
		return value, nil
	case "admin_path":
		normalizedPath := strings.TrimSpace(value)
		if err := ValidateAdminPath(normalizedPath); err != nil {
			return "", err
		}
		return normalizedPath, nil
	default:
		return value, nil
	}
}

// validateBeianInfoList 验证备案信息列表的格式
func validateBeianInfoList(value string) error {
	value = strings.TrimSpace(value)
	if value == "" || value == "[]" {
		return nil
	}

	var beianList []struct {
		Number  string `json:"number"`
		IconURL string `json:"icon_url"`
		LinkURL string `json:"link_url"`
	}

	if err := json.Unmarshal([]byte(value), &beianList); err != nil {
		return fmt.Errorf("备案信息格式错误: %w", err)
	}

	for i, beian := range beianList {
		// 如果填写了任何字段，备案号必填
		if (beian.IconURL != "" || beian.LinkURL != "") && strings.TrimSpace(beian.Number) == "" {
			return domain.MissingBeianNumber(i + 1)
		}
	}

	return nil
}

func (h *Handler) AdminPushTokenRegister(c *gin.Context) {
	if h.pushSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var payload struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
		DeviceID string `json:"device_id"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if err := h.pushSvc.RegisterToken(c, getUserID(c), payload.Platform, payload.Token, payload.DeviceID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminPushTokenDelete(c *gin.Context) {
	if h.pushSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var payload struct {
		Token string `json:"token"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if err := h.pushSvc.RemoveToken(c, getUserID(c), payload.Token); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminDebugStatus(c *gin.Context) {
	if h.adminSvc == nil && h.settingsSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	enabled := strings.ToLower(h.getSettingValueByKey(c, "debug_enabled")) == "true"
	c.JSON(http.StatusOK, gin.H{"enabled": enabled})
}

func (h *Handler) AdminDebugStatusUpdate(c *gin.Context) {
	if h.adminSvc == nil && h.settingsSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var payload struct {
		Enabled bool `json:"enabled"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if err := h.adminSvc.UpdateSetting(c, getUserID(c), "debug_enabled", boolToString(payload.Enabled)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminDebugLogs(c *gin.Context) {
	if h.adminSvc == nil && h.settingsSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	if strings.ToLower(h.getSettingValueByKey(c, "debug_enabled")) != "true" {
		c.JSON(http.StatusForbidden, gin.H{"error": domain.ErrDebugDisabled.Error()})
		return
	}
	limit, offset := paging(c)
	var query struct {
		Types   string `form:"types"`
		OrderID *int64 `form:"order_id" binding:"omitempty,gt=0"`
		Target  string `form:"target"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	types := strings.ToLower(strings.TrimSpace(query.Types))
	includeAll := types == ""
	includeType := func(name string) bool {
		if includeAll {
			return true
		}
		for _, item := range strings.Split(types, ",") {
			if strings.TrimSpace(item) == name {
				return true
			}
		}
		return false
	}

	resp := gin.H{}
	if includeType("audit") && h.adminSvc != nil {
		items, total, err := h.adminSvc.ListAuditLogs(c, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListAuditLogsError.Error()})
			return
		}
		resp["audit_logs"] = gin.H{"items": toAdminAuditLogDTOs(items), "total": total}
	}
	if includeType("automation") && h.autoLogSvc != nil {
		orderID := int64(0)
		if query.OrderID != nil {
			orderID = *query.OrderID
		}
		items, total, err := h.autoLogSvc.List(c, orderID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListAutomationLogsError.Error()})
			return
		}
		resp["automation_logs"] = gin.H{"items": toAutomationLogDTOs(items), "total": total}
	}
	if includeType("sync") && h.integration != nil {
		items, total, err := h.integration.ListSyncLogs(c, query.Target, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListSyncLogsError.Error()})
			return
		}
		resp["sync_logs"] = gin.H{"items": toIntegrationSyncLogDTOs(items), "total": total}
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) AdminAutomationConfig(c *gin.Context) {
	if h.pluginAdmin == nil {
		c.JSON(http.StatusOK, gin.H{
			"base_url":      "",
			"api_key":       "",
			"enabled":       false,
			"timeout_sec":   12,
			"retry":         0,
			"dry_run":       false,
			"configured":    false,
			"compat_mode":   false,
			"plugins_ready": false,
			"config_source": "goods_type",
		})
		return
	}
	c.JSON(http.StatusConflict, gin.H{"error": domain.ErrUseGoodsConfig.Error(), "code": "goods_type_required", "redirect_path": "/admin/catalog"})
}

// A global write can no longer safely choose a target goods type.
func (h *Handler) AdminAutomationConfigUpdate(c *gin.Context) {
	if h.pluginAdmin == nil {
		c.JSON(http.StatusOK, gin.H{"ok": true, "plugins_ready": false})
		return
	}
	c.JSON(http.StatusConflict, gin.H{"error": domain.ErrUseGoodsConfig.Error(), "code": "goods_type_required", "redirect_path": "/admin/catalog"})
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	default:
		return fmt.Sprintf("%v", t)
	}
}

func (h *Handler) AdminAutomationSync(c *gin.Context) {
	if h.integration == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var query struct {
		Mode  string   `form:"mode" binding:"omitempty,oneof=merge replace"`
		Scope []string `form:"scope" binding:"omitempty,min=1,max=4,dive,oneof=regions lines products images"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	result, err := h.integration.SyncAutomation(c, query.Mode, query.Scope...)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) AdminAutomationSyncLogs(c *gin.Context) {
	if h.integration == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	limit, offset := paging(c)
	var query struct {
		Target string `form:"target"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	items, total, err := h.integration.ListSyncLogs(c, query.Target, limit, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": toIntegrationSyncLogDTOs(items), "total": total})
}
