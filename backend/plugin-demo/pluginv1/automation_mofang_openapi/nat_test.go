package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"xiaoheiplay/internal/app/shared"
)

const tableStart = `<table><thead><tr><th>名称</th><th>外部端口</th><th>内部端口</th><th>协议</th><th>管理</th></tr></thead><tbody>`
const natRow = `<tr><td>sample &amp; TCP</td><td>192.0.2.3:21022</td><td>22</td><td>tcp</td><td><button class="btn deleteNAT" data-id="88">删除</button></td></tr>`
const tableEnd = `</tbody></table>`

func TestFinanceNAT(t *testing.T) {
	adds, dels := 0, 0
	a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/host/header":
			fmt.Fprint(w, `{"status":200,"data":{"host_data":{"id":91,"type":"dcimcloud","domainstatus":"Active"},"module_client_area":[{"key":"nat_acl"}]}}`)
		case "/zjmf_api/provision/custom/content":
			if r.Method != "POST" || r.PostFormValue("key") != "nat_acl" || r.PostFormValue("now_jwt") != "fixture" || r.PostFormValue("id") != "91" || r.URL.RawQuery != "" {
				t.Error("bad NAT read")
			}
			json.NewEncoder(w).Encode(fields{"status": 200, "data": fields{"html": tableStart + natRow + tableEnd}})
		case "/provision/custom/91":
			if r.Method != "POST" {
				t.Error("bad action method")
			}
			switch r.PostFormValue("func") {
			case "addNatAcl":
				adds++
				if r.PostFormValue("select-protocol") != "1" || r.PostFormValue("ext_port") != "" || r.PostFormValue("int_port") != "22" || r.PostFormValue("name") != "test" {
					t.Error("bad NAT fields")
				}
			case "delNatAcl":
				dels++
				if r.PostFormValue("id") != "88" {
					t.Error("wrong NAT id")
				}
			default:
				t.Error("unknown action")
			}
			fmt.Fprint(w, `{"status":200}`)
		default:
			t.Error("unexpected path", r.URL.Path)
		}
	})
	a.core.cfg.Profile = "module_v1"
	c, _ := a.core.newClient()
	ctx := t.Context()
	if _, err := c.ListPortMappings(ctx, 91); err == nil {
		t.Fatal("unexpected NAT without opt-in")
	}
	a.core.cfg.EnableDCIMNAT = true
	c, _ = a.core.newClient()
	ports, e := c.ListPortMappings(ctx, 91)
	if e != nil || len(ports) != 1 || toInt64(ports[0]["id"]) != 88 || ports[0]["name"] != "sample & TCP" || ports[0]["sport"] != "21022" || toInt64(ports[0]["dport"]) != 22 {
		t.Fatalf("%v %v", ports, e)
	}
	req := shared.AutomationPortMappingCreate{HostID: 91, Name: "test", Dport: 22}
	if e = c.AddPortMapping(ctx, req); e != nil {
		t.Fatal(e)
	}
	req.Sport = "99999"
	if c.AddPortMapping(ctx, req) == nil || c.DeletePortMapping(ctx, 91, 99) == nil {
		t.Fatal("invalid mapping accepted")
	}
	if e = c.DeletePortMapping(ctx, 91, 88); e != nil || adds != 1 || dels != 1 {
		t.Fatal(e, adds, dels)
	}
}

func TestFinanceNATPageRejectsAmbiguity(t *testing.T) {
	for _, body := range []string{"<form>login</form>", tableStart + natRow + natRow + tableEnd, tableStart + "<tr><td>error</td></tr>" + tableEnd} {
		if _, e := parseNATPage(body); e == nil {
			t.Error("unverified NAT table accepted")
		}
	}
}

func TestFinanceNATConfig(t *testing.T) {
	for _, profile := range []string{"module", "module_v1", "dcim", ""} {
		cfg, err := parseConfigWithDefaults(fmt.Sprintf(`{"base_url":"https://example.test","account":"demo","api_password":"fixture","api_mode":"zjmf","zjmf_profile":%q,"enable_dcimcloud_nat":true}`, profile))
		enabled := profile == "module" || profile == "module_v1"
		if (err == nil) != enabled {
			t.Errorf("unexpected config for %q", profile)
		}
		if enabled {
			c, err := (&coreServer{cfg: cfg}).newClient()
			if err != nil || c == nil || !c.dcimNAT || c.http.Timeout != 30*time.Second {
				t.Error("missing NAT or timeout default", profile)
			}
		}
	}
	if _, err := parseConfigWithDefaults(`{"api_mode":"v1","zjmf_profile":"module","enable_dcimcloud_nat":true}`); err == nil {
		t.Fatal("v1 cannot use dcimcloud NAT")
	}
}
