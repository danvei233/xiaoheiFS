package integration_test

import (
	"context"
	"testing"
	"time"
	appintegration "xiaoheiplay/internal/app/integration"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

type fakeAutomationSync struct {
	areas    []appshared.AutomationArea
	lines    []appshared.AutomationLine
	products map[int64][]appshared.AutomationProduct
	images   map[int64][]appshared.AutomationImage
}

func (f fakeAutomationSync) CreateHost(ctx context.Context, req appshared.AutomationCreateHostRequest) (appshared.AutomationCreateHostResult, error) {
	return appshared.AutomationCreateHostResult{}, nil
}
func (f fakeAutomationSync) GetHostInfo(ctx context.Context, hostID int64) (appshared.AutomationHostInfo, error) {
	return appshared.AutomationHostInfo{}, nil
}
func (f fakeAutomationSync) ListHostSimple(ctx context.Context, searchTag string) ([]appshared.AutomationHostSimple, error) {
	return nil, nil
}
func (f fakeAutomationSync) ElasticUpdate(ctx context.Context, req appshared.AutomationElasticUpdateRequest) error {
	return nil
}
func (f fakeAutomationSync) RenewHost(ctx context.Context, hostID int64, nextDueDate time.Time) error {
	return nil
}
func (f fakeAutomationSync) LockHost(ctx context.Context, hostID int64) error     { return nil }
func (f fakeAutomationSync) UnlockHost(ctx context.Context, hostID int64) error   { return nil }
func (f fakeAutomationSync) DeleteHost(ctx context.Context, hostID int64) error   { return nil }
func (f fakeAutomationSync) StartHost(ctx context.Context, hostID int64) error    { return nil }
func (f fakeAutomationSync) ShutdownHost(ctx context.Context, hostID int64) error { return nil }
func (f fakeAutomationSync) RebootHost(ctx context.Context, hostID int64) error   { return nil }
func (f fakeAutomationSync) ResetOS(ctx context.Context, hostID int64, templateID int64, password string) error {
	return nil
}
func (f fakeAutomationSync) ResetOSPassword(ctx context.Context, hostID int64, password string) error {
	return nil
}
func (f fakeAutomationSync) ListSnapshots(ctx context.Context, hostID int64) ([]appshared.AutomationSnapshot, error) {
	return nil, nil
}
func (f fakeAutomationSync) CreateSnapshot(ctx context.Context, hostID int64) error { return nil }
func (f fakeAutomationSync) DeleteSnapshot(ctx context.Context, hostID int64, snapshotID int64) error {
	return nil
}
func (f fakeAutomationSync) RestoreSnapshot(ctx context.Context, hostID int64, snapshotID int64) error {
	return nil
}
func (f fakeAutomationSync) ListBackups(ctx context.Context, hostID int64) ([]appshared.AutomationBackup, error) {
	return nil, nil
}
func (f fakeAutomationSync) CreateBackup(ctx context.Context, hostID int64) error { return nil }
func (f fakeAutomationSync) DeleteBackup(ctx context.Context, hostID int64, backupID int64) error {
	return nil
}
func (f fakeAutomationSync) RestoreBackup(ctx context.Context, hostID int64, backupID int64) error {
	return nil
}
func (f fakeAutomationSync) ListFirewallRules(ctx context.Context, hostID int64) ([]appshared.AutomationFirewallRule, error) {
	return nil, nil
}
func (f fakeAutomationSync) AddFirewallRule(ctx context.Context, req appshared.AutomationFirewallRuleCreate) error {
	return nil
}
func (f fakeAutomationSync) DeleteFirewallRule(ctx context.Context, hostID int64, ruleID int64) error {
	return nil
}
func (f fakeAutomationSync) ListPortMappings(ctx context.Context, hostID int64) ([]appshared.AutomationPortMapping, error) {
	return nil, nil
}
func (f fakeAutomationSync) AddPortMapping(ctx context.Context, req appshared.AutomationPortMappingCreate) error {
	return nil
}
func (f fakeAutomationSync) FindPortCandidates(ctx context.Context, hostID int64, keywords string) ([]int64, error) {
	return []int64{}, nil
}
func (f fakeAutomationSync) DeletePortMapping(ctx context.Context, hostID int64, mappingID int64) error {
	return nil
}
func (f fakeAutomationSync) GetPanelURL(ctx context.Context, hostName string, panelPassword string) (string, error) {
	return "", nil
}
func (f fakeAutomationSync) ListAreas(ctx context.Context) ([]appshared.AutomationArea, error) {
	return f.areas, nil
}
func (f fakeAutomationSync) ListImages(ctx context.Context, lineID int64) ([]appshared.AutomationImage, error) {
	return f.images[lineID], nil
}
func (f fakeAutomationSync) ListLines(ctx context.Context) ([]appshared.AutomationLine, error) {
	return f.lines, nil
}
func (f fakeAutomationSync) ListProducts(ctx context.Context, lineID int64) ([]appshared.AutomationProduct, error) {
	return f.products[lineID], nil
}
func (f fakeAutomationSync) GetMonitor(ctx context.Context, hostID int64) (appshared.AutomationMonitor, error) {
	return appshared.AutomationMonitor{}, nil
}
func (f fakeAutomationSync) GetVNCURL(ctx context.Context, hostID int64) (string, error) {
	return "", nil
}

func TestIntegrationService_SyncAutomation(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{
		Code:      "default",
		Name:      "Default",
		Active:    true,
		SortOrder: 1,
	}
	if err := repo.CreateGoodsType(context.Background(), &gt); err != nil {
		t.Fatalf("create goods type: %v", err)
	}
	auto := fakeAutomationSync{
		areas: []appshared.AutomationArea{{ID: 1, Name: "Area1", State: 1}},
		lines: []appshared.AutomationLine{{ID: 10, Name: "Line1", AreaID: 1, State: 1}},
		products: map[int64][]appshared.AutomationProduct{
			10: {{ID: 100, Name: "P1", CPU: 1, MemoryGB: 1, DiskGB: 10, Bandwidth: 10, Price: 100}},
		},
		images: map[int64][]appshared.AutomationImage{
			10: {{ImageID: 200, Name: "Ubuntu", Type: "linux"}},
		},
	}
	svc := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	if _, err := svc.SyncAutomation(context.Background(), "merge"); err != nil {
		t.Fatalf("sync: %v", err)
	}
	if _, err := repo.GetRegion(context.Background(), 1); err != nil {
		t.Fatalf("expected region created: %v", err)
	}
	items, _ := repo.ListPlanGroups(context.Background())
	if len(items) == 0 {
		t.Fatalf("expected plan groups")
	}
	pkgs, _ := repo.ListPackages(context.Background())
	if len(pkgs) == 0 {
		t.Fatalf("expected packages")
	}
	images, _ := repo.ListAllSystemImages(context.Background())
	if len(images) == 0 {
		t.Fatalf("expected images")
	}
}

func TestIntegrationService_SyncAutomationImagesForLine(t *testing.T) {
	ctx := context.Background()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{
		Code:      "default",
		Name:      "Default",
		Active:    true,
		SortOrder: 1,
	}
	if err := repo.CreateGoodsType(ctx, &gt); err != nil {
		t.Fatalf("create goods type: %v", err)
	}
	region := domain.Region{GoodsTypeID: gt.ID, Code: "r1", Name: "Region1", Active: true}
	if err := repo.CreateRegion(ctx, &region); err != nil {
		t.Fatalf("create region: %v", err)
	}
	plan := domain.PlanGroup{
		GoodsTypeID:       gt.ID,
		RegionID:          region.ID,
		Name:              "Line1",
		LineID:            10,
		UnitCore:          1,
		UnitMem:           1,
		UnitDisk:          1,
		UnitBW:            1,
		Active:            true,
		Visible:           true,
		CapacityRemaining: -1,
	}
	if err := repo.CreatePlanGroup(ctx, &plan); err != nil {
		t.Fatalf("create plan group: %v", err)
	}

	auto := fakeAutomationSync{
		images: map[int64][]appshared.AutomationImage{
			10: {
				{ImageID: 201, Name: "Ubuntu 22.04", Type: "linux"},
				{ImageID: 202, Name: "Windows 2022", Type: "windows"},
			},
		},
	}
	svc := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	count, err := svc.SyncAutomationImagesForLine(ctx, 10, "merge")
	if err != nil {
		t.Fatalf("sync line images: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count=2, got %d", count)
	}
	items, err := repo.ListSystemImages(ctx, 10)
	if err != nil {
		t.Fatalf("list line images: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 line images, got %d", len(items))
	}
	auto.images[10] = nil
	if e := svc.SyncLineImages(ctx); e != nil {
		t.Fatal(e)
	}
	if got, e := repo.ListSystemImages(ctx, 10); e != nil || len(got) != 2 {
		t.Fatal("empty report cleared the line", e)
	}
	auto.images[10] = []appshared.AutomationImage{{ImageID: 32430, Name: "Debian 12.5", Type: "linux"}}
	if e := svc.SyncLineImages(ctx); e != nil {
		t.Fatal(e)
	}
	if got, e := repo.ListSystemImages(ctx, 10); e != nil || len(got) != 1 || got[0].ImageID != 32430 {
		t.Fatal("stale image catalog", e)
	}
}

func TestIntegrationService_SyncAutomationImagesForLine_PlanGroupIDFallback(t *testing.T) {
	ctx := context.Background()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{
		Code:      "default",
		Name:      "Default",
		Active:    true,
		SortOrder: 1,
	}
	if err := repo.CreateGoodsType(ctx, &gt); err != nil {
		t.Fatalf("create goods type: %v", err)
	}
	region := domain.Region{GoodsTypeID: gt.ID, Code: "r1", Name: "Region1", Active: true}
	if err := repo.CreateRegion(ctx, &region); err != nil {
		t.Fatalf("create region: %v", err)
	}
	plan := domain.PlanGroup{
		GoodsTypeID:       gt.ID,
		RegionID:          region.ID,
		Name:              "Line1",
		LineID:            10,
		UnitCore:          1,
		UnitMem:           1,
		UnitDisk:          1,
		UnitBW:            1,
		Active:            true,
		Visible:           true,
		CapacityRemaining: -1,
	}
	if err := repo.CreatePlanGroup(ctx, &plan); err != nil {
		t.Fatalf("create plan group: %v", err)
	}

	auto := fakeAutomationSync{
		images: map[int64][]appshared.AutomationImage{
			10: {
				{ImageID: 301, Name: "Ubuntu", Type: "linux"},
			},
		},
	}
	svc := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	count, err := svc.SyncAutomationImagesForLine(ctx, plan.ID, "merge")
	if err != nil {
		t.Fatalf("sync line images by plan group id: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count=1, got %d", count)
	}
	items, err := repo.ListSystemImages(ctx, 10)
	if err != nil {
		t.Fatalf("list line images: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 line image, got %d", len(items))
	}
}

func TestIntegrationService_ListAutomationCatalogOptions(t *testing.T) {
	ctx := context.Background()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{
		Code:      "default",
		Name:      "Default",
		Active:    true,
		SortOrder: 1,
	}
	if err := repo.CreateGoodsType(ctx, &gt); err != nil {
		t.Fatalf("create goods type: %v", err)
	}
	auto := fakeAutomationSync{
		lines: []appshared.AutomationLine{
			{ID: 10, Name: "Line-10", AreaID: 1, State: 1},
		},
		products: map[int64][]appshared.AutomationProduct{
			10: {
				{ID: 101, Name: "P-101", CPU: 1, MemoryGB: 1, DiskGB: 20, Bandwidth: 10, Price: 1000, PortNum: 20, CapacityRemaining: 5},
			},
		},
	}
	svc := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	res, err := svc.ListAutomationCatalogOptions(ctx, gt.ID)
	if err != nil {
		t.Fatalf("list options: %v", err)
	}
	if len(res.LineItems) != 1 || len(res.ProductTypeItems) != 1 {
		t.Fatalf("expected one line and product-type option, got lines=%d product_types=%d", len(res.LineItems), len(res.ProductTypeItems))
	}
	if len(res.PackageItems) != 1 {
		t.Fatalf("expected one package option, got %d", len(res.PackageItems))
	}
	if res.PackageItems[0].LineID != 10 || res.PackageItems[0].ID != 101 {
		t.Fatalf("unexpected package option: %+v", res.PackageItems[0])
	}
}

var _ appshared.AutomationClient = (*fakeAutomationSync)(nil)

func TestFinanceSyncPreservesManualSpecs(t *testing.T) {
	ctx := context.Background()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{Code: "supplier", Name: "Finance", Active: true, AutomationCategory: "automation", AutomationPluginID: "mofang_openapi"}
	if err := repo.CreateGoodsType(ctx, &gt); err != nil {
		t.Fatal(err)
	}
	auto := fakeAutomationSync{
		areas:    []appshared.AutomationArea{{ID: 20000000001, Name: "Group", State: 1}},
		lines:    []appshared.AutomationLine{{ID: 20000000007, Name: "KVM", AreaID: 20000000001, State: 1}},
		products: map[int64][]appshared.AutomationProduct{20000000007: {{ID: 7, Name: "KVM", Price: 500, CPU: 2, CapacityRemaining: 2}}},
		images:   map[int64][]appshared.AutomationImage{20000000007: {{ImageID: 20000000005, Name: "Debian", Type: "linux"}}},
	}
	s := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	sync := func() domain.Package {
		if _, e := s.SyncAutomationForGoodsType(ctx, gt.ID, "merge"); e != nil {
			t.Fatal(e)
		}
		pkgs, e := repo.ListPackages(ctx)
		if e != nil || len(pkgs) != 1 {
			t.Fatal(pkgs, e)
		}
		return pkgs[0]
	}
	pkg := sync()
	if pkg.Active || pkg.Visible {
		t.Fatal("incomplete specifications are on sale")
	}
	pkg.MemoryGB = 4
	pkg.DiskGB = 40
	pkg.BandwidthMB = 10
	pkg.Visible = true
	pkg.Active = true
	if e := repo.UpdatePackage(ctx, pkg); e != nil {
		t.Fatal(e)
	}
	pkg = sync()
	if !pkg.Active || !pkg.Visible || pkg.MemoryGB != 4 || pkg.DiskGB != 40 || pkg.BandwidthMB != 10 {
		t.Fatal(pkg)
	}
}

func TestPriceSyncAndStableBindings(t *testing.T) {
	ctx := t.Context()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{Code: "provider", Name: "Provider", AutomationInstanceID: "default", Active: true, AutomationPluginID: "mofang_openapi", AutomationCategory: "automation"}
	if e := repo.CreateGoodsType(ctx, &gt); e != nil {
		t.Fatal(e)
	}
	auto := fakeAutomationSync{
		areas:    []appshared.AutomationArea{{ID: 3, Name: "Same", State: 1}, {ID: 4, Name: "Same", State: 1}},
		lines:    []appshared.AutomationLine{{ID: 10, AreaID: 3, Name: "A", State: 1}, {ID: 11, AreaID: 4, Name: "B", State: 1}},
		products: map[int64][]appshared.AutomationProduct{10: {{ID: 20, Name: "KVM", Price: 1234, CapacityRemaining: 2}, {ID: 21, Name: "KVM", Price: 2345, CapacityRemaining: 1}}},
	}
	s := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	full := func(mode string) {
		t.Helper()
		if _, e := s.SyncAutomationForGoodsType(ctx, gt.ID, mode); e != nil {
			t.Fatal(e)
		}
	}
	full("merge")
	packages, e := repo.ListPackages(ctx)
	if e != nil || len(packages) != 2 {
		t.Fatal("confused identical names", packages, e)
	}
	plans, e := repo.ListPlanGroups(ctx)
	if e != nil || len(plans) != 2 || plans[0].RegionID == plans[1].RegionID {
		t.Fatal(plans, e)
	}
	pkg := packages[0]
	if pkg.IntegrationPackageID != 20 {
		pkg = packages[1]
	}
	if pkg.Monthly != 1234 {
		t.Fatal(pkg)
	}
	read := func() domain.Package {
		t.Helper()
		p, e := repo.GetPackage(ctx, pkg.ID)
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	save := func(p domain.Package) {
		t.Helper()
		if e := repo.UpdatePackage(ctx, p); e != nil {
			t.Fatal(e)
		}
	}
	tick := func(want int64) {
		t.Helper()
		if _, e := s.SyncAutomationInventoryForGoodsType(ctx, gt.ID); e != nil {
			t.Fatal(e)
		}
		if p := read(); p.Monthly != want || p.IntegrationPackageID != 20 {
			t.Fatalf("want %d got %+v", want, p)
		}
	}
	parent := &auto.products[10][0]
	parent.Price = 2101
	tick(1234)
	full("merge")
	if read().Monthly != 1234 {
		t.Fatal("old installations must retain local prices")
	}
	pkg.PriceSync = "follow"
	pkg.PricePercent = 125
	save(pkg)
	tick(2626)
	parent.Price = 1002
	tick(1253)
	pkg = read()
	pkg.PriceSync = "floor"
	save(pkg)
	parent.Price = 500
	tick(1253)
	parent.Price = 2000
	parent.CapacityRemaining = -2
	tick(2500)
	before := read()
	if before.CapacityRemaining != 2 {
		t.Fatal(before)
	}
	pkg = before
	pkg.Monthly = 100
	pkg.PriceSync = "manual"
	save(pkg)
	if e := repo.UpsertSetting(ctx, domain.Setting{Key: "integration_price_policy", ValueJSON: "overwrite_if_local_below_upstream"}); e != nil {
		t.Fatal(e)
	}
	parent.Price = 3000
	parent.CapacityRemaining = 0
	full("override")
	tick(100)
	if read().CapacityRemaining != 0 {
		t.Fatal("manual price blocked inventory")
	}
	stale := before
	stale.Monthly = 5000
	if changed, e := repo.UpdateSyncedPackage(ctx, before, stale); e != nil || changed || read().Monthly != 100 {
		t.Fatal("concurrent override lost", changed, e)
	}
	pkg = read()
	pkg.PriceSync = "follow"
	save(pkg)
	parent.Price = 0
	tick(100)
	parent.Price = 1234
	full("merge")
	tick(1543)
	// A failed provider must not stop the scheduled job before healthy suppliers.
	broken := domain.GoodsType{Code: "down", Name: "Offline", SortOrder: -10, Active: true, AutomationPluginID: "offline", AutomationInstanceID: "default"}
	if e := repo.CreateGoodsType(ctx, &broken); e != nil {
		t.Fatal(e)
	}
	partial := appintegration.NewService(repo, repo, repo, repo, selectiveProvider{down: broken.ID, client: auto}, repo)
	parent.Price = 2400
	n, e := partial.SyncAutomationInventoryForGoodsType(ctx, 0)
	if e == nil || n < 1 || read().Monthly != 3000 {
		t.Fatalf("failed provider blocked valid prices: %v %d %d", e, n, read().Monthly)
	}
}

type selectiveProvider struct {
	down   int64
	client appshared.AutomationClient
}

func (r selectiveProvider) ClientForGoodsType(ctx context.Context, id int64) (appshared.AutomationClient, error) {
	if id == r.down {
		return nil, appshared.ErrInvalidInput
	}
	return r.client, nil
}

func TestSelectiveCatalogSync(t *testing.T) {
	ctx := t.Context()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{Code: "lightboat", Name: "轻舟", Active: true, AutomationPluginID: "lightboat"}
	if err := repo.CreateGoodsType(ctx, &gt); err != nil {
		t.Fatal(err)
	}
	auto := fakeAutomationSync{
		areas:    []appshared.AutomationArea{{ID: 1, Name: "山西", State: 1}},
		lines:    []appshared.AutomationLine{{ID: 68, AreaID: 1, Name: "原线路", State: 1}},
		products: map[int64][]appshared.AutomationProduct{68: {{ID: 1981, Name: "默认开通模板", Price: 0}, {ID: 2, Name: "本地套餐", CPU: 2, Price: 1234, CapacityRemaining: 10}}},
		images:   map[int64][]appshared.AutomationImage{68: {{ImageID: 99, Name: "Debian"}}},
	}
	s := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	run := func(scope ...string) appintegration.SyncResult {
		t.Helper()
		r, e := s.SyncAutomationForGoodsType(ctx, gt.ID, "merge", scope...)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	if _, e := s.SyncAutomationForGoodsType(ctx, gt.ID, "merge", "invalid"); e == nil {
		t.Fatal("invalid scope accepted")
	}
	if r := run("lines"); r.SkippedLines != 1 {
		t.Fatal(r)
	}
	if r := run("regions"); r.Regions != 1 || r.Lines != 0 {
		t.Fatal(r)
	}
	if r := run("lines"); r.Lines != 1 {
		t.Fatal(r)
	}
	pkgs, _ := repo.ListPackages(ctx)
	imgs, _ := repo.ListAllSystemImages(ctx)
	if len(pkgs)+len(imgs) != 0 {
		t.Fatal("unexpected side effects")
	}
	if r := run("images"); r.Images != 1 {
		t.Fatal(r)
	}
	if r := run("products"); r.Products != 1 || r.SkippedPrice != 1 {
		t.Fatal(r)
	}
	pkgs, _ = repo.ListPackages(ctx)
	if len(pkgs) != 1 || pkgs[0].Name != "本地套餐" {
		t.Fatal(pkgs)
	}
	before := pkgs[0]
	auto.products[68][1].Price = 9900
	auto.products[68][1].Name = "changed"
	auto.products[68][1].CPU = 9
	auto.products[68][1].CapacityRemaining = 1
	auto.lines[0].AreaID = 986
	auto.lines[0].Name = "new name"
	auto.areas[0] = appshared.AutomationArea{ID: 986, Name: "Area 986", State: 1}
	auto.lines = append(auto.lines, appshared.AutomationLine{ID: 395, AreaID: 986, Name: "新线路", State: 1})
	s = appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	if r := run(); r.Products != 0 || r.KeptProducts != 1 || r.Lines != 1 {
		t.Fatal(r)
	}
	regions, _ := repo.ListRegions(ctx)
	plans, _ := repo.ListPlanGroups(ctx)
	if len(regions) != 1 || regions[0].Name != "山西" || len(plans) != 2 {
		t.Fatal(regions, plans)
	}
	for _, p := range plans {
		if p.RegionID != regions[0].ID || p.LineID == 68 && p.Name != "原线路" {
			t.Fatal(p)
		}
	}
	pkgs, _ = repo.ListPackages(ctx)
	if len(pkgs) != 1 || pkgs[0] != before {
		t.Fatal("existing package overwritten", pkgs)
	}
	if r := run(); r.Regions+r.Lines+r.Products+r.Images != 0 {
		t.Fatal(r)
	}
}

func TestSyncedPackageKeepsExplicitZeroAndQuotas(t *testing.T) {
	ctx := t.Context()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{Code: "lb", Name: "LB", Active: true, AutomationPluginID: "lightboat"}
	if e := repo.CreateGoodsType(ctx, &gt); e != nil {
		t.Fatal(e)
	}
	zero, two := int32(0), int32(2)
	auto := fakeAutomationSync{
		areas:    []appshared.AutomationArea{{ID: 986, Name: "晋中", State: 1}},
		lines:    []appshared.AutomationLine{{ID: 68, Name: "A", AreaID: 986, State: 1}},
		products: map[int64][]appshared.AutomationProduct{68: {{ID: 1, Price: 0}, {ID: 2, Name: "new", Price: 1990, CapacityRemaining: -1, Quotas: &domain.PackageQuotas{Snapshot: &zero, Backups: &two, PortSpecified: true}}, {ID: 3, Name: "legacy", Price: 1, CapacityRemaining: -1}}}}
	svc := appintegration.NewService(repo, repo, repo, repo, &testutil.FakeAutomationResolver{Client: auto}, repo)
	res, e := svc.SyncAutomationForGoodsType(ctx, gt.ID, "merge", "regions", "lines", "products")
	if e != nil || res.Products != 2 || res.SkippedPrice != 1 {
		t.Fatal(res, e)
	}
	rows, e := repo.ListPackages(ctx)
	if e != nil || len(rows) != 2 || rows[0].PortNum != 0 || rows[1].PortNum != 30 || rows[1].Quotas != nil {
		t.Fatal(rows, e)
	}
	p := rows[0]
	p.Monthly = 4990
	p.Quotas = nil
	if e := repo.UpdatePackage(ctx, p); e != nil {
		t.Fatal(e)
	}
	if _, e := svc.SyncAutomationForGoodsType(ctx, gt.ID, "merge", "products"); e != nil {
		t.Fatal(e)
	}
	p, e = repo.GetPackage(ctx, p.ID)
	if e != nil || p.Monthly != 4990 || p.Quotas == nil || p.Quotas.Snapshot == nil || *p.Quotas.Snapshot != 0 || p.Quotas.Backups == nil || *p.Quotas.Backups != 2 {
		t.Fatal(p, e)
	}
}
