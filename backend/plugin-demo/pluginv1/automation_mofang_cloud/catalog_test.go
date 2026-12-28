package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	p "xiaoheiplay/plugin/v1"
)

func TestLegacyCatalogCreate(t *testing.T) {
	const prefix = 10000000000
	created := 0
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/console/v1/login" {
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `"test-session"`)
			return
		}
		if r.Header.Get("access-token") != "test-session" {
			t.Error("missing session")
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/console/v1/areas":
			fmt.Fprint(w, `{"data":[{"id":4,"name":"A","status":1,"node_num":1},{"id":5,"name":"B","status":1,"node_num":0}]}`)
		case "/console/v1/image":
			fmt.Fprint(w, `{"data":[{"id":15,"name":"Debian","status":1},{"id":17,"name":"Ubuntu","status":1}]}`)
		case "/console/v1/clouds":
			if r.FormValue("area") != "4" || r.FormValue("os") != "15" || r.FormValue("client") != "31" {
				t.Error("wrong mapping")
			}
			created++
			w.WriteHeader(201)
			fmt.Fprint(w, `{"id":["93"]}`)
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer svc.Close()
	ctx := t.Context()
	s := &server{}
	init, err := s.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"api_mode":"legacy","catalog_namespace":1,"base_url":%q,"account":"test","secret":"test","client_id":31}`, svc.URL+"/console/")})
	if err != nil || !init.Ok {
		t.Fatal(init, err)
	}
	lines, err := s.ListLines(ctx, &p.Empty{})
	if err != nil || len(lines.Items) == 0 || lines.Items[0].Id != prefix+4 {
		t.Fatal(lines, err)
	}
	images, err := s.ListImages(ctx, &p.ListImagesRequest{LineId: prefix + 4})
	if err != nil || images.Items[0].Id != prefix+15 {
		t.Fatal(images, err)
	}
	for _, tc := range []struct {
		line, img int64
		name      string
		ok        bool
	}{
		{prefix + 4, prefix + 15, "Debian", true}, {4, prefix + 15, "Debian", true}, {prefix + 4, 15, "Debian", true}, {4, 15, "Debian", true},
		{2*prefix + 4, 15, "Debian", false}, {4, 2*prefix + 15, "Debian", false}, {4, 15, "Ubuntu", false}, {4, 15, "", false},
		{6, 15, "Debian", false}, {5, 15, "Debian", false}, {prefix, 15, "Debian", false}, {4, 99, "Debian", false},
	} {
		before := created
		out, err := s.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: tc.line, ImageId: tc.img, Os: tc.name, Password: "fixture"})
		if tc.ok && (err != nil || out.GetInstanceId() != 93 || created != before+1) || !tc.ok && (err == nil || created != before) {
			t.Errorf("%+v: response %v, err %v, writes %d", tc, out, err, created-before)
		}
	}
}

func TestNetworkSelection(t *testing.T) {
	for _, tc := range []struct {
		mode  string
		count int
	}{
		{"", 1}, {"auto", 0}, {"public", 2}, {"nat", 1},
	} {
		cfg := config{Network: tc.mode, IPCount: tc.count, IPGroup: 9}
		d := object{}
		if err := cfg.network(d, &p.CreateInstanceRequest{PortNum: 50, Name: "vm"}); err != nil {
			t.Fatal(err)
		}
		if tc.mode == "nat" {
			if d["network_type"] != "vpc" || d["ip_num"] != 0 || d["vpc"] != 0 || d["vpc_name"] == "" || d["nat_acl_limit"] != int32(50) || d["ip_group"] != nil {
				t.Fatalf("NAT %+v", d)
			}
		} else if d["ip_num"] != tc.count || d["ip_group"] != int64(9) || tc.mode != "public" && d["network_type"] != nil {
			t.Fatalf("compat %+v", d)
		}
	}
	for _, bad := range []string{`"api_mode":"dcims","server_group_id":4,"network_mode":"nat"`, `"api_mode":"legacy","client_id":1,"ip_num":0,"network_mode":"public"`, `"api_mode":"legacy","client_id":1,"catalog_namespace":10000`} {
		if _, e := parse(`{"base_url":"https://example.invalid","account":"user","secret":"test",` + bad + `}`); e == nil {
			t.Fatal(bad)
		}
	}
}

func TestAreaStorage(t *testing.T) {
	d := object{"area": []any{object{"id": 4, "store": []any{object{"node_id": 7, "store_id": 0}}}, object{"id": 5, "store": []any{object{"node_id": 8, "store_id": 0}}}}}
	img := object{"info": []any{object{"node_id": 7, "store_id": 0, "status": 1}, object{"node_id": 8, "store_id": 0, "status": 0}}}
	if !availableInArea(d, img, 4) || availableInArea(d, img, 5) || availableInArea(d, img, 1) || !availableInArea(object{}, img, 5) {
		t.Fatal("per-node local store availability lost")
	}
}
