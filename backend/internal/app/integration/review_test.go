package integration_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	integration "xiaoheiplay/internal/app/integration"
	shared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func defaults(out integration.ReviewResult) []string {
	var keys []string
	for _, c := range out.Changes {
		if c.Checked {
			keys = append(keys, c.Key)
		}
	}
	return keys
}
func TestCatalogReview(t *testing.T) {
	ctx := context.Background()
	_, r := testutil.NewTestDB(t, false)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for idx, plugin := range []string{"lightboat", "mofang_cloud", "mofang_openapi", "xiaohei_proxy", "openidc_default"} {
		t.Run(plugin, func(t *testing.T) {
			g := domain.GoodsType{Code: plugin, Name: plugin, AutomationPluginID: plugin, AutomationInstanceID: "default", Active: true}
			must(r.CreateGoodsType(ctx, &g))
			l := int64(68 + idx)
			auto := fakeAutomationSync{areas: []shared.AutomationArea{{ID: 986, Name: "晋中", State: 1}}, lines: []shared.AutomationLine{{ID: l, AreaID: 986, Name: "E5", State: 1}}, products: map[int64][]shared.AutomationProduct{l: {{ID: 8, Name: "主机", Price: 2000, CPU: 1, MemoryGB: 2, DiskGB: 20, Bandwidth: 10}, {ID: 9, Name: "默认开通模板"}}}, images: map[int64][]shared.AutomationImage{l: {{ImageID: 12, Name: "Debian"}}}}
			svc := integration.NewService(r, r, r, r, &testutil.FakeAutomationResolver{Client: auto}, r)
			q := integration.ReviewRequest{Mode: "merge", Scopes: []string{"regions", "lines", "products", "images", "prices", "stock"}}
			preview := func() integration.ReviewResult {
				q.Action = "preview"
				out, e := svc.ReviewCatalog(ctx, g.ID, q)
				must(e)
				q.Revision = out.Revision
				q.Action = "apply"
				q.Selected = defaults(out)
				return out
			}
			out := preview()
			if len(q.Selected) != 4 || len(out.Changes) != 5 {
				t.Fatalf("%+v", out)
			}
			q.Selected = q.Selected[1:]
			if _, e := svc.ReviewCatalog(ctx, g.ID, q); e != domain.ErrCatalogSelection {
				t.Fatal(e)
			}
			q.Selected = defaults(out)
			_, e := svc.ReviewCatalog(ctx, g.ID, q)
			must(e)
			if _, e = svc.ReviewCatalog(ctx, g.ID, q); e != domain.ErrCatalogStale {
				t.Fatalf("replay %v", e)
			}
			out = preview()
			if len(q.Selected) != 0 {
				t.Fatalf("repeated %+v", out)
			}
			regions, _ := r.ListRegions(ctx)
			var reg domain.Region
			for _, v := range regions {
				if v.GoodsTypeID == g.ID {
					reg = v
				}
			}
			if reg.Code != "area-986" {
				t.Fatal(reg)
			}
			reg.Name = "山西"
			reg.Code = "sx"
			must(r.UpdateRegion(ctx, reg))
			auto.areas[0].Name = "新晋中"
			auto.lines[0].Name = "E5 v4"
			auto.products[l][0].CPU = 2
			auto.products[l][0].Price = 1200
			out = preview()
			if !reflect.DeepEqual(q.Selected, []string{"line/" + fmt.Sprint(l) + "/name"}) {
				t.Fatalf("protected %+v", out)
			}
			auto.lines[0].Name = "E5 v5"
			if _, e = svc.ReviewCatalog(ctx, g.ID, q); e != domain.ErrCatalogStale {
				t.Fatal(e)
			}
			preview()
			done, e := svc.ReviewCatalog(ctx, g.ID, q)
			must(e)
			got, _ := r.GetRegion(ctx, reg.ID)
			if got != reg {
				t.Fatal(got)
			}
			pkgs, _ := r.ListPackages(ctx)
			for _, v := range pkgs {
				if v.GoodsTypeID == g.ID && (v.Monthly != 2000 || v.Cores != 1) {
					t.Fatal(v)
				}
			}
			q.Action = "undo"
			q.Confirm = true
			q.Revision = done.Undo
			_, e = svc.ReviewCatalog(ctx, g.ID, q)
			must(e)
			preview()
			if len(q.Selected) != 1 {
				t.Fatal(q.Selected)
			}
			q.Selected = []string{"area/986/name"}
			_, e = svc.ReviewCatalog(ctx, g.ID, q)
			must(e)
			auto.areas[0].Name = "晋中二区"
			preview()
			if len(q.Selected) != 2 {
				t.Fatal(q.Selected)
			}
			got, _ = r.GetRegion(ctx, reg.ID)
			if got.Code != "sx" || got.Name != "新晋中" {
				t.Fatal(got)
			}
		})
	}
}

func TestCatalogReviewLegacyMigration(t *testing.T) {
	ctx := context.Background()
	_, r := testutil.NewTestDB(t, false)
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	g := domain.GoodsType{Code: "lb", AutomationPluginID: "lightboat", Name: "轻舟"}
	must(r.CreateGoodsType(ctx, &g))
	a := fakeAutomationSync{areas: []shared.AutomationArea{{ID: 986, Name: "晋中", State: 1}}, lines: []shared.AutomationLine{{ID: 68, AreaID: 986, Name: "E5", State: 1}}}
	reg := domain.Region{GoodsTypeID: g.ID, Code: "area-1", Name: "山西", Active: true}
	must(r.CreateRegion(ctx, &reg))
	line := domain.PlanGroup{GoodsTypeID: g.ID, RegionID: reg.ID, LineID: 68, Name: "E5", Active: true, Visible: true}
	must(r.CreatePlanGroup(ctx, &line))
	pkg := domain.Package{GoodsTypeID: g.ID, PlanGroupID: line.ID, Name: "自定义", Monthly: 1290, Active: true}
	must(r.CreatePackage(ctx, &pkg))
	before, _ := r.ListPackages(ctx)
	s := integration.NewService(r, r, r, r, &testutil.FakeAutomationResolver{Client: a}, r)
	q := integration.ReviewRequest{Action: "preview", Mode: "merge", Scopes: []string{"regions", "lines"}}
	out, e := s.ReviewCatalog(ctx, g.ID, q)
	must(e)
	if len(defaults(out)) != 1 {
		t.Fatal(out)
	}
	q.Action = "apply"
	q.Revision = out.Revision
	q.Selected = []string{"area/986/bind", "area/986/code", "line/68/track"}
	_, e = s.ReviewCatalog(ctx, g.ID, q)
	must(e)
	next, _ := r.GetRegion(ctx, reg.ID)
	after, _ := r.ListPackages(ctx)
	if next.Code != "area-986" || next.Name != "山西" || !reflect.DeepEqual(before, after) {
		t.Fatal(next, after)
	}
	q.Action = "preview"
	out, e = s.ReviewCatalog(ctx, g.ID, q)
	must(e)
	if len(defaults(out)) != 0 || len(out.Changes) != 1 {
		t.Fatal(out)
	}
}

func TestCatalogReviewLineMoveAndLocalProtection(t *testing.T) {
	ctx := context.Background()
	_, r := testutil.NewTestDB(t, false)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	g := domain.GoodsType{Code: "move", Name: "move", AutomationPluginID: "lightboat", Active: true}
	must(r.CreateGoodsType(ctx, &g))
	a := fakeAutomationSync{areas: []shared.AutomationArea{{ID: 1, Name: "A", State: 1}, {ID: 2, Name: "B", State: 1}}, lines: []shared.AutomationLine{{ID: 10, AreaID: 1, Name: "A1", State: 1}, {ID: 20, AreaID: 2, Name: "B1", State: 1}}, products: map[int64][]shared.AutomationProduct{10: {{ID: 88, Name: "p", Price: 1200, CPU: 2, CapacityRemaining: 3}}}}
	s := integration.NewService(r, r, r, r, &testutil.FakeAutomationResolver{Client: a}, r)
	q := integration.ReviewRequest{Mode: "merge", Scopes: []string{"regions", "lines", "products", "prices", "stock"}}
	run := func() integration.ReviewResult {
		t.Helper()
		q.Action = "preview"
		v, e := s.ReviewCatalog(ctx, g.ID, q)
		must(e)
		q.Revision = v.Revision
		q.Selected = defaults(v)
		q.Action = "apply"
		if len(q.Selected) > 0 {
			_, e = s.ReviewCatalog(ctx, g.ID, q)
			must(e)
		}
		return v
	}
	run()
	lines, e := r.ListPlanGroups(ctx)
	must(e)
	var local domain.PlanGroup
	for _, v := range lines {
		if v.LineID == 10 {
			local = v
		}
	}
	original := local.RegionID
	a.lines[0].AreaID = 2
	a.lines[0].State = 0
	a.products[10][0].Price = 999
	a.products[10][0].CapacityRemaining = 0
	run()
	local, e = r.GetPlanGroup(ctx, local.ID)
	must(e)
	if local.RegionID == original || !local.UpstreamPaused || !local.Active || !local.Visible {
		t.Fatalf("line %+v", local)
	}
	pkgs, e := r.ListPackages(ctx)
	must(e)
	if len(pkgs) != 1 || pkgs[0].Monthly != 1200 || pkgs[0].CapacityRemaining != 0 {
		t.Fatal(pkgs)
	}
	local.RegionID = original
	local.Name = "自定义"
	local.Active = false
	must(r.UpdatePlanGroup(ctx, local))
	a.lines[0].State = 1
	a.lines[0].Name = "upstream"
	v := run()
	if !reflect.DeepEqual(q.Selected, []string{"line/10/sale"}) {
		t.Fatalf("manual fields selected %+v", v)
	}
	local, e = r.GetPlanGroup(ctx, local.ID)
	must(e)
	if local.RegionID != original || local.UpstreamPaused || local.Active || local.Name != "自定义" {
		t.Fatal(local)
	}
	q.Mode = "force"
	q.Action = "preview"
	v, e = s.ReviewCatalog(ctx, g.ID, q)
	must(e)
	q.Revision = v.Revision
	q.Selected = defaults(v)
	q.Action = "apply"
	if len(q.Selected) != 2 {
		t.Fatal(v)
	}
	if _, e = s.ReviewCatalog(ctx, g.ID, q); e != domain.ErrCatalogSelection {
		t.Fatal(e)
	}
	q.Confirm = true
	q.Selected = append(q.Selected, "forged")
	if _, e = s.ReviewCatalog(ctx, g.ID, q); e != domain.ErrCatalogSelection {
		t.Fatal(e)
	}
	check, e := r.GetPlanGroup(ctx, local.ID)
	must(e)
	if check != local {
		t.Fatal("partial transaction persisted")
	}
	q.Selected = defaults(v)
	local.Name = "并发编辑"
	must(r.UpdatePlanGroup(ctx, local))
	if _, e = s.ReviewCatalog(ctx, g.ID, q); e != domain.ErrCatalogStale {
		t.Fatal(e)
	}
}
