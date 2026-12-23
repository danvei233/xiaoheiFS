package main

import (
	"encoding/json"
	"testing"
)

func TestOperationReceipt(t *testing.T) {
	for _, tc := range []struct{ raw, id, state string }{
		{`{"task_id":32670,"state":"pending"}`, "32670", "pending"},
		{`{"task_id":"9007199254740999","state":"running"}`, "9007199254740999", "running"},
		{`{"id":12,"state":2}`, "", ""},
		{`{"task_id":0}`, "", ""},
		{`[]`, "", ""},
	} {
		r := operationResult(json.RawMessage(tc.raw))
		if !r.Ok || r.TaskId != tc.id || r.TaskStatus != tc.state {
			t.Errorf("%s: %v", tc.raw, r)
		}
	}
}
