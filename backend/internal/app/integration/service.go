package integration

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

type AutomationClient = appshared.AutomationClient
type AutomationArea = appshared.AutomationArea

type SyncCatalogRepository interface {
	appports.CatalogRepository
	UpdateSyncedPackage(context.Context, domain.Package, domain.Package) (bool, error)
}
type Service struct {
	settings   appports.SettingsRepository
	catalog    SyncCatalogRepository
	images     appports.SystemImageRepository
	goodsTypes appports.GoodsTypeRepository
	automation appports.AutomationClientResolver
	logs       appports.IntegrationLogRepository
}

type SyncResult struct {
	Lines    int `json:"lines"`
	Products int `json:"products"`
	Images   int `json:"images"`
}

func NewService(settings appports.SettingsRepository, catalog SyncCatalogRepository, images appports.SystemImageRepository, goodsTypes appports.GoodsTypeRepository, automation appports.AutomationClientResolver, logs appports.IntegrationLogRepository) *Service {
	return &Service{settings: settings, catalog: catalog, images: images, goodsTypes: goodsTypes, automation: automation, logs: logs}
}

func (s *Service) SyncAutomation(ctx context.Context, mode string) (SyncResult, error) {
	if s.goodsTypes == nil {
		return SyncResult{}, appshared.ErrInvalidInput
	}
	items, err := s.goodsTypes.ListGoodsTypes(ctx)
	if err != nil || len(items) == 0 {
		return SyncResult{}, appshared.ErrInvalidInput
	}
	def := items[0]
	for _, it := range items[1:] {
		if it.SortOrder < def.SortOrder || (it.SortOrder == def.SortOrder && it.ID < def.ID) {
			def = it
		}
	}
	return s.SyncAutomationForGoodsType(ctx, def.ID, mode)
}

// SyncLineImages updates only the image catalog for configured lines.
// The upstream line ID is global in the existing schema. Never guess when ambiguous.
func (s *Service) SyncLineImages(ctx context.Context) error {
	if s.catalog == nil {
		return appshared.ErrInvalidInput
	}
	plans, err := s.catalog.ListPlanGroups(ctx)
	if err != nil {
		return err
	}
	lines := map[int64]bool{}
	for _, p := range plans {
		if p.LineID > 0 && p.Active && p.GoodsTypeID > 0 {
			lines[p.LineID] = true
		}
	}
	var first error
	for id := range lines {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if _, e := s.SyncAutomationImagesForLine(ctx, id, "merge"); e != nil && first == nil {
			first = e
		}
	}
	return first
}

func (s *Service) SyncAutomationImagesForLine(ctx context.Context, lineID int64, mode string) (int, error) {
	if s.automation == nil || s.catalog == nil || s.images == nil || lineID <= 0 {
		return 0, appshared.ErrInvalidInput
	}
	if mode == "" {
		mode = "merge"
	}
	plans, err := s.catalog.ListPlanGroups(ctx)
	if err != nil {
		return 0, err
	}
	var goodsTypeID int64
	var bestPlanID int64
	for _, plan := range plans {
		if plan.LineID != lineID || plan.GoodsTypeID <= 0 {
			continue
		}
		if goodsTypeID != 0 && plan.GoodsTypeID != goodsTypeID {
			return 0, domain.ErrConflict
		}
		if goodsTypeID == 0 || plan.ID < bestPlanID {
			goodsTypeID = plan.GoodsTypeID
			bestPlanID = plan.ID
		}
	}
	if goodsTypeID <= 0 {
		plan, err := s.catalog.GetPlanGroup(ctx, lineID)
		if err == nil && plan.GoodsTypeID > 0 && plan.LineID > 0 {
			goodsTypeID = plan.GoodsTypeID
			lineID = plan.LineID
		}
	}
	if goodsTypeID <= 0 {
		return 0, fmt.Errorf("%w: line_id=%d", domain.ErrLineIdNotBoundToAnyGoodsType, lineID)
	}
	cli, err := s.automation.ClientForGoodsType(ctx, goodsTypeID)
	if err != nil {
		return 0, err
	}
	knownImages, err := s.images.ListAllSystemImages(ctx)
	if err != nil {
		return 0, err
	}
	imageByID := map[int64]domain.SystemImage{}
	for _, img := range knownImages {
		if img.ImageID > 0 {
			imageByID[img.ImageID] = img
		}
	}
	count, created, err := s.syncLineImages(ctx, cli, lineID, mode, imageByID)
	if err != nil {
		s.appendSyncLog(ctx, "mirror_image", mode, "failed", err.Error())
		return 0, err
	}
	s.appendSyncLog(ctx, "mirror_image", mode, "ok", fmt.Sprintf("goods_type_id=%d line_id=%d images=%d created=%d", goodsTypeID, lineID, count, created))
	return count, nil
}

func (s *Service) SyncAutomationForGoodsType(ctx context.Context, goodsTypeID int64, mode string) (SyncResult, error) {
	if s.automation == nil || s.catalog == nil || goodsTypeID <= 0 {
		return SyncResult{}, appshared.ErrInvalidInput
	}
	cli, err := s.automation.ClientForGoodsType(ctx, goodsTypeID)
	if err != nil {
		return SyncResult{}, err
	}
	if mode == "" {
		mode = "merge"
	}
	lines, err := cli.ListLines(ctx)
	if err != nil {
		s.appendSyncLog(ctx, "line", mode, "failed", err.Error())
		return SyncResult{}, err
	}
	areas, err := cli.ListAreas(ctx)
	if err != nil {
		// Some upstream implementations do not provide a standalone area endpoint.
		// Continue sync by deriving minimal area identities from lines.
		s.appendSyncLog(ctx, "area", mode, "warn", "area endpoint unavailable; fallback to line-derived areas: "+err.Error())
		areas = []AutomationArea{}
	}

	allRegions, err := s.catalog.ListRegions(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	allPlanGroups, err := s.catalog.ListPlanGroups(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	allPackages, err := s.catalog.ListPackages(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	knownImages, err := s.images.ListAllSystemImages(ctx)
	if err != nil {
		return SyncResult{}, err
	}

	regionByCode := map[string]domain.Region{}
	regionByName := map[string]domain.Region{}
	for _, r := range allRegions {
		if r.GoodsTypeID != goodsTypeID {
			continue
		}
		regionByCode[r.Code] = r
		if r.Name != "" {
			regionByName[r.Name] = r
		}
	}
	planByLine := map[int64]domain.PlanGroup{}
	for _, p := range allPlanGroups {
		if p.GoodsTypeID != goodsTypeID {
			continue
		}
		if p.LineID > 0 {
			planByLine[p.LineID] = p
		}
	}
	packageByIntegrationID := map[string]domain.Package{}
	// Unbound legacy rows with a matching product ID can be adopted.
	// Display names are not identifiers, even within a single plan.
	unboundByProduct := map[string]domain.Package{}
	for _, pkg := range allPackages {
		if pkg.GoodsTypeID != goodsTypeID {
			continue
		}
		if pkg.PlanGroupID <= 0 {
			continue
		}
		if pkg.IntegrationPackageID > 0 {
			packageByIntegrationID[fmt.Sprintf("%d:%d", pkg.PlanGroupID, pkg.IntegrationPackageID)] = pkg
		}
		if pkg.IntegrationPackageID <= 0 && pkg.ProductID > 0 {
			unboundByProduct[fmt.Sprintf("%d:%d", pkg.PlanGroupID, pkg.ProductID)] = pkg
		}
	}
	imageByID := map[int64]domain.SystemImage{}
	for _, img := range knownImages {
		if img.ImageID > 0 {
			imageByID[img.ImageID] = img
		}
	}

	var defaultRegionID int64
	for _, r := range allRegions {
		if r.GoodsTypeID == goodsTypeID {
			defaultRegionID = r.ID
			break
		}
	}

	areaNameByID := map[int64]AutomationArea{}
	for _, area := range areas {
		areaNameByID[area.ID] = area
	}

	createdLines := 0
	for _, line := range lines {
		code := fmt.Sprintf("area-%d", line.AreaID)
		area := areaNameByID[line.AreaID]
		areaName := strings.TrimSpace(area.Name)
		if areaName == "" {
			areaName = fmt.Sprintf("Area %d", line.AreaID)
		}
		region, ok := regionByCode[code]
		if !ok {
			if existing, ok := regionByName[areaName]; ok && !strings.HasPrefix(existing.Code, "area-") {
				existing.GoodsTypeID = goodsTypeID
				existing.Code = code
				existing.Name = areaName
				if mode == "override" {
					existing.Active = area.State == 1
				}
				if err := s.catalog.UpdateRegion(ctx, existing); err != nil {
					return SyncResult{}, err
				}
				region = existing
			} else {
				region = domain.Region{GoodsTypeID: goodsTypeID, Code: code, Name: areaName, Active: area.State == 1}
				if err := s.catalog.CreateRegion(ctx, &region); err != nil {
					return SyncResult{}, err
				}
			}
			regionByCode[code] = region
			if region.Name != "" {
				regionByName[region.Name] = region
			}
		} else if mode == "override" {
			region.GoodsTypeID = goodsTypeID
			region.Name = areaName
			region.Active = area.State == 1
			if err := s.catalog.UpdateRegion(ctx, region); err != nil {
				return SyncResult{}, err
			}
			regionByCode[code] = region
			if region.Name != "" {
				regionByName[region.Name] = region
			}
		}
		if defaultRegionID == 0 && region.ID > 0 {
			defaultRegionID = region.ID
		}
		if existing, ok := planByLine[line.ID]; ok {
			existing.GoodsTypeID = goodsTypeID
			existing.Name = line.Name
			existing.RegionID = region.ID
			if mode == "override" {
				existing.Active = line.State == 1
			}
			if err := s.catalog.UpdatePlanGroup(ctx, existing); err != nil {
				return SyncResult{}, err
			}
		} else {
			pg := domain.PlanGroup{
				GoodsTypeID:       goodsTypeID,
				RegionID:          region.ID,
				Name:              line.Name,
				LineID:            line.ID,
				UnitCore:          0,
				UnitMem:           0,
				UnitDisk:          0,
				UnitBW:            0,
				Active:            line.State == 1,
				Visible:           true,
				CapacityRemaining: -1,
				SortOrder:         0,
			}
			if err := s.catalog.CreatePlanGroup(ctx, &pg); err != nil {
				return SyncResult{}, err
			}
			planByLine[line.ID] = pg
			createdLines++
		}
	}

	if defaultRegionID == 0 {
		region := domain.Region{GoodsTypeID: goodsTypeID, Code: "default", Name: "Default", Active: true}
		if err := s.catalog.CreateRegion(ctx, &region); err != nil {
			return SyncResult{}, err
		}
		defaultRegionID = region.ID
	}

	pricePolicy := s.getPricePolicy(ctx)
	// Some finance catalogs expose only prices and option IDs. Missing
	// resource fields are not zero-resource offers and must not erase local data.
	finance := false
	if s.goodsTypes != nil {
		gt, e := s.goodsTypes.GetGoodsType(ctx, goodsTypeID)
		if e != nil {
			return SyncResult{}, e
		}
		finance = gt.AutomationPluginID == "mofang_openapi"
	}
	createdProducts := 0
	for _, line := range lines {
		plan, ok := planByLine[line.ID]
		if !ok || plan.ID == 0 {
			continue
		}
		products, err := cli.ListProducts(ctx, line.ID)
		if err != nil {
			s.appendSyncLog(ctx, "product", mode, "failed", err.Error())
			return SyncResult{}, err
		}
		for _, product := range products {
			incomplete := finance && (product.CPU <= 0 || product.MemoryGB <= 0 || product.DiskGB <= 0 || product.Bandwidth <= 0)
			integrationKey := fmt.Sprintf("%d:%d", plan.ID, product.ID)
			existing, ok := packageByIntegrationID[integrationKey]
			if !ok {
				existing, ok = unboundByProduct[integrationKey]
			}
			if ok {
				before := existing
				existing.GoodsTypeID = goodsTypeID
				existing.IntegrationPackageID = product.ID
				if existing.ProductID <= 0 {
					existing.ProductID = product.ID
				}
				existing.Name = product.Name
				if !finance || product.CPU > 0 {
					existing.Cores = product.CPU
				}
				if !finance || product.MemoryGB > 0 {
					existing.MemoryGB = product.MemoryGB
				}
				if !finance || product.DiskGB > 0 {
					existing.DiskGB = product.DiskGB
				}
				if !finance || product.Bandwidth > 0 {
					existing.BandwidthMB = product.Bandwidth
				}
				existing.Monthly = syncedPrice(existing, product.Price, pricePolicy)
				if product.PortNum > 0 {
					existing.PortNum = product.PortNum
				}
				if product.CapacityRemaining >= -1 {
					existing.CapacityRemaining = product.CapacityRemaining
				}
				if mode == "override" && !incomplete {
					existing.Active = true
				}
				if _, err := s.catalog.UpdateSyncedPackage(ctx, before, existing); err != nil {
					return SyncResult{}, err
				}
				packageByIntegrationID[integrationKey] = existing
			} else {
				portNum := 30
				if product.PortNum > 0 {
					portNum = product.PortNum
				}
				pkg := domain.Package{
					GoodsTypeID:          goodsTypeID,
					PlanGroupID:          plan.ID,
					ProductID:            product.ID,
					IntegrationPackageID: product.ID,
					Name:                 product.Name,
					Cores:                product.CPU,
					MemoryGB:             product.MemoryGB,
					DiskGB:               product.DiskGB,
					BandwidthMB:          product.Bandwidth,
					CPUModel:             "",
					Monthly:              product.Price,
					PortNum:              portNum,
					SortOrder:            0,
					Active:               true,
					Visible:              true,
					CapacityRemaining:    product.CapacityRemaining,
				}
				pkg.Active, pkg.Visible = !incomplete, !incomplete
				if err := s.catalog.CreatePackage(ctx, &pkg); err != nil {
					return SyncResult{}, err
				}
				packageByIntegrationID[integrationKey] = pkg
				createdProducts++
			}
		}
	}

	createdImages := 0
	for _, line := range lines {
		_, created, err := s.syncLineImages(ctx, cli, line.ID, mode, imageByID)
		if err != nil {
			s.appendSyncLog(ctx, "mirror_image", mode, "failed", err.Error())
			return SyncResult{}, err
		}
		createdImages += created
	}

	s.appendSyncLog(ctx, "area", mode, "ok", fmt.Sprintf("goods_type_id=%d areas=%d", goodsTypeID, len(areas)))
	s.appendSyncLog(ctx, "line", mode, "ok", fmt.Sprintf("goods_type_id=%d lines=%d", goodsTypeID, len(lines)))
	s.appendSyncLog(ctx, "product", mode, "ok", fmt.Sprintf("goods_type_id=%d products=%d", goodsTypeID, createdProducts))
	s.appendSyncLog(ctx, "mirror_image", mode, "ok", fmt.Sprintf("goods_type_id=%d images=%d", goodsTypeID, createdImages))

	return SyncResult{Lines: createdLines, Products: createdProducts, Images: createdImages}, nil
}

func (s *Service) SyncAutomationInventoryForGoodsType(ctx context.Context, goodsTypeID int64) (int, error) {
	if s.automation == nil || s.catalog == nil {
		return 0, appshared.ErrInvalidInput
	}
	if goodsTypeID <= 0 {
		if s.goodsTypes == nil {
			return 0, appshared.ErrInvalidInput
		}
		items, err := s.goodsTypes.ListGoodsTypes(ctx)
		if err != nil {
			return 0, err
		}
		total := 0
		var failed []error
		for _, item := range items {
			if ctx.Err() != nil {
				return total, ctx.Err()
			}
			if item.ID <= 0 || strings.TrimSpace(item.AutomationPluginID) == "" || strings.TrimSpace(item.AutomationInstanceID) == "" {
				continue
			}
			count, syncErr := s.SyncAutomationInventoryForGoodsType(ctx, item.ID)
			total += count
			if syncErr != nil {
				failed = append(failed, fmt.Errorf("goods_type_id=%d: %w", item.ID, syncErr))
				s.appendSyncLog(ctx, "inventory", "inventory_and_opt_in_prices", "failed", fmt.Sprintf("goods_type_id=%d updated=%d", item.ID, count))
			}
		}
		return total, errors.Join(failed...)
	}
	cli, err := s.automation.ClientForGoodsType(ctx, goodsTypeID)
	if err != nil {
		return 0, err
	}
	plans, err := s.catalog.ListPlanGroups(ctx)
	if err != nil {
		return 0, err
	}
	packages, err := s.catalog.ListPackages(ctx)
	if err != nil {
		return 0, err
	}
	pkgByIntegration := map[string]domain.Package{}
	for _, pkg := range packages {
		if pkg.GoodsTypeID != goodsTypeID || pkg.PlanGroupID <= 0 || pkg.IntegrationPackageID <= 0 {
			continue
		}
		pkgByIntegration[fmt.Sprintf("%d:%d", pkg.PlanGroupID, pkg.IntegrationPackageID)] = pkg
	}
	planByLine := map[int64]domain.PlanGroup{}
	for _, plan := range plans {
		if plan.GoodsTypeID == goodsTypeID && plan.LineID > 0 {
			planByLine[plan.LineID] = plan
		}
	}
	updated := 0
	unsupported := 0
	var failed []error
	for lineID, plan := range planByLine {
		if ctx.Err() != nil {
			return updated, ctx.Err()
		}
		products, err := cli.ListProducts(ctx, lineID)
		if err != nil {
			failed = append(failed, fmt.Errorf("line_id=%d: %w", lineID, err))
			continue
		}
		for _, product := range products {
			if product.CapacityRemaining < -1 {
				unsupported++
			}
			key := fmt.Sprintf("%d:%d", plan.ID, product.ID)
			pkg, ok := pkgByIntegration[key]
			if !ok {
				continue
			}
			next := pkg
			if product.CapacityRemaining >= -1 {
				next.CapacityRemaining = product.CapacityRemaining
			}
			// Scheduled jobs only reprice explicit opt-ins.
			next.Monthly = syncedPrice(pkg, product.Price, "none")
			if next == pkg {
				continue
			}
			changed, err := s.catalog.UpdateSyncedPackage(ctx, pkg, next)
			if err != nil {
				return updated, err
			}
			if changed {
				updated++
			}
		}
	}
	if len(failed) > 0 {
		return updated, errors.Join(failed...)
	}
	if unsupported > 0 {
		s.appendSyncLog(ctx, "inventory", "inventory_and_opt_in_prices", "warn", fmt.Sprintf("goods_type_id=%d unsupported=%d", goodsTypeID, unsupported))
	}
	s.appendSyncLog(ctx, "inventory", "inventory_and_opt_in_prices", "ok", fmt.Sprintf("goods_type_id=%d updated=%d", goodsTypeID, updated))
	return updated, nil
}

func (s *Service) getPricePolicy(ctx context.Context) string {
	if s.settings == nil {
		return "none"
	}
	item, err := s.settings.GetSetting(ctx, "integration_price_policy")
	if err != nil {
		return "none"
	}
	raw := strings.ToLower(strings.TrimSpace(item.ValueJSON))
	switch raw {
	case "overwrite_if_local_below_upstream":
		return raw
	default:
		return "none"
	}
}

// Price and Monthly are integer cents. Zero can mean "quote unavailable"
// for some controllers, so never erase an existing price with it.
func syncedPrice(pkg domain.Package, quote int64, policy string) int64 {
	if quote <= 0 {
		return pkg.Monthly
	}
	switch pkg.PriceSync {
	case "follow", "floor":
		pct := int64(pkg.PricePercent)
		if pct < 1 || pct > 10000 || quote > (math.MaxInt64-50)/pct {
			return pkg.Monthly
		}
		price := (quote*pct + 50) / 100
		if price > 0 && (pkg.PriceSync == "follow" || price > pkg.Monthly) {
			return price
		}
	case "", "inherit":
		if policy == "overwrite_if_local_below_upstream" && quote > pkg.Monthly {
			return quote
		}
	}
	return pkg.Monthly
}

func (s *Service) syncLineImages(ctx context.Context, cli AutomationClient, lineID int64, mode string, imageByID map[int64]domain.SystemImage) (int, int, error) {
	images, err := cli.ListImages(ctx, lineID)
	if err != nil {
		return 0, 0, err
	}
	if len(images) == 0 && mode != "override" {
		return 0, 0, nil
	}
	lineImageIDs := make([]int64, 0, len(images))
	seen := map[int64]struct{}{}
	created := 0
	for _, img := range images {
		if img.ImageID <= 0 || strings.TrimSpace(img.Name) == "" {
			return 0, 0, domain.ErrInvalidInput
		}
	}
	for _, img := range images {
		imageType := normalizeImageType(img.Type)
		if existing, ok := imageByID[img.ImageID]; ok {
			existing.Name = img.Name
			existing.Type = imageType
			if mode == "override" {
				existing.Enabled = true
			}
			if err := s.images.UpdateSystemImage(ctx, existing); err != nil {
				return 0, 0, err
			}
			if _, ok := seen[existing.ID]; !ok {
				lineImageIDs = append(lineImageIDs, existing.ID)
				seen[existing.ID] = struct{}{}
			}
			continue
		}
		newImg := domain.SystemImage{ImageID: img.ImageID, Name: img.Name, Type: imageType, Enabled: true}
		if err := s.images.CreateSystemImage(ctx, &newImg); err != nil {
			return 0, 0, err
		}
		imageByID[img.ImageID] = newImg
		created++
		if newImg.ID > 0 {
			lineImageIDs = append(lineImageIDs, newImg.ID)
			seen[newImg.ID] = struct{}{}
		}
	}
	if err := s.images.SetLineSystemImages(ctx, lineID, lineImageIDs); err != nil {
		return 0, 0, err
	}
	return len(lineImageIDs), created, nil
}

func (s *Service) ListSyncLogs(ctx context.Context, target string, limit, offset int) ([]domain.IntegrationSyncLog, int, error) {
	if s.logs == nil {
		return nil, 0, nil
	}
	return s.logs.ListSyncLogs(ctx, target, limit, offset)
}

func (s *Service) appendSyncLog(ctx context.Context, target, mode, status, message string) {
	if s.logs == nil {
		return
	}
	_ = s.logs.CreateSyncLog(ctx, &domain.IntegrationSyncLog{
		Target:  target,
		Mode:    mode,
		Status:  status,
		Message: message,
	})
}

func normalizeImageType(v string) string {
	normalized := strings.ToLower(strings.TrimSpace(v))
	if normalized == "" {
		return "linux"
	}
	if strings.Contains(normalized, "win") {
		return "windows"
	}
	if strings.Contains(normalized, "mac") ||
		strings.Contains(normalized, "osx") ||
		strings.Contains(normalized, "darwin") {
		return "macos"
	}
	switch normalized {
	case "linux", "windows", "macos":
		return normalized
	}
	return "linux"
}
