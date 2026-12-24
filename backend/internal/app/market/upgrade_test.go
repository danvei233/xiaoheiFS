package market

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	plugins "xiaoheiplay/internal/adapter/plugins/core"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestCNBPublicResolution(t *testing.T) {
	for _, tc := range []struct {
		host, initial, alternate string
		fallback, ok             bool
	}{
		{"cnb.cool", "169.254.1.44", "114.117.137.126", true, true},
		{"asset.cnb.cool", "169.254.1.49", "134.175.158.15", true, true},
		{"cnb.cool", "114.117.137.126", "", false, true},
		{"cnb.cool", "169.254.1.44", "169.254.169.254", true, false},
		{"cnb.cool", "169.254.1.44", "127.0.0.1", true, false},
		{"cnb.cool", "10.0.0.1", "", false, false},
		{"other.cnb.cool", "169.254.1.49", "", false, false},
		{"cnb.cool.example.org", "169.254.1.44", "", false, false},
		{"mirror.example.org", "169.254.1.44", "", false, false},
	} {
		called := false
		ips, err := publicDestinations(context.Background(), tc.host, []netip.Addr{netip.MustParseAddr(tc.initial)}, func(_ context.Context, host string) ([]netip.Addr, error) {
			called = true
			if !tc.fallback || host != tc.host {
				t.Fatalf("unexpected fallback: %s", host)
			}
			return []netip.Addr{netip.MustParseAddr(tc.alternate)}, nil
		})
		if (err == nil) != tc.ok || called != tc.fallback || (err == nil && (len(ips) != 1 || !public(ips[0]))) {
			t.Errorf("%+v: result %v %v", tc, ips, err)
		}
	}
	for _, ips := range [][]netip.Addr{nil, {netip.MustParseAddr("169.254.1.44"), netip.MustParseAddr("127.0.0.1")}, {netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("10.0.0.1")}} {
		if _, err := publicDestinations(context.Background(), "cnb.cool", ips, nil); err == nil {
			t.Fatal("unsafe or empty answer allowed")
		}
	}
}

func TestRefreshExistingSignatureAtBootstrap(t *testing.T) {
	ctx := context.Background()
	_, repo := testutil.NewTestDB(t, false)
	root := t.TempDir()
	dir := filepath.Join(root, "payment", "example")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(`{"plugin_id":"example","name":"Example","version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"default", "second"} {
		if err := repo.UpsertPluginInstallation(ctx, &domain.PluginInstallation{Category: "payment", PluginID: "example", InstanceID: id, ConfigCipher: "sealed-" + id, Enabled: id == "second", SignatureStatus: domain.PluginSignatureOfficial}); err != nil {
			t.Fatal(err)
		}
	}
	m := plugins.NewManager(root, repo, nil, nil)
	for i := 0; i < 2; i++ {
		if err := m.BootstrapFromDisk(ctx, repo); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"default", "second"} {
			inst, err := repo.GetPluginInstallation(ctx, "payment", "example", id)
			if err != nil || inst.SignatureStatus != domain.PluginSignatureUnsigned || inst.ConfigCipher != "sealed-"+id || inst.Enabled != (id == "second") {
				t.Fatalf("unexpected state for %s: %s %v", id, inst.SignatureStatus, err)
			}
		}
	}
}
