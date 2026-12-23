package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	shared "xiaoheiplay/internal/app/shared"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestFinanceCartLifecycle(t *testing.T) {
	logins, charges, settles := 0, 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/v2/zjmf")
		if path == "/zjmf_api_login" {
			logins++
			if r.FormValue("password") != "a+b&1" || r.FormValue("username") != "agent" {
				t.Error("bad login")
			}
			fmt.Fprintf(w, `{"status":200,"jwt":"token%d"}`, logins)
			return
		}
		if r.Header.Get("Authorization") == "Bearer token1" {
			fmt.Fprint(w, `{"status":405}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer token2" {
			t.Error("wrong JWT")
		}
		switch path {
		case "/cart/all":
			fmt.Fprint(w, `{"status":200,"data":{"products":[{"id":1,"name":"VPS","products":[{"id":2,"name":"US","products":[{"id":81,"name":"KVM"}]},{"id":3,"name":"EU","products":[{"id":82,"name":"KVM"}]}]},{"id":91,"name":"Flat"},{"id":5,"name":"Empty","products":[]}]}}`)
		case "/cart/get_product_config":
			if r.URL.Query().Get("pid") != "81" {
				t.Error("pid")
			}
			fmt.Fprint(w, `{"status":200,"data":{"products":{"id":81,"name":"KVM","stock_control":1,"qty":4,"cpu":2},"product_pricings":[{"monthly":"10.50"}],"config_groups":[{"options":[{"id":21,"option_type":5,"sub":[{"id":72,"option_name":"debian|Debian 12"}]},{"id":22,"option_type":5,"sub":[{"id":74,"option_name":"Windows"},{"id":75,"hidden":1,"option_name":"Retired"}]}]}]}}`)
		case "/user_info":
			fmt.Fprint(w, `{"status":200,"data":{"currency":{"id":1}}}`)
		case "/cart/clear":
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: "xyz", Path: "/"})
			fmt.Fprint(w, `{"status":200}`)
		case "/cart/add_to_shop":
			if r.FormValue("configoption[21]") != "72" || r.FormValue("configoption[22]") != "" || r.FormValue("pid") != "81" || r.FormValue("os[id]") != "72" || r.FormValue("password") != "s&!" {
				t.Error("incorrect fields")
			}
			fmt.Fprint(w, `{"status":200,"data":{"i":4}}`)
		case "/cart/settle":
			settles++
			_, err := r.Cookie("sid")
			if err != nil || r.FormValue("pos[0]") != "4" || r.FormValue("cart_data[pid]") != "81" {
				t.Error("bad cart session")
			}
			fmt.Fprint(w, `{"status":200,"data":{"invoiceid":33}}`)
		case "/apply_credit":
			charges++
			if r.FormValue("invoiceid") != "33" || r.FormValue("use_credit") != "1" {
				t.Error("wrong invoice")
			}
			fmt.Fprint(w, `{"status":1001,"data":{"hostid":[121]}}`)
		case "/host/header":
			if r.URL.Query().Get("host_id") != "121" {
				t.Error("id")
			}
			fmt.Fprint(w, `{"status":200,"data":{"host_data":{"id":121,"domain":"vm","domainstatus":"Active","dedicatedip":"192.0.2.1","nextduedate":1893456000}}}`)
		case "/dcim/refresh_power_status":
			if r.Method != "POST" || r.FormValue("id") != "121" {
				t.Error("wrong power status request")
			}
			fmt.Fprint(w, `{"status":200,"data":{"status":"off"}}`)
		case "/dcim/novnc":
			fmt.Fprint(w, `{"status":200,"data":{"url":"https://vnc.example/vm121"}}`)
		case "/dcim/on", "/dcim/off", "/dcim/reboot", "/dcim/reinstall", "/dcim/crack_pass", "/host/cancel":
			if r.FormValue("id") != "121" {
				t.Error("host")
			}
			fmt.Fprint(w, `{"status":200}`)
		case "/host/renew":
			if r.FormValue("hostid") != "121" || r.FormValue("billingcycles") != "monthly" {
				t.Error("renew")
			}
			fmt.Fprint(w, `{"status":1001,"data":{"invoiceid":42}}`)
		default:
			t.Errorf("unexpected %s", path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	cfg, err := parseConfigWithDefaults(fmt.Sprintf(`{"base_url":"%s/api/v2/zjmf","api_mode":"zjmf","enable_create_host":true,"account":"agent","api_password":"a+b&1"}`, srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	core := &coreServer{cfg: cfg}
	c, err := core.newClient()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	lines, err := c.ListLines(ctx)
	if err != nil || len(lines) != 3 || lines[0].ID != 81 || lines[0].AreaID != 2 || lines[1].ID != 82 || lines[2].ID != 91 {
		t.Fatal(lines, err)
	}
	areas, err := c.ListAreas(ctx)
	if err != nil || len(areas) != 3 || areas[0].Name != "VPS / US" || areas[1].Name != "VPS / EU" {
		t.Fatal(areas, err)
	}
	pk, err := c.ListProducts(ctx, 81)
	if err != nil || len(pk) != 1 || pk[0].Price != 1050 || pk[0].CapacityRemaining != 4 {
		t.Fatal(pk, err)
	}
	imgs, err := c.ListImages(ctx, 81)
	if err != nil || len(imgs) != 2 || imgs[0].ImageID != 72 || imgs[1].ImageID != 74 {
		t.Fatal(imgs, err)
	}
	c, _ = core.newClient()
	host, err := c.CreateHost(ctx, shared.AutomationCreateHostRequest{LineID: 81, PackageID: 81, ImageID: 72, SysPwd: "s&!", CPU: 2, ExpireTime: time.Now().AddDate(0, 1, 0)})
	if err != nil || host.HostID != 121 {
		t.Fatal(host, err)
	}
	h, err := c.GetHostInfo(ctx, 121)
	if err != nil || h.State != 3 || h.RemoteIP != "192.0.2.1" {
		t.Fatal(h, err)
	}
	if link, e := c.GetVNCURL(ctx, 121); e != nil || link != "https://vnc.example/vm121" {
		t.Fatal(link, e)
	}
	for _, e := range []error{c.StartHost(ctx, 121), c.ShutdownHost(ctx, 121), c.ResetOS(ctx, 121, 72, "test"), c.ResetOSPassword(ctx, 121, "test"), c.RebootHost(ctx, 121), c.RenewHost(ctx, 121, time.Unix(1893456000, 0).AddDate(0, 1, 0)), c.DeleteHost(ctx, 121)} {
		if e != nil {
			t.Fatal(e)
		}
	}
	if logins != 2 || settles != 1 || charges != 1 {
		t.Fatal(logins, settles, charges)
	}
}
func TestFinanceNoAmbiguousBinding(t *testing.T) {
	for _, s := range []string{`{"hostid":[1,2]}`, `{"invoiceid":87}`, `{"id":999}`} {
		var m map[string]any
		_ = json.Unmarshal([]byte(s), &m)
		if financeHostID(m) != 0 {
			t.Fatal(s)
		}
	}
}

func TestPendingInvoiceAndAmbiguousPayment(t *testing.T) {
	var charges int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/zjmf_api_login":
			fmt.Fprint(w, `{"status":200,"jwt":"x"}`)
		case "/host/list":
			fmt.Fprint(w, `{"status":200,"data":{"list":[{"id":55,"invoiceid":17},{"id":52,"invoice_id":16}]}}`)
		case "/apply_credit":
			charges++
			if charges == 1 {
				fmt.Fprint(w, `{"status":1001,"data":{"hostid":[1,2]}}`)
			} else {
				fmt.Fprint(w, `{"status":200,"data":{"invoiceid":17}}`)
			}
		default:
			t.Error("unexpected request", r.URL)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	core := &coreServer{cfg: config{Mode: "zjmf", BaseURL: srv.URL, Account: "agent", APIPassword: "x"}}
	a := automationServer{core: core}
	ctx := context.Background()
	r, e := a.QueryTask(ctx, &pluginv1.QueryTaskRequest{TaskId: "zjmf-invoice:16"})
	if e != nil || r.HostId != 52 || r.TaskStatus != "succeeded" {
		t.Fatal(r, e)
	}
	r, e = a.QueryTask(ctx, &pluginv1.QueryTaskRequest{TaskId: "zjmf-invoice:19"})
	if e != nil || r.HostId != 0 || r.TaskStatus != "pending" {
		t.Fatal(r, e)
	}
	c, _ := core.newClient()
	for i := 0; i < 2; i++ {
		if _, err := c.pay(ctx, fields{"status": 200, "data": fields{"invoiceid": 17, "hostid": 55}}, false); err == nil {
			t.Fatal("unconfirmed payment accepted")
		}
	}
	if charges != 2 {
		t.Fatal(charges)
	}
}
func TestConfigChangeRequiresCompleteMapping(t *testing.T) {
	h := shared.AutomationHostInfo{CPU: 1, MemoryGB: 2, DiskGB: 40, Bandwidth: 10}
	cpu, mem := 2, 4
	req := shared.AutomationElasticUpdateRequest{CPU: &cpu, MemoryGB: &mem}
	c := Client{configOptionTmpl: fields{"11": "{{cpu}}"}}
	if _, e := c.resizeOptions(req, h); e == nil {
		t.Fatal("partial config accepted")
	}
	c.configOptionTmpl = fields{"11": "{{cpu}}", "13": "{{memory_gb}}"}
	opts, e := c.resizeOptions(req, h)
	if e != nil || toInt64(opts["11"]) != 2 || toInt64(opts["13"]) != 4 {
		t.Fatal(opts, e)
	}
}

func TestCheckoutDefaults(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		enabled bool
	}{
		{`{}`, true},
		{`{"api_mode":"v1","enable_create_host":false}`, false},
		{`{"api_mode":"zjmf"}`, false},
		{`{"api_mode":"zjmf","enable_create_host":true}`, true},
	} {
		cfg, err := parseConfigWithDefaults(tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		cfg.BaseURL, cfg.Account, cfg.APIPassword = "https://example.invalid", "test", "test"
		c, err := (&coreServer{cfg: cfg}).newClient()
		if err != nil || c.enableCreateHost != tc.enabled {
			t.Errorf("unexpected purchase default for %s: %v", tc.raw, err)
		}
	}
}

func TestDetailFallbackAndIdentity(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch r.URL.Path {
		case "/api/product/prodetail":
			if r.URL.Query().Get("pids[0]") == "81" {
				http.NotFound(w, r)
				return
			}
			fmt.Fprint(w, `{"status":200,"data":{"detail":{"82":{"id":999}}}}`)
		case "/cart/get_product_config":
			if r.URL.Query().Get("pid") != "81" {
				t.Error("wrong product")
			}
			fmt.Fprint(w, `{"status":200,"data":{"products":{"id":81}}}`)
		default:
			t.Error("unexpected request", r.URL.Path)
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "test", "test", 0, "", "", "", nil, nil, nil, true, true, time.Second)
	c.finance = true
	c.profile = "module"
	c.session.token = "fixture"
	if _, e := c.financeConfig(t.Context(), 81); e != nil {
		t.Fatal(e)
	}
	if _, e := c.financeConfig(t.Context(), 82); e == nil {
		t.Fatal("wrong product accepted")
	}
	if calls != 3 {
		t.Fatal("unexpected fallback", calls)
	}
}

func TestAmbiguousWritesNeverReplay(t *testing.T) {
	for _, status := range []int{401, 405, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			calls := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path == "/zjmf_api_login" {
					fmt.Fprint(w, `{"status":200,"jwt":"new"}`)
					return
				}
				if r.URL.Path != "/apply_credit" {
					t.Error("switched payment path")
				}
				fmt.Fprintf(w, `{"status":%d}`, status)
			}))
			defer srv.Close()
			c := NewClient(srv.URL, "test", "test", 0, "", "", "", nil, nil, nil, true, true, time.Second)
			c.finance = true
			c.session.token = "test"
			if _, e := c.pay(t.Context(), fields{"data": fields{"invoiceid": 123}}, false); e == nil || calls != 1 {
				t.Fatal("unconfirmed debit replayed or accepted", calls, e)
			}
		})
	}
}
