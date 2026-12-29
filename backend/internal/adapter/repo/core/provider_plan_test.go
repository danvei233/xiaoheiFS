package repo_test

import (
	"testing"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestProviderPlanStorage(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	ctx := t.Context()
	plan := domain.Package{GoodsTypeID: 1, PlanGroupID: 1, Name: "provider", Active: true, ProviderValues: `{"system_disk_size":30,"retired":2}`}
	if err := repo.CreatePackage(ctx, &plan); err != nil {
		t.Fatal(err)
	}
	read := func(want string) domain.Package {
		got, e := repo.GetPackage(ctx, plan.ID)
		if e != nil || got.ProviderValues != want {
			t.Fatal(e, got.ProviderValues)
		}
		return got
	}
	old := read(plan.ProviderValues)
	next := old
	next.ProviderValues = ""
	next.Name = "sync"
	if _, err := repo.UpdateSyncedPackage(ctx, old, next); err != nil {
		t.Fatal(err)
	}
	after := read(plan.ProviderValues)
	after.ProviderValues = "{}"
	if err := repo.UpdatePackage(ctx, after); err != nil {
		t.Fatal(err)
	}
	read("{}")
}
