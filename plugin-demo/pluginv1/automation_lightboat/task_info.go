package main

import (
	"context"
	"encoding/json"
	"google.golang.org/grpc/metadata"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"xiaoheiplay/internal/domain"
	pluginv1 "xiaoheiplay/plugin/v1"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

// The metadata extension is optional. Older gRPC plugins ignore it.
func mutationRequestID(ctx context.Context, endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil {
		return ""
	}
	switch path.Base(u.Path) {
	case "create_host", "elastic_update", "reset_os", "start", "shutdown", "reboot", "lock", "unlock", "delete", "snapshot_add", "snapshot_restore", "snapshot_del", "backups_add", "backups_restore", "backups_del", "add_port_host", "remove_port_host", "security_acl_add", "security_acl_del", "renew", "reset_password":
		ids := metadata.ValueFromIncomingContext(ctx, "xh-request-id")
		if len(ids) == 1 && requestIDPattern.MatchString(ids[0]) {
			return ids[0]
		}
	}
	return ""
}

func (a *automationServer) QueryTask(ctx context.Context, req *pluginv1.QueryTaskRequest) (*pluginv1.OperationResult, error) {
	c, err := a.core.newClient()
	if err != nil {
		return nil, err
	}
	form := url.Values{}
	if req.TaskId != "" {
		id, e := strconv.ParseInt(req.TaskId, 10, 64)
		if e != nil || id <= 0 {
			return nil, domain.ErrInvalidInput
		}
		form.Set("task_id", req.TaskId)
	}
	if req.RequestId != "" {
		if !requestIDPattern.MatchString(req.RequestId) {
			return nil, domain.ErrInvalidInput
		}
		form.Set("request_id", req.RequestId)
	}
	if len(form) == 0 || req.InstanceId < 0 {
		return nil, domain.ErrInvalidInput
	}
	if req.InstanceId > 0 {
		form.Set("host_id", strconv.FormatInt(req.InstanceId, 10))
	}
	resp, err := c.doRequest(ctx, http.MethodPost, c.baseURL+"/task_info", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil || resp.Code != 1 {
		return nil, domain.ErrServiceUnavailable
	}
	result := operationResult(resp.Data)
	var data struct {
		HostID        int64 `json:"host_id"`
		Action        string
		FailureReason string          `json:"failure_reason"`
		Actual        json.RawMessage `json:"actual_config"`
		SubmittedAt   string          `json:"submitted_at"`
		StartedAt     string          `json:"started_at"`
		FinishedAt    string          `json:"finished_at"`
		Result        *struct {
			Success *bool
			Deleted bool
			PointID int64 `json:"recovery_point_id"`
		}
	}
	if json.Unmarshal(resp.Data, &data) != nil || result.TaskId == "" || data.HostID <= 0 || req.TaskId != "" && result.TaskId != req.TaskId || req.InstanceId > 0 && data.HostID != req.InstanceId || data.Action == "" {
		return nil, domain.ErrConflict
	}
	switch result.TaskStatus {
	case "pending", "running", "unknown":
	case "failed", "succeeded":
		if data.Result == nil || data.Result.Success == nil || *data.Result.Success != (result.TaskStatus == "succeeded") {
			return nil, domain.ErrConflict
		}
		if result.TaskStatus == "succeeded" && data.Action == "delete" && !data.Result.Deleted {
			return nil, domain.ErrConflict
		}
		result.Deleted = data.Result.Deleted
		result.RecoveryPointId = data.Result.PointID
	default:
		return nil, domain.ErrInvalidInput
	}
	result.HostId = data.HostID
	result.Action = data.Action
	result.FailureReason = data.FailureReason
	if len(data.Actual) > 0 && string(data.Actual) != "null" {
		result.ActualConfigJson = string(data.Actual)
	}
	result.SubmittedAt = data.SubmittedAt
	result.StartedAt = data.StartedAt
	result.FinishedAt = data.FinishedAt
	return result, nil
}
