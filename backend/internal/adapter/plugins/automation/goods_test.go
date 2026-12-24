package automation

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	plugins "xiaoheiplay/internal/adapter/plugins/core"
	"xiaoheiplay/internal/app/goodstype"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/cryptox"
	"xiaoheiplay/internal/testutil"
)

func TestGoodsConnections(t *testing.T) {
	ctx := context.Background()
	_, repo := testutil.NewTestDB(t, false)
	cipher, err := cryptox.NewAESGCM(base64.RawURLEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	mgr := plugins.NewManager(root, repo, cipher, nil)
	svc := goodstype.NewService(repo, repo).WithConnections(mgr)
	p := domain.PluginInstallation{Category: "automation", PluginID: "lightboat", InstanceID: "default", Enabled: true}
	if err := repo.UpsertPluginInstallation(ctx, &p); err != nil {
		t.Fatal(err)
	}
	server := func(key string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("apikey") != key {
				t.Error("wrong key")
				w.WriteHeader(403)
				return
			}
			fmt.Fprintf(w, `{"code":1,"data":[{"area_id":1,"area_name":%q}]}`, key)
		}))
	}
	a, b := server("test-one"), server("test-two")
	defer a.Close()
	defer b.Close()
	create := func(name, url, key string) domain.GoodsType {
		gt := domain.GoodsType{Name: name, Code: name, AutomationPluginID: "lightboat"}
		cfg := fmt.Sprintf(`{"base_url":%q,"api_key":%q}`, url, key)
		if err := svc.Save(ctx, &gt, &cfg); err != nil {
			t.Fatal(err)
		}
		raw, e := svc.Config(ctx, gt)
		data, _ := json.Marshal(gt)
		if e != nil || strings.Contains(raw, key) || strings.Contains(string(data), gt.AutomationConfigCipher) || !strings.Contains(raw, url) {
			t.Fatal("config not isolated or redacted")
		}
		return gt
	}
	first, second := create("first", a.URL, "test-one"), create("second", b.URL, "test-two")
	cfg := fmt.Sprintf(`{"base_url":%q,"api_key":""}`, b.URL)
	if err := svc.Save(ctx, &first, &cfg); err == nil {
		t.Fatal("key carried over to another address")
	}
	list, e := repo.ListPluginInstallations(ctx)
	if e != nil || len(list) != 1 || list[0].ConfigCipher != "" {
		t.Fatal("wrote installation")
	}
	if testing.Short() || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return
	}
	dir := filepath.Join(root, "automation", "lightboat")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile("../../../../plugins/automation/lightboat/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "manifest.json"), manifest, 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "bin/linux_amd64/plugin"), "../../../../plugin-demo/pluginv1/automation_lightboat")
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("plugin: %v %s", e, out)
	}
	mgr.SetLaunchPolicy(func(path string) error {
		if path != dir {
			return domain.ErrInvalidInput
		}
		return nil
	})
	defer mgr.Halt(list)
	resolver := NewResolver(repo, mgr, nil, nil)
	check := func(id int64, want string) {
		c, e := resolver.ClientForGoodsType(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		areas, e := c.ListAreas(ctx)
		if e != nil || len(areas) != 1 || areas[0].Name != want {
			t.Fatalf("wrong upstream for %d: %v", id, e)
		}
	}
	check(first.ID, "test-one")
	check(second.ID, "test-two")
	old, _ := resolver.ClientForGoodsType(ctx, first.ID)
	cfg = fmt.Sprintf(`{"base_url":%q,"api_key":"","timeout_sec":15}`, a.URL)
	if err := svc.Save(ctx, &first, &cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := old.ListAreas(ctx); !errors.Is(err, domain.ErrGoodsConfigChanged) {
		t.Fatalf("stale call: %v", err)
	}
	check(first.ID, "test-one")
	mgr.Halt(list)
	check(second.ID, "test-two")
	if err := mgr.DisableInstance(ctx, "automation", "lightboat", "default"); err != nil {
		t.Fatal(err)
	}
	stopped, _ := resolver.ClientForGoodsType(ctx, second.ID)
	if _, err := stopped.ListAreas(ctx); !errors.Is(err, domain.ErrPluginInstanceNotEnabled) {
		t.Fatal("disabled plugin still running")
	}
}
