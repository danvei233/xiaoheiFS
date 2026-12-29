package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	p "xiaoheiplay/plugin/v1"
)

func TestLegacyVPC(t *testing.T) {
	ctx := t.Context()
	added, removed := 0, 0
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /entry/v1/login":
			w.WriteHeader(201)
			fmt.Fprint(w, `"fixture"`)
		case "GET /entry/v1/clouds/41":
			fmt.Fprint(w, `{"id":41,"memory":1,"cpu":1,"port":22,"network_type":"vpc","network":[{"in_bw":2,"out_bw":2}],"disk":[{"type":"system","size":15}]}`)
		case "GET /entry/v1/clouds/41/status":
			fmt.Fprint(w, `{"status":"on"}`)
		case "GET /entry/v1/clouds/41/nat_acl":
			fmt.Fprint(w, `{"nat_host_ip":"192.0.2.1","data":[{"id":11,"ext_port":4567,"int_port":22,"protocol":1}]}`)
		case "POST /entry/v1/clouds/41/nat_acl":
			added++
			if r.FormValue("int_port") != "2022" || r.FormValue("protocol") != "1" {
				t.Error("incorrect rule")
			}
			w.WriteHeader(201)
		case "DELETE /entry/v1/nat_acl/11":
			removed++
			w.WriteHeader(204)
		case "POST /entry/v1/clouds/41/vnc":
			fmt.Fprint(w, `{"path":"test","vnc_url":true,"token":"demo","password":"a&b","vnc_pass":"p","ip":"192.0.2.1"}`)
		case "POST /entry/v1/clouds/41/reboot":
			w.WriteHeader(202)
			fmt.Fprint(w, `{"taskid":13}`)
		case "POST /entry/v1/clouds/41/on":
			w.WriteHeader(202)
			fmt.Fprint(w, `{"error":"denied","taskid":14}`)
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer h.Close()
	s := &server{}
	s.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":"legacy","account":"test","secret":"test","client_id":6,"network_mode":"nat"}`, h.URL+"/entry")})
	r, e := s.GetInstance(ctx, &p.GetInstanceRequest{InstanceId: 41})
	if e != nil {
		t.Fatal(e)
	}
	v := r.Instance
	if v.RemoteIp != "192.0.2.1:4567" || v.MemoryGb != 1 || v.BandwidthMbps != 2 || v.DiskGb != 15 || v.State != 2 {
		t.Fatal(v)
	}
	if _, e = s.Reboot(ctx, &p.RebootRequest{InstanceId: 41}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Start(ctx, &p.StartRequest{InstanceId: 41}); e == nil {
		t.Fatal("error accepted")
	}
	link, e := s.GetVNCURL(ctx, &p.GetVNCURLRequest{InstanceId: 41})
	if e != nil || !strings.HasPrefix(link.GetUrl(), h.URL+"/entry/v1/novnc?") || !strings.Contains(link.GetUrl(), "host_token=a%26b") {
		t.Fatal("invalid console link")
	}
	if _, e = s.AddPortMapping(ctx, &p.AddPortMappingRequest{InstanceId: 41, Dport: 2022, Name: "QA"}); e != nil || added != 1 {
		t.Fatal(e)
	}
	if _, e = s.DeletePortMapping(ctx, &p.DeletePortMappingRequest{InstanceId: 41, MappingId: 12}); e == nil || removed != 0 {
		t.Fatal("foreign rule")
	}
	if _, e = s.DeletePortMapping(ctx, &p.DeletePortMappingRequest{InstanceId: 41, MappingId: 11}); e != nil || removed != 1 {
		t.Fatal(e)
	}
}

func TestLegacyEmptyResizeResponse(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/login" {
			fmt.Fprint(w, `"session"`)
			return
		}
		w.WriteHeader(200)
	}))
	defer h.Close()
	c := client{cfg: config{Mode: "legacy", BaseURL: h.URL}, http: h.Client()}
	for _, v := range []struct {
		method, path string
		ok           bool
	}{
		{"PUT", "/clouds/42", true}, {"PUT", "/clouds/42/bw", true}, {"POST", "/clouds", false}, {"PUT", "/clouds/42/password", false}, {"GET", "/clouds/42", false},
	} {
		if _, err := c.request(t.Context(), v.method, v.path, nil); (err == nil) != v.ok {
			t.Error(v, err)
		}
	}
}

func TestMappingProtocols(t *testing.T) {
	var posted []string
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/login":
			fmt.Fprint(w, `"session"`)
		case "GET /v1/clouds/41/nat_acl":
			fmt.Fprint(w, `{"nat_host_ip":"192.0.2.1","data":[{"id":1,"name":"dns","int_port":22,"ext_port":41001,"protocol":2},{"id":2,"name":"service","int_port":22,"ext_port":41002,"protocol":"3"},{"id":3,"name":"web","int_port":80,"ext_port":41003,"protocol":1}]}`)
		case "POST /v1/clouds/41/nat_acl":
			posted = append(posted, r.FormValue("protocol"))
			w.WriteHeader(201)
		default:
			t.Errorf("unexpected %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer h.Close()
	s := &server{}
	ctx := t.Context()
	if _, err := s.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":"legacy","account":"qa","secret":"test","network_mode":"nat","client_id":6}`, h.URL)}); err != nil {
		t.Fatal(err)
	}
	manifest, _ := s.GetManifest(ctx, &p.Empty{})
	if strings.Join(manifest.GetAutomation().GetPortMappingProtocols(), ",") != "tcp,udp,tcp+udp" {
		t.Fatal("missing declaration")
	}
	for _, proto := range []string{"", "tcp", "udp", "tcp+udp", "sctp"} {
		_, err := s.AddPortMapping(ctx, &p.AddPortMappingRequest{InstanceId: 41, Dport: 22, Protocol: proto})
		if (err != nil) != (proto == "sctp") {
			t.Errorf("%q: %v", proto, err)
		}
	}
	if strings.Join(posted, ",") != "1,1,2,3" {
		t.Fatal(posted)
	}
	rules, err := s.ListPortMappings(ctx, &p.ListPortMappingsRequest{InstanceId: 41})
	if err != nil || len(rules.Items) != 3 {
		t.Fatal(err)
	}
	for i, v := range []string{"udp", "tcp+udp", "tcp"} {
		if rules.Items[i].Protocol != v {
			t.Fatal(rules)
		}
	}
	if rules.Items[0].Name != "dns" {
		t.Fatal("UDP must not change the name")
	}
}
