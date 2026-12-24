package main

import (
	"fmt"
	"net/http"
	"testing"

	p "xiaoheiplay/plugin/v1"
)

func TestFinancePanelButton(t *testing.T) {
	for _, variant := range []string{"grouped", "flat", "vnc-only", "ambiguous", "other-id", "inactive", "unsafe-url", "userinfo", "external-action", "missing-id", "no-retry", "admin", "malformed", "vnc-as-panel"} {
		t.Run(variant, func(t *testing.T) {
			calls := 0
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/host/header":
					if r.URL.Query().Get("host_id") != "91" {
						t.Error("not using finance id")
					}
					id, state := 91, "Active"
					login := `{"type":"custom","function":"loginPanel","name":"登录控制面板"}`
					switch variant {
					case "other-id":
						id = 92
					case "inactive":
						state = "Suspended"
					case "vnc-only":
						login = `{"type":"default","func":"vnc","name":"VNC"}`
					case "external-action":
						login = `{"type":"custom","func":"destroy","name":"管理面板"}`
					case "malformed":
						login = `{"type":"custom","func":[],"function":[],"name":"登录面板"}`
					case "admin":
						login = `{"type":"custom","func":"adminLogin","name":"登录管理后台"}`
					case "vnc-as-panel":
						login = `{"type":"custom","func":"vnc","name":"管理面板"}`
					case "ambiguous":
						login += "," + login
					}
					buttons := `{"console":[` + login + `],"control":[{"type":"custom","func":"exitRescue","name":"退出救援系统"}]}`
					if variant == "flat" {
						buttons = `[{"name":"一键登录","type":"custom","func":"login"}]`
					}
					fmt.Fprintf(w, `{"status":200,"data":{"host_data":{"id":%d,"domain":"vm","domainstatus":"%s","dcimid":399},"module_button":%s}}`, id, state, buttons)
				case "/provision/button":
					calls++
					want := "loginPanel"
					if variant == "flat" {
						want = "login"
					}
					if r.Method != "POST" || r.PostFormValue("id") != "91" || r.PostFormValue("func") != want || len(r.PostForm) != 2 {
						t.Error("invalid panel request")
					}
					switch variant {
					case "unsafe-url":
						fmt.Fprint(w, `{"status":200,"url":"javascript:alert(1)"}`)
					case "userinfo":
						fmt.Fprint(w, `{"status":200,"url":"https://bad@panel.example.test/"}`)
					case "flat":
						fmt.Fprint(w, `{"status":200,"url":"https://panel.example.test/login?t=one"}`)
					case "no-retry":
						w.WriteHeader(504)
					default:
						fmt.Fprint(w, `{"status":200,"data":{"url":"https://panel.example.test/login?t=one"}}`)
					}
				case "/provision/default":
					if r.PostFormValue("func") != "status" {
						t.Error("VNC fallback")
					}
					fmt.Fprint(w, `{"status":200,"data":{"status":"on"}}`)
				default:
					t.Error("unexpected API", r.URL.Path)
				}
			})
			a.core.cfg.Retry = 2
			req := &p.GetPanelURLRequest{InstanceId: 91, InstanceName: "vm"}
			if variant == "missing-id" {
				req.InstanceId = 0
			}
			got, err := a.GetPanelURL(t.Context(), req)
			success := variant == "grouped" || variant == "flat"
			issued := success || variant == "unsafe-url" || variant == "userinfo" || variant == "no-retry"
			if (err == nil) != success || (success && got.GetUrl() != "https://panel.example.test/login?t=one") || (issued && calls != 1) || (!issued && calls != 0) {
				t.Fatal("unexpected panel result", err, calls)
			}
			if variant == "grouped" || variant == "vnc-only" {
				h, e := a.GetInstance(t.Context(), &p.GetInstanceRequest{InstanceId: 91})
				if e != nil || h.GetInstance().GetUpstreamPanelAvailable() != success {
					t.Error("incorrect advertised feature", e)
				}
			}
		})
	}
}
