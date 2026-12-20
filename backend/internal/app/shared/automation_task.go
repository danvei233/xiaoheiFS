package shared

import (
	"context"
	"errors"
	"strings"
)

// TaskReceipt is optional. Existing synchronous plugins need not implement task queries.
type TaskReceipt struct{ ID, Status string }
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

// ConfirmReceipt checks the precise task when available. Without that
// capability callers must independently verify the instance's state.
func ConfirmReceipt(ctx context.Context, c AutomationClient, hostID int64, r TaskReceipt) (string, error) {
	if r.ID != "" && r.Status != "failed" && r.Status != "succeeded" {
		if q, ok := c.(TaskReader); ok {
			result, err := q.QueryTask(ctx, hostID, r.ID)
			if errors.Is(err, ErrNotSupported) {
				return "", nil
			}
			if result.ID == r.ID && result.Status == "failed" {
				return "failed", nil
			}
			if err != nil || result.ID != r.ID {
				return "unknown", err
			}
			r = result
		} else {
			return "", nil
		}
	}
	return r.Status, nil
}
