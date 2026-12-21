package plugins

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/cryptox"

	p "xiaoheiplay/plugin/v1"
)

// Run the actual plugin binaries through the host handshake. Use only local HTTP fixtures.
func TestUpstreamPluginProcesses(t *testing.T) {
	if testing.Short() {
		t.Skip("builds three executables")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/open/catalog":
			fmt.Fprint(w, `{"plan_groups":[{"id":9,"region_id":1,"line_id":9,"active":true,"visible":true,"name":"L","goods_type_id":1}]}`)
		case "/zjmf_api_login":
			fmt.Fprint(w, `{"status":200,"jwt":"test"}`)
		case "/cart/all":
			fmt.Fprint(w, `{"status":200,"data":{"products":[{"id":1,"name":"G","products":[{"id":9,"name":"L"}]}]}}`)
		case "/api/v1/mirror_os/enable":
			fmt.Fprint(w, `{"status":200,"data":{"os":[{"id":20,"name":"Debian"}]}}`)
		default:
			t.Error("unexpected call", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	base := t.TempDir()
	host := NewRuntime(base)
	for _, tt := range []struct{ id, config string }{
		{"xiaohei_proxy", `{"base_url":%q,"open_akid":"test","open_key":"test","goods_type_id":1}`},
		{"mofang_openapi", `{"base_url":%q,"api_mode":"zjmf","account":"test","api_password":"test"}`},
		{"mofang_cloud", `{"base_url":%q,"api_mode":"dcims","account":"test","secret":"fixture","server_group_id":9}`},
	} {
		t.Run(tt.id, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			root := filepath.Join("..", "..", "..", "..")
			src := filepath.Join(root, "plugins", "automation", tt.id)
			dst := filepath.Join(base, "automation", tt.id)
			if err := os.MkdirAll(dst, 0700); err != nil {
				t.Fatal(err)
			}
			raw, e := os.ReadFile(filepath.Join(src, "manifest.json"))
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(dst, "manifest.json"), raw, 0600); e != nil {
				t.Fatal(e)
			}
			manifest, err := ReadManifest(dst)
			if err != nil {
				t.Fatal(err)
			}
			entry := manifest.Binaries[runtime.GOOS+"_"+runtime.GOARCH]
			if entry == "" {
				t.Skip("platform not packaged")
			}
			cmd := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(dst, entry), "./plugin-demo/pluginv1/automation_"+tt.id)
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("build %s: %s", err, out)
			}
			cfg := fmt.Sprintf(tt.config, srv.URL)
			if _, err := host.Start(ctx, "automation", tt.id, "fixture", cfg); err != nil {
				t.Fatal(err)
			}
			defer host.Stop("automation", tt.id, "fixture")
			proc, ok := host.GetRunning("automation", tt.id, "fixture")
			if !ok || proc.automation == nil {
				t.Fatal("missing automation service")
			}
			v, e := proc.core.ValidateConfig(ctx, &p.ValidateConfigRequest{ConfigJson: cfg})
			if e != nil || !v.Ok {
				t.Fatal(v, e)
			}
			schema, e := proc.core.GetConfigSchema(ctx, &p.Empty{})
			if e != nil {
				t.Fatal(e)
			}
			for name, s := range map[string]string{"config.schema": schema.JsonSchema, "config.ui": schema.UiSchema} {
				body, e := os.ReadFile(filepath.Join(src, "schemas", name+".json"))
				if e != nil {
					t.Fatal(e)
				}
				var a, b any
				if json.Unmarshal(body, &a) != nil || json.Unmarshal([]byte(s), &b) != nil || !reflect.DeepEqual(a, b) {
					t.Fatalf("runtime and installed %s differ", name)
				}
			}
			// Exercise the admin save path and hot reload, including a round trip
			// through a redacted password field and scoped catalog IDs.
			if err := os.CopyFS(filepath.Join(dst, "schemas"), os.DirFS(filepath.Join(src, "schemas"))); err != nil {
				t.Fatal(err)
			}
			cipher, err := cryptox.NewAESGCM(base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
			if err != nil {
				t.Fatal(err)
			}
			repo := &fakePluginInstallationRepo{inst: domain.PluginInstallation{Category: "automation", PluginID: tt.id, InstanceID: "fixture", Enabled: true}}
			mgr := NewManager(base, repo, cipher, nil)
			mgr.runtime = host
			if e = mgr.UpdateConfigInstance(ctx, "automation", tt.id, "fixture", cfg); e != nil {
				t.Fatal(e)
			}
			redacted, e := mgr.GetConfigInstance(ctx, "automation", tt.id, "fixture")
			if e != nil {
				t.Fatal(e)
			}
			var form map[string]any
			if err = json.Unmarshal([]byte(redacted), &form); err != nil {
				t.Fatal(err)
			}
			secret := map[string]string{"mofang_openapi": "api_password", "xiaohei_proxy": "open_key", "mofang_cloud": "secret"}[tt.id]
			if form[secret] != "" {
				t.Fatal("expected redacted credential")
			}
			form["catalog_namespace"] = 1
			raw, e = json.Marshal(form)
			if e != nil {
				t.Fatal(e)
			}
			if e = mgr.UpdateConfigInstance(ctx, "automation", tt.id, "fixture", string(raw)); e != nil {
				t.Fatal(e)
			}
			const space = 10000000000
			lines, e := proc.automation.ListLines(ctx, &p.Empty{})
			if e != nil || len(lines.Items) != 1 || lines.Items[0].Id != space+9 {
				t.Fatal(lines, e)
			}
			if tt.id == "mofang_cloud" {
				imgs, e := proc.automation.ListImages(ctx, &p.ListImagesRequest{LineId: space + 9})
				if e != nil || len(imgs.Items) != 1 || imgs.Items[0].Id != space+20 {
					t.Fatal(imgs, e)
				}
			}
		})
	}
}
