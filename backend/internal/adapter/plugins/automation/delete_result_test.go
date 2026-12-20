package automation

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"xiaoheiplay/internal/domain"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestDestroyResult(t *testing.T) {
	const missing = "找不到对应的记录，请刷新后重试"
	trace := func(action string, httpStatus int, code int, msg string) error {
		return status.Error(codes.Unknown, fmt.Sprintf(`%s | http_trace={"action":%q,"response":{"status":%d,"body_json":{"code":%d,"msg":%q}}}`, msg, action, httpStatus, code, msg))
	}
	const destroy = "POST /index.php/api/cloud/delete"
	for _, tt := range []struct {
		name, plugin string
		resp         *pluginv1.OperationResult
		err          error
		missing      bool
	}{
		{"lightboat", "lightboat", nil, trace(destroy, 200, 0, missing), true},
		{"explicit host code", "other", &pluginv1.OperationResult{ErrorCode: "HOST_NOT_FOUND"}, nil, true},
		{"wrong provider", "other", nil, trace(destroy, 200, 0, missing), false},
		{"denied", "lightboat", nil, trace(destroy, 403, 0, missing), false},
		{"route missing", "lightboat", nil, trace(destroy, 404, 0, missing), false},
		{"non-host error", "lightboat", nil, trace(destroy, 200, 0, "接口密钥错误"), false},
		{"different code", "lightboat", nil, trace(destroy, 200, 403, missing), false},
		{"different action", "lightboat", nil, trace("POST /login", 200, 0, missing), false},
		{"no trace", "lightboat", nil, errors.New(missing), false},
		{"timeout", "lightboat", nil, status.Error(codes.DeadlineExceeded, "timeout"), false},
		{"missing plugin", "lightboat", &pluginv1.OperationResult{ErrorCode: "PLUGIN_INSTANCE_NOT_FOUND"}, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := destroyResult(tt.plugin, tt.resp, tt.err)
			if got == nil || errors.Is(got, domain.ErrUpstreamHostMissing) != tt.missing {
				t.Fatalf("unexpected result %v", got)
			}
		})
	}
	if err := destroyResult("lightboat", &pluginv1.OperationResult{Ok: true}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestAbsentHostDuringReadback(t *testing.T) {
	trace := func(action string, status int) error {
		return fmt.Errorf("automation error | http_trace={\"action\":%q,\"response\":{\"status\":%d,\"body_json\":{\"code\":0,\"msg\":\"找不到对应的记录，请刷新后重试\"}}}", action, status)
	}
	const path = "POST /index.php/api/cloud/hostinfo"
	if !confirmedMissingHost("lightboat", trace(path, 200), "/hostinfo") {
		t.Fatal("missing host not confirmed")
	}
	if confirmedMissingHost("other", trace(path, 200), "/hostinfo") || confirmedMissingHost("lightboat", trace(path, 404), "/hostinfo") || confirmedMissingHost("lightboat", trace(path, 200), "/delete") {
		t.Fatal("unrelated error treated as missing host")
	}
}
