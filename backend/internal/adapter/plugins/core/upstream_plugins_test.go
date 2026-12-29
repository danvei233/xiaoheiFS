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
	"xiaoheiplay/pkg/provider"

	"xiaoheiplay/plugin-demo/compat/mofangcloud"
	"xiaoheiplay/plugin-demo/compat/zjmf358"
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
	host.policy = func(string) error { return nil } // This test builds its own unsigned fixture.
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
				if json.Unmarshal(body, &a) != nil || json.Unmarshal([]byte(s), &b) != nil {
					t.Fatalf("invalid JSON in %s", name)
				}
				// The live plan schema depends on the active goods binding and
				// is intentionally absent from the static connection form.
				if name == "config.schema" && tt.id == "mofang_cloud" {
					obj, ok := b.(map[string]any)
					data, err := json.Marshal(obj["x-provider"])
					var profile provider.Schema
					if !ok || err != nil || json.Unmarshal(data, &profile) != nil || !profile.Valid() || len(profile.Fields) < 2 || !profile.DiskFixed {
						t.Fatal("missing or invalid live provider declaration")
					}
					delete(obj, "x-provider")
				}
				if !reflect.DeepEqual(a, b) {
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
			if tt.id == "mofang_openapi" {
				fixture := httptest.NewServer(zjmf358.New(2100))
				defer fixture.Close()
				finance := fmt.Sprintf(`{"base_url":%q,"api_mode":"zjmf","zjmf_profile":"module","account":"agent","api_password":"sample+&~","enable_create_host":true,"catalog_namespace":1}`, fixture.URL)
				if err := mgr.UpdateConfigInstance(ctx, "automation", tt.id, "fixture", finance); err != nil {
					t.Fatal(err)
				}
				checkFinance358(t, ctx, proc.automation, space)
			}
			if tt.id == "mofang_cloud" {
				imgs, e := proc.automation.ListImages(ctx, &p.ListImagesRequest{LineId: space + 9})
				if e != nil || len(imgs.Items) != 1 || imgs.Items[0].Id != space+20 {
					t.Fatal(imgs, e)
				}
				for _, mode := range []string{"dcims", "legacy"} {
					sim := mofangcloud.New(mode)
					fixture := httptest.NewServer(sim)
					defer fixture.Close()
					cfg := fmt.Sprintf(`{"base_url":%q,"api_mode":%q,"account":"agent","secret":%q,"server_group_id":8,"client_id":31,"catalog_namespace":1}`, fixture.URL, mode, mofangcloud.Secret)
					if err := mgr.UpdateConfigInstance(ctx, "automation", tt.id, "fixture", cfg); err != nil {
						t.Fatal(err)
					}
					api := proc.automation
					create := &p.CreateInstanceRequest{LineId: space + 8, ImageId: space + 14, Password: "fixture", Name: "fixture", Cpu: 2, MemoryGb: 2, DiskGb: 40, BandwidthMbps: 10}
					result, err := api.CreateInstance(ctx, create)
					if err != nil || result.GetInstanceId() != 42 {
						t.Fatal(result, err)
					}
					if _, err = api.Shutdown(ctx, &p.ShutdownRequest{InstanceId: 42}); err != nil {
						t.Fatal(err)
					}
					info, err := api.GetInstance(ctx, &p.GetInstanceRequest{InstanceId: 42})
					if err != nil || info.GetInstance().GetState() != 3 || info.GetInstance().GetRemoteIp() != "192.0.2.42" {
						t.Fatal(info, err)
					}
					if _, err = api.Start(ctx, &p.StartRequest{InstanceId: 42}); err != nil {
						t.Fatal(err)
					}
					link, err := api.GetVNCURL(ctx, &p.GetVNCURLRequest{InstanceId: 42})
					if err != nil || link.GetUrl() != mofangcloud.Link {
						t.Fatal(link, err)
					}
					if _, err = api.Destroy(ctx, &p.DestroyRequest{InstanceId: 42}); err != nil {
						t.Fatal(err)
					}
					status, _ := sim.Snapshot()
					if status.Terminated != 1 || status.Power != "on" || status.Created != 1 {
						t.Fatal(status)
					}
				}

			}
		})
	}
}

func checkFinance358(t *testing.T, ctx context.Context, client p.AutomationServiceClient, space int64) {
	t.Helper()
	lines, err := client.ListLines(ctx, &p.Empty{})
	if err != nil || len(lines.Items) != 1 || lines.Items[0].Id != space+81 {
		t.Fatal(lines, err)
	}
	line := lines.Items[0].Id
	packages, err := client.ListPackages(ctx, &p.ListPackagesRequest{LineId: line})
	if err != nil || len(packages.Items) != 1 || packages.Items[0].MonthlyPrice != 1050 || packages.Items[0].Cpu != 1 || packages.Items[0].MemoryGb != 1 {
		t.Fatal(packages, err)
	}
	images, err := client.ListImages(ctx, &p.ListImagesRequest{LineId: line})
	if err != nil || len(images.Items) != 1 || images.Items[0].Id != space+14 {
		t.Fatal(images, err)
	}
	created, err := client.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: line, PackageId: packages.Items[0].Id, ImageId: images.Items[0].Id, Name: "fixture", Password: "test-only"})
	if err != nil || created.InstanceId != 42 {
		t.Fatal(created, err)
	}
	receipt, err := client.QueryTask(ctx, &p.QueryTaskRequest{TaskId: "zjmf-invoice:99"})
	if err != nil || receipt.HostId != 42 || receipt.TaskStatus != "succeeded" {
		t.Fatal(receipt, err)
	}
	host, err := client.GetInstance(ctx, &p.GetInstanceRequest{InstanceId: created.InstanceId})
	if err != nil || host.Instance.State != 2 || host.Instance.RemoteIp != "192.0.2.42" {
		t.Fatal(host, err)
	}
	next := time.Unix(host.Instance.ExpireAtUnix, 0).UTC().AddDate(0, 1, 0).Unix()
	if op, e := client.Renew(ctx, &p.RenewRequest{InstanceId: 42, NextDueAtUnix: next}); e != nil || !op.Ok {
		t.Fatal(op, e)
	}
	host, err = client.GetInstance(ctx, &p.GetInstanceRequest{InstanceId: 42})
	if err != nil || host.Instance.ExpireAtUnix != next {
		t.Fatal(host, err)
	}
	cancel, err := client.Destroy(ctx, &p.DestroyRequest{InstanceId: 42})
	if err != nil || cancel.TaskStatus != "pending" || cancel.Deleted || cancel.TaskId == "" {
		t.Fatal(cancel, err)
	}
	for _, done := range []bool{false, true} {
		op, e := client.QueryTask(ctx, &p.QueryTaskRequest{InstanceId: 42, TaskId: cancel.TaskId})
		if e != nil || op.Deleted != done || op.HostId != 42 || op.Action != "delete" || (op.TaskStatus == "succeeded") != done {
			t.Fatal(op, e)
		}
	}
}
