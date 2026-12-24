package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	p "xiaoheiplay/plugin/v1"
)

func TestDCIMS(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Dcims-X-Appid") != "ac" || len(r.Header.Get("Dcims-X-Sign")) != 64 {
			t.Error("headers")
		}
		b, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/api/v1/server/auto_assign":
			if !strings.Contains(string(b), `"server_group_id":8`) {
				t.Error(string(b))
			}
			fmt.Fprint(w, `{"status":200,"data":{"id":100}}`)
		case "/api/v1/server/100/reinstall":
			if !strings.Contains(string(b), `"mirror_os_id":14`) {
				t.Error("image")
			}
			fmt.Fprint(w, `{"status":200}`)
		case "/api/v1/server/100":
			if r.URL.Query().Get("id") != "100" {
				t.Error("id")
			}
			fmt.Fprint(w, `{"code":200,"data":{"id":100,"primary_ip":"192.0.2.6","status":3,"memory":1024}}`)
		case "/api/v1/server/100/power_status":
			fmt.Fprint(w, `{"status":200,"data":{"power_status":"on"}}`)
		case "/api/v1/server/100/power_off":
			fmt.Fprint(w, `{"status":400}`)
		case "/api/v1/mirror_os/enable":
			fmt.Fprint(w, `{"status":200,"data":{"os":[{"id":14,"name":"Debian"}]}}`)
		default:
			t.Errorf("unexpected route %s", r.URL)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	a := &server{}
	ctx := context.Background()
	init, _ := a.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":"dcims","account":"ac","secret":"abc&~","server_group_id":8}`, srv.URL)})
	if !init.Ok {
		t.Fatal(init)
	}
	res, err := a.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: 8, ImageId: 14, Password: "demo"})
	if err != nil || res.InstanceId != 100 {
		t.Fatal(res, err)
	}
	got, err := a.GetInstance(ctx, &p.GetInstanceRequest{InstanceId: 100})
	if err != nil || got.Instance.State != 2 || got.Instance.MemoryGb != 1 {
		t.Fatal(got, err)
	}
	if _, err = a.Shutdown(ctx, &p.ShutdownRequest{InstanceId: 100}); err == nil {
		t.Fatal("accepted rejection")
	}
	data, err := a.ListImages(ctx, &p.ListImagesRequest{LineId: 8})
	if err != nil || len(data.Items) != 1 || data.Items[0].Id != 14 {
		t.Fatal(data, err)
	}
}
func TestLegacy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/login" && r.FormValue("password") == "test+123" {
			fmt.Fprint(w, `"token"`)
			return
		}
		if r.Header.Get("access-token") != "token" {
			t.Error("access token")
		}
		switch r.URL.Path {
		case "/v1/image":
			fmt.Fprint(w, `{"data":[{"id":44,"name":"Debian","status":1}]}`)
		case "/v1/clouds":
			if r.FormValue("memory") != "2048" || r.FormValue("os") != "44" || r.FormValue("client") != "31" {
				t.Error("form")
			}
			fmt.Fprint(w, `{"status":"success","data":{"id":19}}`)
		case "/v1/clouds/19":
			if r.Method != "DELETE" {
				t.Error("method")
			}
			w.WriteHeader(204)
		default:
			t.Error(r.URL)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	a := &server{}
	ctx := context.Background()
	a.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":"legacy","account":"ac","secret":"test+123","client_id":31}`, srv.URL)})
	res, err := a.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: 9, ImageId: 44, MemoryGb: 2, Password: "pwd"})
	if err != nil || res.InstanceId != 19 {
		t.Fatal(res, err)
	}
	if _, err = a.Destroy(ctx, &p.DestroyRequest{InstanceId: 19}); err != nil {
		t.Fatal(err)
	}
}

func TestDCIMSSignature(t *testing.T) {
	signed := signature([]byte(`{"id":"100"}`), "abc&~", "0001020304050607", "1762000000")
	if signed != "3449c43e910b1fdbb4be24d6c8c6ea9680ef12327245e09f146e3f63c9f2ccb0" {
		t.Fatal("unexpected DCIMS signature")
	}
}

func TestResizeBothDirectionsAndPartialFailure(t *testing.T) {
	for _, mode := range []string{"dcims", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			calls := []string{}
			var mu sync.Mutex
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				switch {
				case r.URL.Path == "/v1/login":
					fmt.Fprint(w, `{"token":"fixture"}`)
				case r.Method == "GET":
					fmt.Fprint(w, `{"status":200,"data":{"power_status":"on","id":42,"in_bw":5,"out_bw":20,"memory":2048,"cpu":2}}`)
				case r.Method == "PUT":
					calls = append(calls, r.URL.Path)
					if len(calls) == 1 {
						fmt.Fprint(w, `{"status":200}`)
						return
					}
					w.WriteHeader(http.StatusGatewayTimeout)
				default:
					t.Error("unexpected operation")
				}
			}))
			defer srv.Close()
			s := &server{}
			ctx := t.Context()
			s.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":%q,"account":"agent","secret":"fixture","server_group_id":8,"client_id":31}`, srv.URL, mode)})
			bw := int32(20)
			_, err := s.ElasticUpdate(ctx, &p.ElasticUpdateRequest{InstanceId: 42, BandwidthMbps: &bw})
			mu.Lock()
			defer mu.Unlock()
			if err == nil || !strings.Contains(err.Error(), "结果未知") || len(calls) != 2 {
				t.Fatal(calls, err)
			}
		})
	}
}
