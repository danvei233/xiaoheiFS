//go:build host_integration

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	httpapi "xiaoheiplay/internal/adapter/http"
	"xiaoheiplay/internal/app/goodstype"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/app/userapikey"
	"xiaoheiplay/internal/app/vps"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
	p "xiaoheiplay/plugin/v1"
)

const panelAddress = "https://console.example.test/login?ticket=single%2Buse&lang=zh"

// The real HTTP router and the proxy run at each hop. Only the plugin transport
// and final provider are in-memory test doubles.
type panelProvider struct {
	*testutil.FakeAutomationClient
	httpapi.PluginAdminService
	plugin string
	panel  func(context.Context, int64) (string, error)
}

func (f *panelProvider) ControllerID() string { return f.plugin + "/instance" }
func (f *panelProvider) LookupTask(context.Context, int64, string, string) (shared.TaskReceipt, error) {
	panic("unexpected task lookup")
}
func (f *panelProvider) GetBoundPanelURL(ctx context.Context, id int64) (string, error) {
	return f.panel(ctx, id)
}
func (f *panelProvider) List(context.Context) ([]shared.PluginListItem, error) {
	item := shared.PluginListItem{Category: "automation", PluginID: f.plugin, InstanceID: "instance", Enabled: true}
	item.Capabilities.Capabilities.Automation = &shared.PluginAutomationCapability{Features: []string{"lifecycle", "vnc"}}
	return []shared.PluginListItem{item}, nil
}

func panelNode(t *testing.T, provider *panelProvider, id int64, binding string, scopes []string) (*automationServer, func(string)) {
	t.Helper()
	ctx := t.Context()
	_, repo := testutil.NewTestDB(t, false)
	gt := domain.GoodsType{Name: "Proxy", Code: "panel", AutomationPluginID: provider.plugin, AutomationInstanceID: "instance", AutomationCategory: "automation"}
	if err := repo.CreateGoodsType(ctx, &gt); err != nil {
		t.Fatal(err)
	}
	user := testutil.CreateUser(t, repo, "test", "test@example.test", "demo")
	other := testutil.CreateUser(t, repo, "other", "other@example.test", "demo")
	inst := domain.VPSInstance{ID: id, GoodsTypeID: gt.ID, UserID: user.ID, Name: "reused", AutomationInstanceID: binding, Status: domain.VPSStatusRunning, AccessInfoJSON: `{"upstream_panel_available":true}`}
	if err := repo.CreateInstance(ctx, &inst); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		got, err := repo.GetInstance(context.Background(), id)
		if err != nil || got.PanelURLCache != "" {
			t.Error("panel ticket persisted or missing instance", err)
		}
	})
	keys := userapikey.NewService(repo)
	svc := vps.NewService(repo, &testutil.FakeAutomationResolver{Client: provider}, repo)
	handler := httpapi.NewHandler(httpapi.HandlerDeps{VPSSvc: svc, GoodsTypes: goodstype.NewService(repo, nil), PluginAdmin: provider, UserAPIKeySvc: keys})
	mw := httpapi.NewMiddleware("test", nil, keys, nil, nil, nil)
	srv := httptest.NewServer(httpapi.NewServer(handler, mw).Engine)
	t.Cleanup(srv.Close)
	issue := func(uid int64, scopes []string) config {
		key, err := keys.Create(ctx, uid, "node", scopes)
		if err != nil {
			t.Fatal(err)
		}
		return config{BaseURL: srv.URL, OpenAKID: key.Key.AKID, OpenKey: key.Secret, GoodsTypeID: gt.ID}
	}
	// Exercise the signed endpoint directly, even when the client hides it.
	for _, tc := range []struct {
		cfg    config
		status int
	}{
		{issue(other.ID, nil), 404},
		{issue(user.ID, []string{"vps:read"}), 403},
	} {
		c, _ := (&coreServer{cfg: tc.cfg}).newClient()
		if err := c.openJSON(ctx, "GET", fmt.Sprintf("/api/v1/open/vps/%d/panel", id), map[string]string{"format": "json"}, nil, nil); err == nil || c.lastStatus != tc.status {
			t.Errorf("unauthorized panel status %d, want %d", c.lastStatus, tc.status)
		}
	}
	a := &automationServer{core: &coreServer{cfg: issue(user.ID, scopes)}}
	return a, func(mode string) {
		var err error
		switch mode {
		case "disabled":
			err = repo.UpdateInstanceAccessInfo(ctx, id, `{"upstream_panel_available":true,"capabilities":{"automation":{"disabled_features":["panel_login"]}}}`)
		case "unavailable":
			err = repo.UpdateInstanceAccessInfo(ctx, id, `{"capabilities":{"automation":{"add_features":["panel_login"]}}}`)
		case "locked":
			err = repo.UpdateInstanceStatus(ctx, id, domain.VPSStatusExpiredLocked, 10)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestProxyPanelAcrossSignedNodes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	calls := 0
	origin, change := panelNode(t, &panelProvider{FakeAutomationClient: &testutil.FakeAutomationClient{}, plugin: "mofang_openapi", panel: func(_ context.Context, id int64) (string, error) {
		calls++
		if id != 902 {
			t.Errorf("wrong origin host %d", id)
		}
		return panelAddress, nil
	}}, 52, "902", []string{"vps:read", "vps:panel"})
	proxy, _ := panelNode(t, &panelProvider{FakeAutomationClient: &testutil.FakeAutomationClient{}, plugin: "xiaohei_proxy", panel: func(ctx context.Context, id int64) (string, error) {
		res, err := origin.GetPanelURL(ctx, &p.GetPanelURLRequest{InstanceId: id})
		return res.GetUrl(), err
	}}, 37, "52", nil)
	ctx := t.Context()
	host, err := proxy.GetInstance(ctx, &p.GetInstanceRequest{InstanceId: 37})
	if err != nil || !host.GetInstance().GetUpstreamPanelAvailable() || calls != 0 {
		t.Fatal("missing panel capability or ticket issued during refresh", err)
	}
	req := &p.GetPanelURLRequest{InstanceId: 37, InstanceName: "different", PanelPassword: "never-forward"}
	res, err := proxy.GetPanelURL(ctx, req)
	if err != nil || res.GetUrl() != panelAddress || calls != 1 {
		t.Fatal("did not return one origin ticket", err)
	}
	for _, mode := range []string{"disabled", "unavailable", "locked"} {
		change(mode)
		fresh, err := origin.GetInstance(ctx, &p.GetInstanceRequest{InstanceId: 52})
		if err != nil || fresh.GetInstance().GetUpstreamPanelAvailable() {
			t.Error("unavailable origin still advertised a panel", mode, err)
		}
		if mode == "disabled" {
			vnc, err := origin.GetVNCURL(ctx, &p.GetVNCURLRequest{InstanceId: 52})
			if err != nil || vnc.GetUrl() != "https://vnc.local/host" {
				t.Error("panel restriction affected VNC", err)
			}
		}
		if _, err := proxy.GetPanelURL(ctx, req); err == nil || calls != 1 {
			t.Error("unexpected login", mode)
		}
	}
}

func TestProxyPanelProtocol(t *testing.T) {
	for _, mode := range []string{"json", "legacy", "wrong-id", "wrong-goods", "locked", "no-feature", "no-binding", "dry-run", "bad-url", "credentials", "http", "failure", "cycle"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			a := &automationServer{core: &coreServer{}}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-AKID") != "node" || r.Header.Get("X-API-Key") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || strings.Contains(r.URL.String(), "never-forward") {
					t.Error("unexpected credentials")
				}
				switch r.URL.Path {
				case "/api/v1/open/vps/42":
					id, gt, status, feature := 42, 8, "running", "panel_login"
					switch mode {
					case "wrong-id":
						id++
					case "wrong-goods":
						gt++
					case "locked":
						status = "locked"
					case "no-feature":
						feature = "vnc"
					}
					fmt.Fprintf(w, `{"id":%d,"goods_type_id":%d,"status":%q,"capabilities":{"automation":{"features":[%q]}}}`, id, gt, status, feature)
				case "/api/v1/open/vps/42/panel":
					calls++
					if r.URL.Query().Get("format") != "json" {
						t.Error("expected JSON request")
					}
					switch mode {
					case "legacy":
						w.Header().Set("Location", panelAddress)
						w.WriteHeader(http.StatusFound)
					case "bad-url":
						fmt.Fprint(w, `{"url":"javascript:alert(1)"}`)
					case "http":
						fmt.Fprint(w, `{"url":"http://example.test/login"}`)
					case "credentials":
						fmt.Fprint(w, `{"url":"https://user:pass@example.test/"}`)
					case "cycle":
						if calls == 1 {
							_, _ = a.GetPanelURL(r.Context(), &p.GetPanelURLRequest{InstanceId: 42})
						}
						w.WriteHeader(http.StatusBadGateway)
					case "failure":
						w.WriteHeader(http.StatusBadGateway)
						fmt.Fprint(w, `{"error":"ticket=single"}`)
					default:
						fmt.Fprintf(w, `{"url":%q}`, panelAddress)
					}
				default:
					t.Error("unexpected lookup or redirect", r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer srv.Close()
			a.core.cfg = config{BaseURL: srv.URL, OpenAKID: "node", OpenKey: "key", AdminAPIKey: "never-forward", GoodsTypeID: 8, Retry: 2, DryRun: mode == "dry-run"}
			req := &p.GetPanelURLRequest{InstanceId: 42, InstanceName: "reused", PanelPassword: "never-forward"}
			if mode == "no-binding" {
				req.InstanceId = 0
			}
			got, err := a.GetPanelURL(t.Context(), req)
			want := mode == "json" || mode == "legacy"
			if (err == nil) != want || want && got.GetUrl() != panelAddress || strings.Contains(fmt.Sprint(err), "ticket=") {
				t.Error("wrong result or exposed ticket")
			}
			issued := want || mode == "bad-url" || mode == "credentials" || mode == "http" || mode == "failure" || mode == "cycle"
			if issued && calls != 1 || !issued && calls != 0 {
				t.Error("unexpected ticket requests", calls)
			}
		})
	}
}
