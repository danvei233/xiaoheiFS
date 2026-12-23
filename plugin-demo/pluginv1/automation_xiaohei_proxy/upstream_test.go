//go:build host_integration

package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"google.golang.org/grpc/metadata"
	httpapi "xiaoheiplay/internal/adapter/http"
	"xiaoheiplay/internal/app/openapi"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/app/userapikey"
	"xiaoheiplay/internal/testutil"
	"xiaoheiplay/internal/testutilhttp"
	p "xiaoheiplay/plugin/v1"
)

// Exercise the actual upstream router, signed-key middleware, catalog DTOs and wallet.
func TestSignedUpstream(t *testing.T) {
	ctx := context.Background()
	env := testutilhttp.NewTestEnv(t, false)
	env.Automation.HostInfo = map[int64]shared.AutomationHostInfo{
		1001: {HostID: 1001, HostName: "remote", State: 2, RemoteIP: "192.0.2.201"},
	}
	keys := userapikey.NewService(env.Repo)
	svc := openapi.NewService(env.OrderSvc, env.PaymentSvc, env.Repo)
	h := httpapi.NewHandler(httpapi.HandlerDeps{CatalogSvc: env.CatalogSvc, UserAPIKeySvc: keys, OpenAPISvc: svc, OrderSvc: env.OrderSvc, VPSSvc: env.VpsSvc, JWTSecret: env.JWTSecret, AuthSvc: env.AuthSvc})
	mw := httpapi.NewMiddleware(env.JWTSecret, nil, keys, env.PermissionSvc, env.AuthSvc, nil)
	up := httptest.NewServer(httpapi.NewServer(h, mw).Engine)
	defer up.Close()
	user := testutil.CreateUser(t, env.Repo, "upstream", "upstream@example.com", "password123")
	key, e := keys.Create(ctx, user.ID, "proxy", nil)
	if e != nil {
		t.Fatal(e)
	}
	types, e := env.Repo.ListGoodsTypes(ctx)
	if e != nil || len(types) < 1 {
		t.Fatal(e)
	}
	gt := types[0].ID
	seed := testutil.SeedCatalog(t, env.Repo)
	seed.Region.GoodsTypeID = gt
	seed.PlanGroup.GoodsTypeID = gt
	seed.Package.GoodsTypeID = gt
	if e = env.Repo.UpdateRegion(ctx, seed.Region); e != nil {
		t.Fatal(e)
	}
	if e = env.Repo.UpdatePlanGroup(ctx, seed.PlanGroup); e != nil {
		t.Fatal(e)
	}
	if e = env.Repo.UpdatePackage(ctx, seed.Package); e != nil {
		t.Fatal(e)
	}
	c := NewClient(up.URL, key.Key.AKID, key.Secret, "", 1, gt, time.Second*10)
	bad := NewClient(up.URL, key.Key.AKID, "invalid", "", 1, gt, time.Second*10)
	if _, e := bad.ListAreas(ctx); e == nil {
		t.Fatal("invalid secret accepted")
	}
	lines, e := c.ListLines(ctx)
	if e != nil || len(lines) != 1 {
		t.Fatalf("lines: %+v %v", lines, e)
	}
	products, e := c.ListProducts(ctx, lines[0].ID)
	if e != nil || len(products) != 1 || products[0].Price != seed.Package.Monthly {
		t.Fatalf("products: %+v %v", products, e)
	}
	priced := NewClient(up.URL, key.Key.AKID, key.Secret, "", 1.25, gt, time.Second*10)
	quote, err := priced.ListProducts(ctx, lines[0].ID)
	if err != nil || len(quote) != 1 || quote[0].Price != (seed.Package.Monthly*125+50)/100 {
		t.Fatal(quote, err)
	}
	images, e := c.ListImages(ctx, lines[0].ID)
	if e != nil || len(images) != 1 {
		t.Fatalf("images: %+v %v", images, e)
	}
	if _, e = env.WalletSvc.AdjustBalance(ctx, 1, user.ID, 10000, "test"); e != nil {
		t.Fatal(e)
	}
	ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("xh-request-id", "order-test-123"))
	req := shared.AutomationCreateHostRequest{LineID: lines[0].ID, PackageID: products[0].ID, ImageID: images[0].ImageID, CPU: 2, MemoryGB: 4, DiskGB: 40, Bandwidth: 10, ExpireTime: time.Now().AddDate(0, 1, 0)}
	res, e := c.CreateHost(ctx, req)
	if e != nil || res.HostID <= 0 && c.taskID == "" {
		t.Fatalf("create %+v %v", res, e)
	}
	before, e := env.WalletSvc.GetWallet(ctx, user.ID)
	if e != nil || before.Balance != 10000-seed.Package.Monthly {
		t.Fatalf("wallet %+v %v", before, e)
	}
	var orderID, itemID int64
	if _, e = fmt.Sscanf(c.taskID, "xh-create:%d:%d", &orderID, &itemID); e != nil {
		t.Fatal(e)
	}
	// The signed wallet checkout starts the upstream worker automatically.
	// Wait for that worker's instance, never insert a second one for this item.
	a := automationServer{core: &coreServer{cfg: config{BaseURL: up.URL, OpenAKID: key.Key.AKID, OpenKey: key.Secret, GoodsTypeID: gt}}}
	waitCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var r *p.OperationResult
	for {
		r, e = a.QueryTask(waitCtx, &p.QueryTaskRequest{TaskId: c.taskID})
		if e != nil || r.TaskStatus == "failed" {
			t.Fatal(r, e)
		}
		if r.TaskStatus == "succeeded" {
			break
		}
		select {
		case <-waitCtx.Done():
			t.Fatal("timed out waiting for upstream order", orderID, r)
		case <-time.After(50 * time.Millisecond):
		}
	}
	inst, e := env.Repo.GetInstanceByOrderItem(ctx, itemID)
	if e != nil || inst.UserID != user.ID || r.HostId != inst.ID || res.HostID != 0 && res.HostID != r.HostId {
		t.Fatal("wrong upstream instance", r, e)
	}
	info, e := c.GetHostInfo(ctx, r.HostId)
	if e != nil || info.RemoteIP != "192.0.2.201" || info.State != 2 {
		t.Fatal(info, e)
	}
	stranger := testutil.CreateUser(t, env.Repo, "other", "other@example.com", "password123")
	other, e := keys.Create(ctx, stranger.ID, "different", nil)
	if e != nil {
		t.Fatal(e)
	}
	isolated := NewClient(up.URL, other.Key.AKID, other.Secret, "", 1, gt, 5*time.Second)
	var result orderResult
	if e = isolated.openJSON(ctx, "GET", fmt.Sprintf("/api/v1/open/orders/%d", orderID), nil, nil, &result); e == nil {
		t.Fatal("exposed another user's order")
	}
	if _, e = isolated.GetHostInfo(ctx, r.HostId); e == nil {
		t.Fatal("exposed another user's VPS")
	}
	again, e := c.CreateHost(ctx, req)
	if e == nil || c.lastStatus != 409 || again.HostID != 0 {
		t.Fatalf("repeat %+v %v", again, e)
	}
	after, e := env.WalletSvc.GetWallet(ctx, user.ID)
	if e != nil || after.Balance != before.Balance {
		t.Fatal("duplicate debit", e)
	}
}
