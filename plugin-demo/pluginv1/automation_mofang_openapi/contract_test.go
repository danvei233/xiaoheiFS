//go:build host_integration

package main

import (
	"fmt"
	"testing"
	"time"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/plugin-demo/compat"
)

func TestTuraFinanceRequests(t *testing.T) {
	ctx := t.Context()
	addr := compat.Replay(t, "zjmf", nil)
	cfg, err := parseConfigWithDefaults(fmt.Sprintf(`{"api_mode":"zjmf","zjmf_profile":"module","base_url":%q,"account":"agent","api_password":%q}`, addr, compat.Secret))
	if err != nil {
		t.Fatal(err)
	}
	c, err := (&coreServer{cfg: cfg}).newClient()
	if err != nil {
		t.Fatal(err)
	}
	info, err := c.GetHostInfo(ctx, 42)
	if err != nil || info.State != 2 || info.RemoteIP != "192.0.2.42" {
		t.Fatal(info, err)
	}
	for _, action := range []func() error{
		func() error { return c.StartHost(ctx, 42) },
		func() error { return c.ShutdownHost(ctx, 42) },
		func() error { return c.RebootHost(ctx, 42) },
		func() error { return c.ResetOSPassword(ctx, 42, compat.Password) },
		func() error { return c.ResetOS(ctx, 42, 14, compat.Password) },
	} {
		if err := action(); err != nil {
			t.Fatal(err)
		}
	}
	link, err := c.GetVNCURL(ctx, 42)
	if err != nil || link != "https://console.example.invalid/vnc" {
		t.Fatal(link, err)
	}
	pk, err := c.ListProducts(ctx, 81)
	if err != nil || len(pk) != 1 || pk[0].Price != 1050 {
		t.Fatal(pk, err)
	}
	if err = c.RenewHost(ctx, 42, time.Unix(1893456000, 0).AddDate(0, 1, 0)); err != nil {
		t.Fatal(err)
	}
}

func referenceClient(t *testing.T, mode, profile string) *Client {
	t.Helper()
	addr := compat.Replay(t, mode, nil)
	cfg, err := parseConfigWithDefaults(fmt.Sprintf(`{"api_mode":"zjmf","zjmf_profile":%q,"base_url":%q,"account":"agent","api_password":%q,"enable_create_host":true,"cancel_reason":"test","configoption_template":{"101":"{{cpu}}"}}`, profile, addr, compat.Secret))
	if err != nil {
		t.Fatal(err)
	}
	c, err := (&coreServer{cfg: cfg}).newClient()
	if err != nil {
		t.Fatal(err)
	}
	c.session.token = "fixture"
	return c
}
func TestTuraCheckout(t *testing.T) {
	c := referenceClient(t, "checkout", "module")
	c.configOptionTmpl = nil
	host, err := c.CreateHost(t.Context(), shared.AutomationCreateHostRequest{
		LineID: 81, PackageID: 81, ImageID: 14, HostName: "fixture", SysPwd: compat.Password,
		ExpireTime: time.Now().AddDate(0, 1, 0),
	})
	if err != nil || host.HostID != 42 {
		t.Fatal(host, err)
	}
}
func TestTuraLegacyUpgrade(t *testing.T) {
	c := referenceClient(t, "module_v1", "module_v1")
	cpu := 4
	if err := c.ElasticUpdate(t.Context(), shared.AutomationElasticUpdateRequest{HostID: 42, CPU: &cpu}); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteHost(t.Context(), 42); err != nil {
		t.Fatal(err)
	}
}
