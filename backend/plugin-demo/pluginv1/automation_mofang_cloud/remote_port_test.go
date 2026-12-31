package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	p "xiaoheiplay/plugin/v1"
)

func TestRemotePortFollowsTargetImage(t *testing.T) {
	for _, tc := range []struct {
		name            string
		cfg, current    int
		target          int64
		create, rebuild string
	}{
		{"linux to windows (group)", 22, 22, 76, "3389", "3389"},
		{"windows to linux", 3389, 3389, 75, "22", "22"},
		{"custom configuration", 2222, 22, 76, "2222", "2222"},
		{"custom on host", 22, 4022, 76, "3389", "4022"},
		{"name without group", 22, 22, 77, "3389", "3389"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "POST /v1/login":
					fmt.Fprint(w, `"session"`)
				case "GET /v1/image":
					fmt.Fprint(w, `{"data":[{"id":76,"name":"Server 2012 R2","image_group_id":1,"status":1},{"id":75,"name":"Debian","image_group_id":4,"status":1},{"id":77,"name":"Windows11-cn","status":1}]}`)
				case "GET /v1/clouds/233":
					fmt.Fprintf(w, `{"id":233,"port":%d,"network_type":"vpc"}`, tc.current)
				case "POST /v1/clouds":
					if got := r.FormValue("port"); got != tc.create {
						t.Errorf("create port %s, want %s", got, tc.create)
					}
					fmt.Fprint(w, `{"id":[233]}`)
				case "PUT /v1/clouds/233/reinstall":
					if got := r.FormValue("port"); got != tc.rebuild {
						t.Errorf("rebuild port %s, want %s", got, tc.rebuild)
					}
					if r.FormValue("os") != fmt.Sprint(tc.target) {
						t.Error("wrong image")
					}
					fmt.Fprint(w, `{"status":200}`)
				default:
					t.Error("unexpected operation", r.Method, r.URL.Path)
					w.WriteHeader(400)
				}
			}))
			defer svc.Close()
			s := &server{}
			s.active.Store(&client{cfg: config{BaseURL: svc.URL, Mode: "legacy", ClientID: 31, Network: "nat", Namespace: 1, Port: tc.cfg}, http: svc.Client()})
			const base = 10000000000
			_, e := s.CreateInstance(t.Context(), &p.CreateInstanceRequest{LineId: base + 4, ImageId: base + tc.target, Os: "untrusted", Name: "fixture", Password: "fixture", PortNum: 1})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.Rebuild(t.Context(), &p.RebuildRequest{InstanceId: 233, ImageId: base + tc.target}); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestReadNATLoginAfterReinstall(t *testing.T) {
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/login":
			fmt.Fprint(w, `"fixture"`)
		case "GET /v1/clouds/233/nat_acl":
			fmt.Fprint(w, `{"nat_host_ip":"192.0.2.3","data":[{"id":1,"int_port":22,"ext_port":30022,"protocol":1},{"id":2,"int_port":3389,"ext_port":33388,"protocol":2},{"id":3,"int_port":3389,"ext_port":33389,"protocol":3},{"id":4,"int_port":2022,"ext_port":32022,"protocol":1}]}`)
		default:
			t.Error("unexpected request")
			w.WriteHeader(400)
		}
	}))
	defer svc.Close()
	c := &client{cfg: config{BaseURL: svc.URL, Mode: "legacy", Port: 22}, http: svc.Client()}
	for _, tc := range []struct {
		os       string
		reported int
		external string
	}{
		{"Windows-2012R2", 22, "33389"}, {"Windows", 0, "33389"}, {"Debian", 3389, "30022"}, {"Windows", 2022, "32022"}, {"", 3389, "33389"},
	} {
		info := &p.AutomationInstance{Id: 233}
		c.legacyDetails(t.Context(), object{"network_type": "vpc", "operate_system": tc.os, "port": tc.reported}, info, nil)
		if info.RemoteIp != "192.0.2.3:"+tc.external {
			t.Errorf("OS %q port %d: got %s, want %s", tc.os, tc.reported, info.RemoteIp, tc.external)
		}
	}
}
