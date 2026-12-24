package usertier

import (
	"testing"
	"time"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestPricingFreshAndExpired(t *testing.T) {
	ctx := t.Context()
	_, r := testutil.NewTestDB(t, false)
	s := NewService(r, r, r, r, nil)
	user := testutil.CreateUser(t, r, "buyer", "buyer@example.invalid", "testing123")
	def := domain.UserTierGroup{Name: "base", IsDefault: true}
	vip := domain.UserTierGroup{Name: "vip", Priority: 10}
	for _, g := range []*domain.UserTierGroup{&def, &vip} {
		if e := r.CreateUserTierGroup(ctx, g); e != nil {
			t.Fatal(e)
		}
	}
	plan := domain.PlanGroup{Name: "plan", UnitCore: 100}
	if e := r.CreatePlanGroup(ctx, &plan); e != nil {
		t.Fatal(e)
	}
	pkg := domain.Package{Name: "pkg", PlanGroupID: plan.ID, Monthly: 1000}
	if e := r.CreatePackage(ctx, &pkg); e != nil {
		t.Fatal(e)
	}
	rule := domain.UserTierDiscountRule{GroupID: vip.ID, Scope: domain.UserTierScopePackage, PackageID: pkg.ID, DiscountPermille: 1000}
	if e := r.CreateUserTierDiscountRule(ctx, &rule); e != nil {
		t.Fatal(e)
	}
	if e := s.SetUserGroup(ctx, 1, user.ID, vip.ID, nil); e != nil {
		t.Fatal(e)
	}
	check := func(group, amount int64) {
		p, id, e := s.ResolvePackagePricing(ctx, user.ID, pkg.ID)
		if e != nil || p.MonthlyPrice != amount || id != group {
			t.Errorf("got %d/%d want %d/%d: %v", id, p.MonthlyPrice, group, amount, e)
		}
	}
	check(vip.ID, 900)
	s.rebuildGroupPriceCache(vip.ID)
	pkg.Monthly = 2000
	if e := r.UpdatePackage(ctx, pkg); e != nil {
		t.Fatal(e)
	}
	check(vip.ID, 1800)
	expired := time.Now().Add(-time.Hour)
	if e := s.SetUserGroup(ctx, 1, user.ID, vip.ID, &expired); e != nil {
		t.Fatal(e)
	}
	check(def.ID, 2000)
}
