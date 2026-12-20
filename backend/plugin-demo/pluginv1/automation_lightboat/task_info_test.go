package main

import (
	"context"
	"fmt"
	"google.golang.org/grpc/metadata"
	"net/http"
	"net/http/httptest"
	"testing"
	v1 "xiaoheiplay/plugin/v1"
)

func TestCloudTaskLookup(t *testing.T) {
	state := "running"
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("apikey") != "unit-key" || r.Method != "POST" || r.FormValue("request_id") != "xh-17" {
			t.Error("wrong auth or request ID")
		}
		switch r.URL.Path {
		case "/index.php/api/cloud/start":
			fmt.Fprint(w, `{"code":1,"data":{"task_id":7,"state":"pending"}}`)
		case "/index.php/api/cloud/task_info":
			if r.FormValue("host_id") != "52" {
				t.Error("host ID missing")
			}
			result := "null"
			if state == "failed" {
				result = `{"success":false}`
			}
			fmt.Fprintf(w, `{"code":1,"data":{"task_id":7,"host_id":52,"state":%q,"action":"start","failure_reason":"资源不足","result":%s,"actual_config":{"memory_mb":1024,"cpu":1,"bandwidth":0}}}`, state, result)
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer server.Close()
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("xh-request-id", "xh-17"))
	a := automationServer{core: &coreServer{cfg: config{BaseURL: server.URL, APIKey: "unit-key"}}}
	if res, e := a.Start(ctx, &v1.StartRequest{InstanceId: 52}); e != nil || res.TaskId != "7" {
		t.Fatal(e)
	}
	q := &v1.QueryTaskRequest{InstanceId: 52, RequestId: "xh-17"}
	if res, e := a.QueryTask(ctx, q); e != nil || res.TaskStatus != "running" || res.TaskId != "7" {
		t.Fatal(res, e)
	}
	state = "failed"
	q.TaskId = "7"
	if res, e := a.QueryTask(ctx, q); e != nil || res.TaskStatus != "failed" || res.FailureReason != "资源不足" || res.HostId != 52 {
		t.Fatal(res, e)
	}
	q.TaskId = "8"
	if _, e := a.QueryTask(ctx, q); e == nil {
		t.Fatal("mismatched ID accepted")
	}
	if calls != 4 {
		t.Fatal(calls)
	}
}
