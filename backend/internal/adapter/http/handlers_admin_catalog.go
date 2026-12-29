package http

import (
	"context"
	"github.com/gin-gonic/gin"
	"net/http"
	"sort"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/pkg/provider"
)

func (h *Handler) AdminAuditLogs(c *gin.Context) {
	limit, offset := paging(c)
	items, total, err := h.adminSvc.ListAuditLogs(c, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": toAdminAuditLogDTOs(items), "total": total})
}

func (h *Handler) AdminSystemImages(c *gin.Context) {
	var query struct {
		LineID      *int64 `form:"line_id" binding:"omitempty,gt=0"`
		PlanGroupID *int64 `form:"plan_group_id" binding:"omitempty,gt=0"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	lineID := int64(0)
	if query.LineID != nil {
		lineID = *query.LineID
	}
	if query.PlanGroupID != nil {
		plan, err := h.catalogSvc.GetPlanGroup(c, *query.PlanGroupID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrPlanGroupNotFound.Error()})
			return
		}
		if plan.LineID <= 0 {
			c.JSON(http.StatusOK, gin.H{"items": []SystemImageDTO{}})
			return
		}
		lineID = plan.LineID
	}
	items, err := h.catalogSvc.ListSystemImages(c, lineID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	dtos := toSystemImageDTOs(items)
	if len(dtos) > 0 {
		imageIDs := make([]int64, 0, len(items))
		for _, it := range items {
			imageIDs = append(imageIDs, it.ID)
		}
		if lineNames, err := h.catalogSvc.ListImageLineNames(c, imageIDs); err == nil {
			for i := range dtos {
				dtos[i].LineNames = lineNames[dtos[i].ID]
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"items": dtos})
}

func (h *Handler) AdminRegions(c *gin.Context) {
	var query struct {
		GoodsTypeID *int64 `form:"goods_type_id" binding:"omitempty,gt=0"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	goodsTypeID := int64(0)
	if query.GoodsTypeID != nil {
		goodsTypeID = *query.GoodsTypeID
	}
	items, err := h.catalogSvc.ListRegions(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	if goodsTypeID > 0 {
		filtered := make([]domain.Region, 0, len(items))
		for _, item := range items {
			if item.GoodsTypeID == goodsTypeID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	rows := toRegionDTOs(items)
	if svc, ok := h.integration.(interface {
		RegionBindings(context.Context, int64) (map[int64]int64, error)
	}); ok && goodsTypeID > 0 {
		if bindings, err := svc.RegionBindings(c.Request.Context(), goodsTypeID); err == nil {
			for i := range rows {
				rows[i].UpstreamID = bindings[rows[i].ID]
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

func (h *Handler) AdminRegionCreate(c *gin.Context) {
	var payload RegionDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	region := regionDTOToDomain(payload)
	if region.GoodsTypeID <= 0 {
		region.GoodsTypeID = h.defaultGoodsTypeID(c)
	}
	if err := h.catalogSvc.CreateRegion(c, &region); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toRegionDTO(region))
}

func (h *Handler) AdminRegionUpdate(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload RegionDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	payload.ID = uri.ID
	region := regionDTOToDomain(payload)
	if region.GoodsTypeID <= 0 {
		if current, err := h.catalogSvc.GetRegion(c, uri.ID); err == nil && current.GoodsTypeID > 0 {
			region.GoodsTypeID = current.GoodsTypeID
		}
	}
	if err := h.catalogSvc.UpdateRegion(c, region); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toRegionDTO(region))
}

func (h *Handler) AdminRegionDelete(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if err := h.catalogSvc.DeleteRegion(c, uri.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// AdminRegionSetActive 需求2：地区启用/禁用开关
// 独立端点，不受插件 catalog_readonly 只读限制影响。
// 仅修改 Active 字段；不触发 HostAgent 联动（地区 code 归属 HostAgent server_area 属于主机级字段，
// 本地启停不需要传回上游，仅作为前台展示与下单准入的闸门）。
func (h *Handler) AdminRegionSetActive(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		Active *bool `json:"active"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if payload.Active == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if err := h.catalogSvc.SetRegionActive(c, uri.ID, *payload.Active); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminRegionBulkDelete(c *gin.Context) {
	var payload struct {
		IDs []int64 `json:"ids"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if len(payload.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrIdsRequired.Error()})
		return
	}
	for _, id := range payload.IDs {
		if err := h.catalogSvc.DeleteRegion(c, id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminPlanGroups(c *gin.Context) {
	var query struct {
		GoodsTypeID *int64 `form:"goods_type_id" binding:"omitempty,gt=0"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	goodsTypeID := int64(0)
	if query.GoodsTypeID != nil {
		goodsTypeID = *query.GoodsTypeID
	}
	items, err := h.catalogSvc.ListPlanGroups(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	if goodsTypeID > 0 {
		filtered := make([]domain.PlanGroup, 0, len(items))
		for _, item := range items {
			if item.GoodsTypeID == goodsTypeID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	c.JSON(http.StatusOK, gin.H{"items": toPlanGroupDTOs(items)})
}

func (h *Handler) AdminLines(c *gin.Context) {
	h.AdminPlanGroups(c)
}

func (h *Handler) AdminPlanGroupCreate(c *gin.Context) {
	var payload PlanGroupDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	plan := planGroupDTOToDomain(payload)
	if plan.RegionID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidRegionId.Error()})
		return
	}
	if region, err := h.catalogSvc.GetRegion(c, plan.RegionID); err == nil {
		plan.GoodsTypeID = region.GoodsTypeID
	}
	if plan.GoodsTypeID <= 0 {
		plan.GoodsTypeID = h.defaultGoodsTypeID(c)
	}
	if err := h.catalogSvc.CreatePlanGroup(c, &plan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toPlanGroupDTO(plan))
}

func (h *Handler) AdminLineCreate(c *gin.Context) {
	h.AdminPlanGroupCreate(c)
}

func (h *Handler) AdminPlanGroupUpdate(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		RegionID          *int64   `json:"region_id"`
		Name              *string  `json:"name"`
		LineID            *int64   `json:"line_id"`
		UnitCore          *float64 `json:"unit_core"`
		UnitMem           *float64 `json:"unit_mem"`
		UnitDisk          *float64 `json:"unit_disk"`
		UnitBW            *float64 `json:"unit_bw"`
		AddCoreMin        *int     `json:"add_core_min"`
		AddCoreMax        *int     `json:"add_core_max"`
		AddCoreStep       *int     `json:"add_core_step"`
		AddMemMin         *int     `json:"add_mem_min"`
		AddMemMax         *int     `json:"add_mem_max"`
		AddMemStep        *int     `json:"add_mem_step"`
		AddDiskMin        *int     `json:"add_disk_min"`
		AddDiskMax        *int     `json:"add_disk_max"`
		AddDiskStep       *int     `json:"add_disk_step"`
		AddBWMin          *int     `json:"add_bw_min"`
		AddBWMax          *int     `json:"add_bw_max"`
		AddBWStep         *int     `json:"add_bw_step"`
		Active            *bool    `json:"active"`
		Visible           *bool    `json:"visible"`
		CapacityRemaining *int     `json:"capacity_remaining"`
		SortOrder         *int     `json:"sort_order"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	plan, err := h.catalogSvc.GetPlanGroup(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if payload.RegionID != nil {
		plan.RegionID = *payload.RegionID
		if region, err := h.catalogSvc.GetRegion(c, plan.RegionID); err == nil && region.GoodsTypeID > 0 {
			plan.GoodsTypeID = region.GoodsTypeID
		}
	}
	if payload.Name != nil {
		plan.Name = *payload.Name
	}
	if payload.LineID != nil {
		plan.LineID = *payload.LineID
	}
	if payload.UnitCore != nil {
		plan.UnitCore = floatToCents(*payload.UnitCore)
	}
	if payload.UnitMem != nil {
		plan.UnitMem = floatToCents(*payload.UnitMem)
	}
	if payload.UnitDisk != nil {
		plan.UnitDisk = floatToCents(*payload.UnitDisk)
	}
	if payload.UnitBW != nil {
		plan.UnitBW = floatToCents(*payload.UnitBW)
	}
	if payload.AddCoreMin != nil {
		plan.AddCoreMin = *payload.AddCoreMin
	}
	if payload.AddCoreMax != nil {
		plan.AddCoreMax = *payload.AddCoreMax
	}
	if payload.AddCoreStep != nil {
		plan.AddCoreStep = *payload.AddCoreStep
	}
	if payload.AddMemMin != nil {
		plan.AddMemMin = *payload.AddMemMin
	}
	if payload.AddMemMax != nil {
		plan.AddMemMax = *payload.AddMemMax
	}
	if payload.AddMemStep != nil {
		plan.AddMemStep = *payload.AddMemStep
	}
	if payload.AddDiskMin != nil {
		plan.AddDiskMin = *payload.AddDiskMin
	}
	if payload.AddDiskMax != nil {
		plan.AddDiskMax = *payload.AddDiskMax
	}
	if payload.AddDiskStep != nil {
		plan.AddDiskStep = *payload.AddDiskStep
	}
	if payload.AddBWMin != nil {
		plan.AddBWMin = *payload.AddBWMin
	}
	if payload.AddBWMax != nil {
		plan.AddBWMax = *payload.AddBWMax
	}
	if payload.AddBWStep != nil {
		plan.AddBWStep = *payload.AddBWStep
	}
	if payload.Active != nil {
		plan.Active = *payload.Active
	}
	if payload.Visible != nil {
		plan.Visible = *payload.Visible
	}
	if payload.CapacityRemaining != nil {
		plan.CapacityRemaining = *payload.CapacityRemaining
	}
	if payload.SortOrder != nil {
		plan.SortOrder = *payload.SortOrder
	}
	if err := h.catalogSvc.UpdatePlanGroup(c, plan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toPlanGroupDTO(plan))
}

func (h *Handler) AdminLineUpdate(c *gin.Context) {
	h.AdminPlanGroupUpdate(c)
}

func (h *Handler) AdminLineSystemImages(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidLineId.Error()})
		return
	}
	var payload struct {
		ImageIDs []int64 `json:"image_ids"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	plan, err := h.catalogSvc.GetPlanGroup(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if plan.LineID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrLineIdRequired.Error()})
		return
	}
	if err := h.catalogSvc.SetLineSystemImages(c, plan.LineID, payload.ImageIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminPlanGroupDelete(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if err := h.catalogSvc.DeletePlanGroup(c, uri.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminPlanGroupBulkDelete(c *gin.Context) {
	var payload struct {
		IDs []int64 `json:"ids"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if len(payload.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrIdsRequired.Error()})
		return
	}
	for _, id := range payload.IDs {
		if err := h.catalogSvc.DeletePlanGroup(c, id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminLineDelete(c *gin.Context) {
	h.AdminPlanGroupDelete(c)
}

// Margin policy is admin-only. Do not expose it through public catalog DTOs.
type adminPackageDTO struct {
	ProviderValues provider.Values `json:"provider_values"`
	PackageDTO
	PriceSync    string `json:"price_sync" validate:"omitempty,oneof=inherit manual floor follow"`
	PricePercent int    `json:"price_percent" validate:"omitempty,min=1,max=10000"`
}

func adminPackage(pkg domain.Package) adminPackageDTO {
	return adminPackageDTO{ProviderValues: shared.Values(pkg.ProviderValues), PackageDTO: toPackageDTO(pkg), PriceSync: pkg.PriceSync, PricePercent: pkg.PricePercent}
}
func (h *Handler) AdminPackages(c *gin.Context) {
	var query struct {
		PlanGroupID *int64 `form:"plan_group_id" binding:"omitempty,gt=0"`
		GoodsTypeID *int64 `form:"goods_type_id" binding:"omitempty,gt=0"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	planGroupID := int64(0)
	goodsTypeID := int64(0)
	if query.PlanGroupID != nil {
		planGroupID = *query.PlanGroupID
	}
	if query.GoodsTypeID != nil {
		goodsTypeID = *query.GoodsTypeID
	}
	items, err := h.catalogSvc.ListPackages(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	if goodsTypeID > 0 {
		filtered := make([]domain.Package, 0, len(items))
		for _, item := range items {
			if item.GoodsTypeID == goodsTypeID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	if planGroupID > 0 {
		filtered := make([]domain.Package, 0, len(items))
		for _, item := range items {
			if item.PlanGroupID == planGroupID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	rows := make([]adminPackageDTO, 0, len(items))
	for _, pkg := range items {
		rows = append(rows, adminPackage(pkg))
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

func (h *Handler) AdminProducts(c *gin.Context) {
	h.AdminPackages(c)
}

func (h *Handler) AdminPackageCreate(c *gin.Context) {
	var payload adminPackageDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	pkg := packageDTOToDomain(payload.PackageDTO)
	pkg.PriceSync, pkg.PricePercent = payload.PriceSync, payload.PricePercent
	if pkg.PriceSync == "" {
		pkg.PriceSync = "inherit"
	}
	if pkg.PricePercent == 0 {
		pkg.PricePercent = 100
	}
	if pkg.PlanGroupID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidPlanGroupId.Error()})
		return
	}
	if plan, err := h.catalogSvc.GetPlanGroup(c, pkg.PlanGroupID); err == nil {
		pkg.GoodsTypeID = plan.GoodsTypeID
	}
	if pkg.GoodsTypeID <= 0 {
		pkg.GoodsTypeID = h.defaultGoodsTypeID(c)
	}
	if payload.ProviderValues != nil && h.goodsTypes != nil {
		if e := h.goodsTypes.SetPlan(c, &pkg, payload.ProviderValues); e != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": e.Error()})
			return
		}
	}
	if err := h.catalogSvc.CreatePackage(c, &pkg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, adminPackage(pkg))
}

func (h *Handler) AdminProductCreate(c *gin.Context) {
	h.AdminPackageCreate(c)
}

func (h *Handler) AdminPackageUpdate(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload struct {
		ProviderValues       provider.Values `json:"provider_values"`
		PlanGroupID          *int64          `json:"plan_group_id"`
		ProductID            *int64          `json:"product_id"`
		IntegrationPackageID *int64          `json:"integration_package_id"`
		Name                 *string         `json:"name"`
		Cores                *int            `json:"cores"`
		MemoryGB             *int            `json:"memory_gb"`
		DiskGB               *int            `json:"disk_gb"`
		BandwidthMB          *int            `json:"bandwidth_mbps"`
		CPUModel             *string         `json:"cpu_model"`
		MonthlyPrice         *float64        `json:"monthly_price" validate:"omitempty,gte=0"`
		PriceSync            *string         `json:"price_sync" validate:"omitempty,oneof=inherit manual floor follow"`
		PricePercent         *int            `json:"price_percent" validate:"omitempty,min=1,max=10000"`
		PortNum              *int            `json:"port_num"`
		SortOrder            *int            `json:"sort_order"`
		Active               *bool           `json:"active"`
		Visible              *bool           `json:"visible"`
		CapacityRemaining    *int            `json:"capacity_remaining"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	pkg, err := h.catalogSvc.GetPackage(c, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	if payload.PlanGroupID != nil {
		if *payload.PlanGroupID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidPlanGroupId.Error()})
			return
		}
		pkg.PlanGroupID = *payload.PlanGroupID
		if plan, err := h.catalogSvc.GetPlanGroup(c, pkg.PlanGroupID); err == nil && plan.GoodsTypeID > 0 {
			pkg.GoodsTypeID = plan.GoodsTypeID
		}
	}
	if payload.ProductID != nil {
		pkg.ProductID = *payload.ProductID
	}
	if payload.IntegrationPackageID != nil {
		pkg.IntegrationPackageID = *payload.IntegrationPackageID
	}
	if payload.Name != nil {
		pkg.Name = *payload.Name
	}
	if payload.Cores != nil {
		pkg.Cores = *payload.Cores
	}
	if payload.MemoryGB != nil {
		pkg.MemoryGB = *payload.MemoryGB
	}
	if payload.DiskGB != nil {
		pkg.DiskGB = *payload.DiskGB
	}
	if payload.BandwidthMB != nil {
		pkg.BandwidthMB = *payload.BandwidthMB
	}
	if payload.CPUModel != nil {
		pkg.CPUModel = *payload.CPUModel
	}
	if payload.MonthlyPrice != nil {
		price := floatToCents(*payload.MonthlyPrice)
		if price != pkg.Monthly && payload.PriceSync == nil {
			pkg.PriceSync = "manual"
		}
		pkg.Monthly = price
	}
	if payload.PriceSync != nil {
		pkg.PriceSync = *payload.PriceSync
	}
	if payload.PricePercent != nil {
		pkg.PricePercent = *payload.PricePercent
	}
	if payload.PortNum != nil {
		pkg.PortNum = *payload.PortNum
	}
	if payload.SortOrder != nil {
		pkg.SortOrder = *payload.SortOrder
	}
	if payload.Active != nil {
		pkg.Active = *payload.Active
	}
	if payload.Visible != nil {
		pkg.Visible = *payload.Visible
	}
	if payload.CapacityRemaining != nil {
		pkg.CapacityRemaining = *payload.CapacityRemaining
	}
	if payload.ProviderValues != nil && h.goodsTypes != nil {
		if e := h.goodsTypes.SetPlan(c, &pkg, payload.ProviderValues); e != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": e.Error()})
			return
		}
	}
	if err := h.catalogSvc.UpdatePackage(c, pkg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, adminPackage(pkg))
}

func (h *Handler) AdminProductUpdate(c *gin.Context) {
	h.AdminPackageUpdate(c)
}

func (h *Handler) AdminPackageDelete(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if err := h.catalogSvc.DeletePackage(c, uri.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminPackageCapabilitiesGet(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	if _, err := h.catalogSvc.GetPackage(c, uri.ID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	resizeEnabled, resizeSource := h.packageCapabilityResolvedValue(c, uri.ID, "resize", "resize_enabled", true)
	refundEnabled, refundSource := h.packageCapabilityResolvedValue(c, uri.ID, "refund", "refund_enabled", true)
	raw := h.getPackageCapabilityPolicy(c, uri.ID)
	c.JSON(http.StatusOK, gin.H{
		"package_id":             uri.ID,
		"resize_enabled":         resizeEnabled,
		"refund_enabled":         refundEnabled,
		"resize_source":          resizeSource,
		"refund_source":          refundSource,
		"package_resize_enabled": raw.ResizeEnabled,
		"package_refund_enabled": raw.RefundEnabled,
	})
}

func (h *Handler) AdminPackageCapabilitiesUpdate(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	if _, err := h.catalogSvc.GetPackage(c, uri.ID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	var payload struct {
		ResizeEnabled *bool `json:"resize_enabled"`
		RefundEnabled *bool `json:"refund_enabled"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if err := h.savePackageCapabilityPolicy(c, uri.ID, packageCapabilityPolicy{
		ResizeEnabled: payload.ResizeEnabled,
		RefundEnabled: payload.RefundEnabled,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminPackageBulkDelete(c *gin.Context) {
	var payload struct {
		IDs []int64 `json:"ids"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if len(payload.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrIdsRequired.Error()})
		return
	}
	for _, id := range payload.IDs {
		if err := h.catalogSvc.DeletePackage(c, id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminProductDelete(c *gin.Context) {
	h.AdminPackageDelete(c)
}
func (h *Handler) AdminBillingCycles(c *gin.Context) {
	items, err := h.catalogSvc.ListBillingCycles(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrListError.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": toBillingCycleDTOs(items)})
}

func (h *Handler) AdminBillingCycleCreate(c *gin.Context) {
	var payload BillingCycleDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	cycle := billingCycleDTOToDomain(payload)
	if err := h.catalogSvc.CreateBillingCycle(c, &cycle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toBillingCycleDTO(cycle))
}

func (h *Handler) AdminBillingCycleUpdate(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload BillingCycleDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	payload.ID = uri.ID
	cycle := billingCycleDTOToDomain(payload)
	if err := h.catalogSvc.UpdateBillingCycle(c, cycle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toBillingCycleDTO(cycle))
}

func (h *Handler) AdminBillingCycleDelete(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if err := h.catalogSvc.DeleteBillingCycle(c, uri.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminBillingCycleBulkDelete(c *gin.Context) {
	var payload struct {
		IDs []int64 `json:"ids"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if len(payload.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrIdsRequired.Error()})
		return
	}
	for _, id := range payload.IDs {
		if err := h.catalogSvc.DeleteBillingCycle(c, id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminSystemImageCreate(c *gin.Context) {
	var payload SystemImageDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	img := systemImageDTOToDomain(payload)
	if err := h.catalogSvc.CreateSystemImage(c, &img); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toSystemImageDTO(img))
}

func (h *Handler) AdminSystemImageUpdate(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	var payload SystemImageDTO
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	payload.ID = uri.ID
	img := systemImageDTOToDomain(payload)
	if err := h.catalogSvc.UpdateSystemImage(c, img); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toSystemImageDTO(img))
}

func (h *Handler) AdminSystemImageDelete(c *gin.Context) {
	var uri adminIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidId.Error()})
		return
	}
	if err := h.catalogSvc.DeleteSystemImage(c, uri.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminSystemImageBulkDelete(c *gin.Context) {
	var payload struct {
		IDs []int64 `json:"ids"`
	}
	if err := bindJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidBody.Error()})
		return
	}
	if len(payload.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrIdsRequired.Error()})
		return
	}
	for _, id := range payload.IDs {
		if err := h.catalogSvc.DeleteSystemImage(c, id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminSystemImageSync(c *gin.Context) {
	if h.integration == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrNotSupported.Error()})
		return
	}

	var query struct {
		LineID      *int64 `form:"line_id" binding:"omitempty,gt=0"`
		PlanGroupID *int64 `form:"plan_group_id" binding:"omitempty,gt=0"`
		GoodsTypeID *int64 `form:"goods_type_id" binding:"omitempty,gt=0"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrInvalidInput.Error()})
		return
	}
	lineID := int64(0)
	if query.LineID != nil {
		lineID = *query.LineID
	}
	if query.PlanGroupID != nil {
		plan, err := h.catalogSvc.GetPlanGroup(c, *query.PlanGroupID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrPlanGroupNotFound.Error()})
			return
		}
		if plan.LineID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrLineIdRequiredForPlanGroup.Error()})
			return
		}
		lineID = plan.LineID
	}

	if lineID > 0 {
		count, err := h.integration.SyncAutomationImagesForLine(c, lineID, "merge")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp := gin.H{
			"count":   count,
			"line_id": lineID,
		}
		if images, lerr := h.catalogSvc.ListSystemImages(c, lineID); lerr == nil {
			resp["line_image_count"] = len(images)
		}
		c.JSON(http.StatusOK, resp)
		return
	}

	goodsTypeID := int64(0)
	if query.GoodsTypeID != nil {
		goodsTypeID = *query.GoodsTypeID
	}
	if goodsTypeID <= 0 {
		if h.goodsTypes == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrGoodsTypeIdRequired.Error()})
			return
		}
		items, err := h.goodsTypes.List(c)
		if err != nil || len(items) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": domain.ErrGoodsTypeIdRequired.Error()})
			return
		}
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].SortOrder == items[j].SortOrder {
				return items[i].ID < items[j].ID
			}
			return items[i].SortOrder < items[j].SortOrder
		})
		goodsTypeID = items[0].ID
	}
	result, err := h.integration.SyncAutomationForGoodsType(c, goodsTypeID, "merge", "images")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"count":         result.Images,
		"goods_type_id": goodsTypeID,
		"sync_result": gin.H{
			"lines":    result.Lines,
			"products": result.Products,
			"images":   result.Images,
		},
	})
}
