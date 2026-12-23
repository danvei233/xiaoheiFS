//go:build host_integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"google.golang.org/grpc/metadata"
	"xiaoheiplay/internal/app/userapikey"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestProxyOrderCorrelation(t *testing.T) {
	var submitted int
	var ready bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-AKID") != "ak" {
			t.Error("not signed")
		}
		switch r.URL.Path {
		case "/api/v1/open/catalog":
			fmt.Fprint(w, `{"plan_groups":[{"id":8,"line_id":3,"goods_type_id":5,"active":true,"visible":true}],"packages":[{"id":70,"plan_group_id":8,"integration_package_id":11,"active":true,"visible":true,"cores":1,"memory_gb":1,"disk_gb":10,"bandwidth_mbps":1,"capacity_remaining":1},{"id":71,"plan_group_id":8,"integration_package_id":12,"active":true,"visible":true,"cores":1,"memory_gb":1,"disk_gb":10,"bandwidth_mbps":1,"capacity_remaining":1}],"billing_cycles":[{"id":99,"months":3,"active":true}]}`)
		case "/api/v1/open/system-images":
			fmt.Fprint(w, `{"items":[{"id":7,"image_id":81,"enabled":true,"name":"Debian"}]}`)
		case "/api/v1/open/orders/instant/create":
			submitted++
			var v struct {
				Items []struct {
					Package int            `json:"package_id"`
					System  int            `json:"system_id"`
					Spec    map[string]int `json:"spec"`
				} `json:"items"`
			}
			if json.NewDecoder(r.Body).Decode(&v) != nil || len(v.Items) != 1 || v.Items[0].Package != 71 || v.Items[0].System != 7 || v.Items[0].Spec["billing_cycle_id"] != 99 || r.Header.Get("Idempotency-Key") != "request-12" {
				t.Error("incorrect order", v)
			}
			fmt.Fprint(w, `{"order":{"id":321},"items":[{"id":777,"package_id":71,"system_id":7}]}`)
		case "/api/v1/open/orders/321":
			fmt.Fprint(w, `{"order":{"id":321,"status":"active"},"items":[{"id":777}]}`)
		case "/api/v1/open/vps":
			if ready {
				fmt.Fprint(w, `{"items":[{"id":95,"goods_type_id":5,"order_item_id":888,"package_id":71,"system_id":7},{"id":94,"goods_type_id":5,"order_item_id":777,"package_id":71,"system_id":7}]}`)
			} else {
				fmt.Fprint(w, `{"items":[{"id":95,"goods_type_id":5,"order_item_id":888,"package_id":71,"system_id":7}]}`)
			}
		default:
			t.Errorf("unexpected %s", r.URL)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	a := automationServer{core: &coreServer{cfg: config{BaseURL: srv.URL, OpenAKID: "ak", OpenKey: "key", GoodsTypeID: 5}}}
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("xh-request-id", "request-12"))
	got, err := a.CreateInstance(ctx, &pluginv1.CreateInstanceRequest{LineId: 3, PackageId: 12, ImageId: 81, Cpu: 1, MemoryGb: 1, DiskGb: 10, BandwidthMbps: 1, ExpireAtUnix: time.Now().AddDate(0, 3, 0).Unix()})
	if err != nil || got.InstanceId != 0 || got.TaskId == "" {
		t.Fatal(got, err)
	}
	ready = true
	res, err := a.QueryTask(ctx, &pluginv1.QueryTaskRequest{TaskId: got.TaskId})
	if err != nil || res.HostId != 94 || res.TaskStatus != "succeeded" || submitted != 1 {
		t.Fatal(res, err, submitted)
	}
}
func TestCanonical(t *testing.T) {
	b := []byte("test")
	if buildCanonical("GET", "/a", "k=v", "t", "n", b) != userapikey.BuildCanonical("GET", "/a", "k=v", "t", "n", b) {
		t.Fatal("signature mismatch")
	}
}
