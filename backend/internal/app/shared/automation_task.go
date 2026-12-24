package shared

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// TaskReceipt is optional. Existing synchronous plugins need not implement task queries.
type TaskReceipt struct {
	ID, Status, RequestID, Controller, Action, FailureReason string
	HostID, RecoveryPointID                                  int64
	Deleted                                                  bool
	Actual                                                   *ActualConfig
	SubmittedAt, StartedAt, FinishedAt                       string
}
type ActualConfig struct {
	Source    string
	CPU       *int
	MemoryMB  *int `json:"memory_mb"`
	DiskGB    *int `json:"hard_disks"`
	Bandwidth *int
	PortNum   *int `json:"port_num"`
}

func (r *TaskReceipt) DecodeActual(raw string) error {
	if raw == "" {
		return nil
	}
	return json.Unmarshal([]byte(raw), &r.Actual)
}

type RequestReader interface {
	LookupTask(context.Context, int64, string, string) (TaskReceipt, error)
	ControllerID() string
}

func Controller(c AutomationClient) string {
	if q, ok := c.(RequestReader); ok {
		return q.ControllerID()
	}
	return ""
}
func NewRequestID() string {
	var b [16]byte
	rand.Read(b[:])
	return "xh-" + hex.EncodeToString(b[:])
}
func WithRequest(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey{}, id)
}

type requestKey struct{}

func RequestID(ctx context.Context) string { id, _ := ctx.Value(requestKey{}).(string); return id }

var unsafeFailure = regexp.MustCompile(`(?i)http|password|passw[d]?|token|api.?key|secret|authorization|密码|密钥|[{}\\]|[\r\n]`)

func SafeFailure(reason string) string {
	if reason == "" || unsafeFailure.MatchString(reason) || len([]rune(reason)) > 160 {
		return "上游执行失败，请核对实际资源"
	}
	return reason
}

type TaskReader interface {
	QueryTask(context.Context, int64, string) (TaskReceipt, error)
}
type receiptKey struct{}

func CaptureReceipt(ctx context.Context) (context.Context, *TaskReceipt) {
	r := new(TaskReceipt)
	return context.WithValue(ctx, receiptKey{}, r), r
}
func RecordReceipt(ctx context.Context, id, state string) {
	if r, ok := ctx.Value(receiptKey{}).(*TaskReceipt); ok && len(id) <= 191 {
		r.ID = strings.TrimSpace(id)
		r.Status = strings.ToLower(strings.TrimSpace(state))
	}
}

// UncertainDelivery means the caller cannot safely replay a mutating request.
func UncertainDelivery(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, fragment := range []string{"deadline exceeded", "deadlineexceeded", "timeout", "timed out", "connection reset", "unexpected eof", "unavailable", "code = canceled", "broken pipe", "transport is closing", "结果未知", "超时", "未确认成功"} {
		if strings.Contains(msg, fragment) {
			return true
		}
	}
	return false
}

// ResolveTask never treats a query failure as a failure of the original action.
func ResolveTask(ctx context.Context, c AutomationClient, host int64, r TaskReceipt) (TaskReceipt, error) {
	if r.Controller != "" && Controller(c) != r.Controller {
		return TaskReceipt{Status: "unknown"}, ErrConflict
	}
	var result TaskReceipt
	var err error
	if q, ok := c.(RequestReader); ok && (r.ID != "" || r.RequestID != "") {
		result, err = q.LookupTask(ctx, host, r.ID, r.RequestID)
	} else if q, ok := c.(TaskReader); ok && r.ID != "" {
		result, err = q.QueryTask(ctx, host, r.ID)
	} else {
		if r.ID != "" {
			return TaskReceipt{}, nil
		}
		return r, nil
	}
	if errors.Is(err, ErrNotSupported) {
		return TaskReceipt{}, nil
	}
	if err != nil || result.ID == "" || r.ID != "" && result.ID != r.ID || host != 0 && result.HostID != 0 && result.HostID != host || r.Action != "" && result.Action != "" && result.Action != r.Action {
		return TaskReceipt{Status: "unknown"}, err
	}
	if result.Status == "" {
		result.Status = "unknown"
	}
	return result, nil
}

func ConfirmReceipt(ctx context.Context, c AutomationClient, host int64, r TaskReceipt) (string, error) {
	result, err := ResolveTask(ctx, c, host, r)
	return result.Status, err
}

// Compare only requested dimensions, with explicit GiB to MiB conversion.
// A missing controller reading cannot confirm a requested change.
func (a *ActualConfig) Matches(r AutomationElasticUpdateRequest) bool {
	match := func(want, got *int, multiplier int) bool {
		return want == nil || got != nil && *want*multiplier == *got
	}
	return match(r.CPU, a.CPU, 1) && match(r.MemoryGB, a.MemoryMB, 1024) && match(r.DiskGB, a.DiskGB, 1) && match(r.Bandwidth, a.Bandwidth, 1) && match(r.PortNum, a.PortNum, 1)
}
