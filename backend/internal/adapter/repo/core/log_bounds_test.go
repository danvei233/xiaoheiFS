package repo_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestLogBurst(t *testing.T) {
	db, r := testutil.NewTestDB(t, false)
	ctx := t.Context()
	_, err := db.Exec(`WITH RECURSIVE seq(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM seq WHERE x < 8300)
 INSERT INTO automation_logs(order_id,order_item_id,action,request_json,response_json,success,message,created_at)
 SELECT 0,0,'old','{}','{}',1,'',CURRENT_TIMESTAMP FROM seq`)
	if err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("测", 5000)
	for i := 0; i < 128; i++ {
		if err := r.CreateAutomationLog(ctx, &domain.AutomationLog{Action: "new", RequestJSON: big, ResponseJSON: big, Message: big}); err != nil {
			t.Fatal(err)
		}
	}
	items, total, err := r.ListAutomationLogs(ctx, 0, 1, 0)
	if err != nil || len(items) != 1 || total > 8192+127 || total < 8192 {
		t.Fatalf("count %d: %v", total, err)
	}
	l := items[0]
	if l.Action != "new" || len(l.Message) > 1024 || !utf8.ValidString(l.Message) || len(l.RequestJSON) > 4096 || !json.Valid([]byte(l.RequestJSON)) || !strings.Contains(l.ResponseJSON, "truncated") {
		t.Fatal("payload not bounded")
	}
}
