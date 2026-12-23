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
	catalog    SyncCatalogRepository
	images     appports.SystemImageRepository
	goodsTypes appports.GoodsTypeRepository
	automation appports.AutomationClientResolver
	logs       appports.IntegrationLogRepository
}

type SyncResult struct {
	Regions      int `json:"regions"`
	SkippedPrice int `json:"skipped_price"`
	KeptProducts int `json:"kept_products"`
	SkippedLines int `json:"skipped_lines"`
	Lines        int `json:"lines"`
	Products     int `json:"products"`
	Images       int `json:"images"`
}

// NewService keeps the legacy settings argument for existing callers.
// Manual imports never consult the old global price override.
func NewService(_ appports.SettingsRepository, catalog SyncCatalogRepository, images appports.SystemImageRepository, goodsTypes appports.GoodsTypeRepository, automation appports.AutomationClientResolver, logs appports.IntegrationLogRepository) *Service {
	return &Service{catalog: catalog, images: images, goodsTypes: goodsTypes, automation: automation, logs: logs}
}

func (s *Service) SyncAutomation(ctx context.Context, mode string, scopes ...string) (SyncResult, error) {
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
	return s.SyncAutomationForGoodsType(ctx, def.ID, mode, scopes...)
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

func (s *Service) SyncAutomationForGoodsType(ctx context.Context, goodsTypeID int64, mode string, scopes ...string) (SyncResult, error) {
	if s.automation == nil || s.catalog == nil || goodsTypeID <= 0 {
		return SyncResult{}, appshared.ErrInvalidInput
	}
	// Older callers omit scope. They still get the complete, additive import.
	if scopes == nil {
		scopes = []string{"regions", "lines", "products", "images"}
	}
	selected := make(map[string]bool)
	for _, k := range scopes {
		switch k {
		case "regions", "lines", "products", "images":
			selected[k] = true
		default:
			return SyncResult{}, appshared.ErrInvalidInput
		}
	}
	if len(selected) == 0 || selected["images"] && s.images == nil {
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
	plans, err := s.catalog.ListPlanGroups(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	planByLine := map[int64]domain.PlanGroup{}
	for _, p := range plans {
		if p.GoodsTypeID == goodsTypeID && p.LineID > 0 {
			planByLine[p.LineID] = p
		}
	}
	var result SyncResult
	if selected["regions"] || selected["lines"] {
		if err := s.importLines(ctx, cli, goodsTypeID, mode, lines, planByLine, selected["regions"], selected["lines"], &result); err != nil {
			return result, err
		}
	}
	if selected["lines"] || selected["products"] || selected["images"] {
		bound := make([]appshared.AutomationLine, 0, len(lines))
		for _, line := range lines {
			if planByLine[line.ID].ID > 0 {
				bound = append(bound, line)
			} else {
				result.SkippedLines++
			}
		}
		lines = bound
	}
	if selected["products"] {
		if err := s.importProducts(ctx, cli, goodsTypeID, mode, lines, planByLine, &result); err != nil {
			return result, err
		}
		s.appendSyncLog(ctx, "product", mode, "ok", fmt.Sprintf("goods_type_id=%d products=%d kept=%d skipped_price=%d", goodsTypeID, result.Products, result.KeptProducts, result.SkippedPrice))
	}
	if selected["images"] {
		known, err := s.images.ListAllSystemImages(ctx)
		if err != nil {
			return result, err
		}
		byID := map[int64]domain.SystemImage{}
		for _, img := range known {
			if img.ImageID > 0 {
				byID[img.ImageID] = img
			}
		}
		for _, line := range lines {
			_, created, err := s.syncLineImages(ctx, cli, line.ID, mode, byID)
			if err != nil {
				s.appendSyncLog(ctx, "mirror_image", mode, "failed", err.Error())
				return result, err
			}
			result.Images += created
		}
		s.appendSyncLog(ctx, "mirror_image", mode, "ok", fmt.Sprintf("goods_type_id=%d images=%d", goodsTypeID, result.Images))
	}
	return result, nil
}

func (s *Service) importLines(ctx context.Context, cli AutomationClient, goodsTypeID int64, mode string, lines []appshared.AutomationLine, plans map[int64]domain.PlanGroup, regions, addLines bool, result *SyncResult) error {
	current, err := s.catalog.ListRegions(ctx)
	if err != nil {
		return err
	}
	byCode := map[string]int64{}
	byName := map[string]int64{}
	for _, r := range current {
		if r.GoodsTypeID != goodsTypeID {
			continue
		}
		byCode[r.Code] = r.ID
		if !strings.HasPrefix(r.Code, "area-") && r.Name != "" {
			byName[r.Name] = r.ID
		}
	}
	// A controller migration can renumber areas. Existing line bindings are
	// authoritative. Never move an existing line or infer an ambiguous region.
	mapped := map[int64]int64{}
	for _, line := range lines {
		if id := plans[line.ID].RegionID; id > 0 && line.AreaID > 0 {
			if prev, ok := mapped[line.AreaID]; ok && prev != id {
				mapped[line.AreaID] = 0
			} else {
				mapped[line.AreaID] = id
			}
		}
	}
	areas := map[int64]AutomationArea{}
	if regions {
		items, e := cli.ListAreas(ctx)
		if e != nil {
			s.appendSyncLog(ctx, "area", mode, "warn", "area endpoint unavailable; using line IDs")
		}
		for _, a := range items {
			areas[a.ID] = a
		}
	}
	for _, line := range lines {
		if plans[line.ID].ID > 0 || line.ID <= 0 {
			continue
		}
		code := fmt.Sprintf("area-%d", line.AreaID)
		id, known := mapped[line.AreaID]
		if !known {
			id = byCode[code]
			area, found := areas[line.AreaID]
			if !found {
				area.State = line.State
			}
			name := strings.TrimSpace(area.Name)
			if name == "" || name == fmt.Sprintf("Area %d", line.AreaID) {
				name = fmt.Sprintf("地区 %d", line.AreaID)
			}
			if id == 0 {
				id = byName[name]
			}
			if id == 0 && regions {
				r := domain.Region{GoodsTypeID: goodsTypeID, Code: code, Name: name, Active: area.State == 1}
				if err := s.catalog.CreateRegion(ctx, &r); err != nil {
					return err
				}
				id = r.ID
				byCode[code] = id
				result.Regions++
			}
		}
		if !addLines || id <= 0 {
			continue
		}
		pg := domain.PlanGroup{GoodsTypeID: goodsTypeID, RegionID: id, Name: line.Name, LineID: line.ID, Active: line.State == 1, Visible: true, CapacityRemaining: -1}
		if err := s.catalog.CreatePlanGroup(ctx, &pg); err != nil {
			return err
		}
		plans[line.ID] = pg
		result.Lines++
	}
	if regions {
		s.appendSyncLog(ctx, "area", mode, "ok", fmt.Sprintf("goods_type_id=%d areas=%d", goodsTypeID, result.Regions))
	}
	if addLines {
		s.appendSyncLog(ctx, "line", mode, "ok", fmt.Sprintf("goods_type_id=%d lines=%d", goodsTypeID, result.Lines))
	}
	return nil
}

func (s *Service) importProducts(ctx context.Context, cli AutomationClient, goodsTypeID int64, mode string, lines []appshared.AutomationLine, plans map[int64]domain.PlanGroup, result *SyncResult) error {
	packages, err := s.catalog.ListPackages(ctx)
	if err != nil {
		return err
	}
	type key struct{ plan, product int64 }
	existing := map[key]bool{}
	for _, pkg := range packages {
		if pkg.GoodsTypeID != goodsTypeID {
			continue
		}
		id := pkg.IntegrationPackageID
		if id <= 0 {
			id = pkg.ProductID
		}
		existing[key{pkg.PlanGroupID, id}] = true
	}
	finance := false
	if s.goodsTypes != nil {
		gt, e := s.goodsTypes.GetGoodsType(ctx, goodsTypeID)
		if e != nil {
			return e
		}
		finance = gt.AutomationPluginID == "mofang_openapi"
	}
	for _, line := range lines {
		plan := plans[line.ID]
		products, err := cli.ListProducts(ctx, line.ID)
		if err != nil {
			s.appendSyncLog(ctx, "product", mode, "failed", err.Error())
			return err
		}
		for _, product := range products {
			if product.Price <= 0 {
				result.SkippedPrice++
				continue
			}
			k := key{plan.ID, product.ID}
			if existing[k] {
				result.KeptProducts++
				continue
			}
			incomplete := finance && (product.CPU <= 0 || product.MemoryGB <= 0 || product.DiskGB <= 0 || product.Bandwidth <= 0)
			portNum := 30
			if product.PortNum > 0 || (product.Quotas != nil && product.Quotas.PortSpecified) {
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
				Quotas:               product.Quotas,
				SortOrder:            0,
				Active:               !incomplete,
				Visible:              !incomplete,
				CapacityRemaining:    product.CapacityRemaining,
			}
			if err := s.catalog.CreatePackage(ctx, &pkg); err != nil {
				return err
			}

			existing[k] = true
			result.Products++
		}
	}
	return nil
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
			next.Monthly = syncedPrice(pkg, product.Price)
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

// Price and Monthly are integer cents. Zero can mean "quote unavailable"
// for some controllers, so never erase an existing price with it.
func syncedPrice(pkg domain.Package, quote int64) int64 {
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
