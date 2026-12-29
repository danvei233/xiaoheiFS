package http

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	appcatalog "xiaoheiplay/internal/app/catalog"
	appintegration "xiaoheiplay/internal/app/integration"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/permissions"
)

func (h *Handler) AdminGoodsTypes(c *gin.Context) {
	if h.goodsTypes == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	items, err := h.goodsTypes.List(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	type goodsTypeItem struct {
		domain.GoodsType
		PluginBaseURL string `json:"plugin_base_url,omitempty"`
	}
	out := make([]goodsTypeItem, 0, len(items))
	for _, gt := range items {
		it := goodsTypeItem{GoodsType: gt}
		if gt.AutomationPluginID != "" && gt.AutomationInstanceID != "" {
			if cfgJSON, err := h.goodsTypes.Config(c, gt); err == nil {
				var cfg struct {
					BaseURL string `json:"base_url"`
				}
				if json.Unmarshal([]byte(cfgJSON), &cfg) == nil {
					it.PluginBaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
				}
			}
		}
		out = append(out, it)
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

func (h *Handler) AdminGoodsConfig(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil || h.goodsTypes == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	gt, err := h.goodsTypes.Get(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	raw, err := h.goodsTypes.Config(c, gt)
	if err != nil {
		writePluginHandlerError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"plugin_id": gt.AutomationPluginID, "config_json": raw})
}

func (h *Handler) AdminGoodsTypeCreate(c *gin.Context) {
	if h.goodsTypes == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var payload struct {
		Code               string  `json:"code"`
		Name               string  `json:"name"`
		Active             bool    `json:"active"`
		SortOrder          int     `json:"sort_order"`
		AutomationPluginID string  `json:"automation_plugin_id"`
		Config             *string `json:"automation_config_json" binding:"omitempty,max=262144"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	gt := &domain.GoodsType{
		Code:               strings.TrimSpace(payload.Code),
		Name:               strings.TrimSpace(payload.Name),
		Active:             payload.Active,
		SortOrder:          payload.SortOrder,
		AutomationCategory: "automation",
		AutomationPluginID: strings.TrimSpace(payload.AutomationPluginID),
	}
	if err := h.goodsTypes.Save(c, gt, payload.Config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.Config != nil && h.adminSvc != nil {
		h.adminSvc.Audit(c, getUserID(c), "goods_type.config_update", "goods_type", strconv.FormatInt(gt.ID, 10), gin.H{"plugin_id": gt.AutomationPluginID})
	}
	c.JSON(http.StatusOK, gt)
}

func (h *Handler) AdminGoodsTypeUpdate(c *gin.Context) {
	if h.goodsTypes == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		Code               string  `json:"code"`
		Name               string  `json:"name"`
		Active             bool    `json:"active"`
		SortOrder          int     `json:"sort_order"`
		AutomationPluginID string  `json:"automation_plugin_id"`
		Config             *string `json:"automation_config_json" binding:"omitempty,max=262144"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	gt := domain.GoodsType{
		ID:                 uri.ID,
		Code:               strings.TrimSpace(payload.Code),
		Name:               strings.TrimSpace(payload.Name),
		Active:             payload.Active,
		SortOrder:          payload.SortOrder,
		AutomationCategory: "automation",
		AutomationPluginID: strings.TrimSpace(payload.AutomationPluginID),
	}
	if err := h.goodsTypes.Save(c, &gt, payload.Config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.Config != nil && h.adminSvc != nil {
		h.adminSvc.Audit(c, getUserID(c), "goods_type.config_update", "goods_type", strconv.FormatInt(gt.ID, 10), gin.H{"plugin_id": gt.AutomationPluginID})
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminGoodsTypeDelete(c *gin.Context) {
	if h.goodsTypes == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if err := h.goodsTypes.Delete(c, uri.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminGoodsTypeSyncAutomation(c *gin.Context) {
	if h.integration == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if c.Query("review") == "1" {
		var req appintegration.ReviewRequest
		if err := bindJSON(c, &req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
			return
		}
		provider, ok := h.integration.(interface {
			ReviewCatalog(context.Context, int64, appintegration.ReviewRequest) (appintegration.ReviewResult, error)
		})
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
			return
		}
		res, err := provider.ReviewCatalog(c.Request.Context(), uri.ID, req)
		if err != nil {
			switch err {
			case domain.ErrCatalogUnavailable, domain.ErrCatalogSelection, domain.ErrCatalogStale, domain.ErrCatalogSource:
				c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "读取上游或保存目录失败，请检查插件连接和同步范围"})
			}
			return
		}
		c.JSON(http.StatusOK, res)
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
	result, err := h.integration.SyncAutomationForGoodsType(c, uri.ID, query.Mode, query.Scope...)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) AdminGoodsTypeAutomationOptions(c *gin.Context) {
	if h.integration == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	provider, ok := h.integration.(interface {
		ListAutomationCatalogOptions(ctx context.Context, goodsTypeID int64) (appintegration.AutomationCatalogOptions, error)
	})
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	options, err := provider.ListAutomationCatalogOptions(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, options)
}

func (h *Handler) AdminGoodsTypeCapabilitiesGet(c *gin.Context) {
	if h.goodsTypes == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	gt, err := h.goodsTypes.Get(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	resizeEnabled, resizeSource := h.goodsTypeCapabilityResolvedValue(c, uri.ID, "resize", "resize_enabled", true)
	refundEnabled, refundSource := h.goodsTypeCapabilityResolvedValue(c, uri.ID, "refund", "refund_enabled", true)
	raw := h.getGoodsTypeCapabilityPolicy(c, uri.ID)
	cap, _ := h.goodsTypes.Capabilities(gt, true)
	profile, e := h.goodsTypes.Provider(c, gt)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"goods_type_id": uri.ID,
		"automation":    cap, "provider": profile, "provider_unavailable": e != nil,
		"disabled": raw.Disabled, "disabled_protocols": raw.DisabledProtocols,
		"resize_enabled":            resizeEnabled,
		"refund_enabled":            refundEnabled,
		"resize_source":             resizeSource,
		"refund_source":             refundSource,
		"goods_type_resize_enabled": raw.ResizeEnabled,
		"goods_type_refund_enabled": raw.RefundEnabled,
	})
}

func (h *Handler) AdminGoodsTypeCapabilitiesUpdate(c *gin.Context) {
	if h.goodsTypes == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if _, err := h.goodsTypes.Get(c, uri.ID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	var payload struct {
		Disabled          []string `json:"disabled" validate:"omitempty,max=32,dive,oneof=port_mapping firewall backup snapshot vnc reinstall reset_password panel_login"`
		DisabledProtocols []string `json:"disabled_protocols" validate:"omitempty,max=3,dive,oneof=tcp udp tcp+udp"`
		ResizeEnabled     *bool    `json:"resize_enabled"`
		RefundEnabled     *bool    `json:"refund_enabled"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	prior := h.getGoodsTypeCapabilityPolicy(c, uri.ID)
	if payload.Disabled == nil {
		payload.Disabled = prior.Disabled
	}
	if payload.DisabledProtocols == nil {
		payload.DisabledProtocols = prior.DisabledProtocols
	}
	if err := h.saveGoodsTypeCapabilityPolicy(c, uri.ID, packageCapabilityPolicy{
		Disabled: payload.Disabled, DisabledProtocols: payload.DisabledProtocols,
		ResizeEnabled: payload.ResizeEnabled,
		RefundEnabled: payload.RefundEnabled,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminUploadCreate(c *gin.Context) {
	if h.uploadSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrFileRequired.Error()})
		return
	}
	const maxUploadSize = 20 << 20
	if file.Size > maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrFileTooLarge.Error()})
		return
	}
	opened, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrFileOpenFailed.Error()})
		return
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(opened, head)
	_ = opened.Close()
	detected := http.DetectContentType(head[:n])
	allowed := map[string]bool{
		"image/png":  true,
		"image/jpeg": true,
		"image/gif":  true,
		"image/webp": true,
	}
	if !allowed[detected] {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrUnsupportedFileType.Error()})
		return
	}
	dateDir := time.Now().Format("20060102")
	if err := os.MkdirAll(filepath.Join("uploads", dateDir), 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrUploadDirError.Error()})
		return
	}
	name := buildUploadName(detected)
	localPath := filepath.Join("uploads", dateDir, name)
	if err := c.SaveUploadedFile(file, localPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrSaveFailed.Error()})
		return
	}
	url := "/uploads/" + dateDir + "/" + name
	item := domain.Upload{Name: file.Filename, Path: localPath, URL: url, Mime: detected, Size: file.Size, UploaderID: getUserID(c)}
	if err := h.uploadSvc.Create(c, &item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toUploadDTO(item))
}

func (h *Handler) AdminUploads(c *gin.Context) {
	if h.uploadSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	limit, offset := paging(c)
	items, total, err := h.uploadSvc.List(c, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resp := make([]UploadDTO, 0, len(items))
	for _, item := range items {
		resp = append(resp, toUploadDTO(item))
	}
	c.JSON(http.StatusOK, gin.H{"items": resp, "total": total})
}

func validateCMSPageKey(page string) error {
	page = strings.TrimSpace(page)
	if page == "" {
		return domain.ErrCMSPageRequired
	}
	if strings.Contains(page, "..") || strings.ContainsAny(page, "/\\") {
		return domain.ErrCMSPageInvalid
	}
	switch strings.ToLower(page) {
	case "api", "admin", "uploads", "assets", "static", "install":
		return domain.ErrCMSPageReserved
	default:
		return nil
	}
}

var mimeToExt = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func buildUploadName(detectedMime string) string {
	ext := mimeToExt[detectedMime]
	if ext == "" {
		ext = ".bin"
	}
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	random := fmt.Sprintf("%x", buf)
	return time.Now().Format("150405") + "_" + random + ext
}

func (h *Handler) AdminPermissions(c *gin.Context) {
	if h.permissionSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	perms, err := h.permissionSvc.ListPermissions(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tree := buildPermissionTree(perms)
	c.JSON(http.StatusOK, tree)
}

func (h *Handler) AdminPermissionsList(c *gin.Context) {
	if h.permissionSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	perms, err := h.permissionSvc.ListPermissions(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	items := make([]permissionItemDTO, 0, len(perms))
	for _, perm := range perms {
		items = append(items, toPermissionDTO(perm))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AdminPermissionDetail(c *gin.Context) {
	if h.permissionSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri struct {
		Code string `uri:"code" binding:"required"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	perm, err := h.permissionSvc.GetPermissionByCode(c, uri.Code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrPermissionNotFound.Error()})
		return
	}
	c.JSON(http.StatusOK, toPermissionDTO(perm))
}

func (h *Handler) AdminPermissionsUpdate(c *gin.Context) {
	if h.permissionSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	var uri struct {
		Code string `uri:"code" binding:"required"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	var payload struct {
		Name         *string `json:"name"`
		FriendlyName *string `json:"friendly_name"`
		Category     *string `json:"category"`
		ParentCode   *string `json:"parent_code"`
		SortOrder    *int    `json:"sort_order"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	perm, err := h.permissionSvc.GetPermissionByCode(c, uri.Code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrPermissionNotFound.Error()})
		return
	}
	if payload.Name != nil {
		perm.Name = strings.TrimSpace(*payload.Name)
	}
	if payload.FriendlyName != nil {
		perm.FriendlyName = strings.TrimSpace(*payload.FriendlyName)
	}
	if payload.Category != nil {
		perm.Category = strings.TrimSpace(*payload.Category)
	}
	if payload.ParentCode != nil {
		perm.ParentCode = strings.TrimSpace(*payload.ParentCode)
	}
	if payload.SortOrder != nil {
		perm.SortOrder = *payload.SortOrder
	}
	if perm.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNameRequired.Error()})
		return
	}
	if perm.Category == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrCategoryRequired.Error()})
		return
	}
	if err := h.permissionSvc.UpsertPermission(c, &perm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toPermissionDTO(perm))
}

func (h *Handler) AdminPermissionsSync(c *gin.Context) {
	if h.permissionSvc == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}
	perms := permissions.GetDefinitions()
	if err := h.permissionSvc.RegisterPermissions(c, perms); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "total": len(perms)})
}

type permissionItemDTO struct {
	Code         string               `json:"code"`
	Name         string               `json:"name"`
	FriendlyName string               `json:"friendly_name"`
	Category     string               `json:"category"`
	ParentCode   string               `json:"parent_code,omitempty"`
	SortOrder    int                  `json:"sort_order"`
	Children     []*permissionItemDTO `json:"children,omitempty"`
}

func toPermissionDTO(perm domain.Permission) permissionItemDTO {
	return permissionItemDTO{
		Code:         perm.Code,
		Name:         perm.Name,
		FriendlyName: perm.FriendlyName,
		Category:     perm.Category,
		ParentCode:   perm.ParentCode,
		SortOrder:    perm.SortOrder,
	}
}

func buildPermissionTree(perms []domain.Permission) []*permissionItemDTO {
	nodes := make(map[string]*permissionItemDTO, len(perms))
	for _, perm := range perms {
		item := toPermissionDTO(perm)
		nodes[perm.Code] = &item
	}

	roots := make([]*permissionItemDTO, 0)
	for _, perm := range perms {
		node := nodes[perm.Code]
		if perm.ParentCode != "" {
			parent, ok := nodes[perm.ParentCode]
			if ok {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}

	sortPermissionNodes(roots)

	return roots
}

func sortPermissionNodes(nodes []*permissionItemDTO) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].SortOrder != nodes[j].SortOrder {
			return nodes[i].SortOrder < nodes[j].SortOrder
		}
		return nodes[i].Code < nodes[j].Code
	})
	for i := range nodes {
		if len(nodes[i].Children) == 0 {
			continue
		}
		sortPermissionNodes(nodes[i].Children)
	}
}

func renderCaptcha(code string) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 120, 40))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{240, 240, 240, 255}}, image.Point{}, draw.Src)
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.RGBA{30, 30, 30, 255}),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(10, 25),
	}
	d.DrawString(code)
	return img
}

func parseHostIDLocal(v string) int64 {
	var id int64
	_, _ = fmt.Sscan(v, &id)
	return id
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

const maxPageLimit = 500

func paging(c *gin.Context) (int, int) {
	limit := 20
	offset := 0
	page := 0

	parseInt := func(key string) (int, bool) {
		raw, ok := c.GetQuery(key)
		if !ok {
			return 0, false
		}
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			return 0, false
		}
		return n, true
	}

	if v, ok := parseInt("limit"); ok {
		limit = v
	}
	if v, ok := parseInt("offset"); ok {
		offset = v
	}
	if v, ok := parseInt("page"); ok {
		page = v
	}
	if v, ok := parseInt("pages"); ok {
		limit = v
	}
	if v, ok := parseInt("page_size"); ok {
		limit = v
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	if offset < 0 {
		offset = 0
	}
	if page > 0 && limit > 0 {
		offset = (page - 1) * limit
	}
	return limit, offset
}

func listVisiblePlanGroups(catalog *appcatalog.Service, ctx *gin.Context) []domain.PlanGroup {
	items, err := catalog.ListPlanGroups(ctx)
	if err != nil {
		return nil
	}
	return filterVisiblePlanGroups(items)
}

func filterVisiblePlanGroups(items []domain.PlanGroup) []domain.PlanGroup {
	if len(items) == 0 {
		return items
	}
	out := make([]domain.PlanGroup, 0, len(items))
	for _, item := range items {
		if item.Active && item.Visible && !item.UpstreamPaused {
			out = append(out, item)
		}
	}
	return out
}

func filterVisiblePackages(items []domain.Package, plans []domain.PlanGroup) []domain.Package {
	if len(items) == 0 {
		return items
	}
	planIndex := make(map[int64]struct{}, len(plans))
	for _, plan := range plans {
		planIndex[plan.ID] = struct{}{}
	}
	out := make([]domain.Package, 0, len(items))
	for _, item := range items {
		if !item.Active || !item.Visible {
			continue
		}
		if _, ok := planIndex[item.PlanGroupID]; !ok {
			continue
		}
		out = append(out, item)
	}
	return out
}

func filterEnabledSystemImages(items []domain.SystemImage, plans []domain.PlanGroup) []domain.SystemImage {
	if len(items) == 0 {
		return items
	}
	out := make([]domain.SystemImage, 0, len(items))
	for _, item := range items {
		if !item.Enabled {
			continue
		}
		out = append(out, item)
	}
	return out
}

func verifyHMAC(body []byte, secret string, signature string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	expected := fmt.Sprintf("%x", mac.Sum(nil))
	return hmac.Equal([]byte(strings.ToLower(signature)), []byte(strings.ToLower(expected)))
}
