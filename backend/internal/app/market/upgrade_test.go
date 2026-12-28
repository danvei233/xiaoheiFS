package market

import (
	"context"

	"os"
	"path/filepath"
	"testing"

	plugins "xiaoheiplay/internal/adapter/plugins/core"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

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
