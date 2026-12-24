package vps_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"xiaoheiplay/internal/app/adminvps"
	"xiaoheiplay/internal/app/vps"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

type deleteClient struct {
	testutil.FakeAutomationClient
	err error
}

func (c *deleteClient) DeleteHost(ctx context.Context, id int64) error {
	c.FakeAutomationClient.DeleteHost(ctx, id)
	return c.err
}

func TestDeleteMissingHost(t *testing.T) {
	for _, tt := range []struct {
		name   string
		err    error
		remove bool
	}{
		{"normal", nil, true},
		{"absent", fmt.Errorf("destroy: %w", domain.ErrUpstreamHostMissing), true},
		{"not found without context", domain.ErrNotFound, false},
		{"plugin unavailable", domain.ErrPluginInstanceNotFound, false},
		{"timeout", context.DeadlineExceeded, false},
		{"denied", domain.ErrForbidden, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			db, r := testutil.NewTestDB(t, false)
			for k, v := range map[string]string{"auto_delete_enabled": "true", "auto_delete_days": "7"} {
				if err := r.UpsertSetting(ctx, domain.Setting{Key: k, ValueJSON: v}); err != nil {
					t.Fatal(err)
				}
			}
			client := &deleteClient{err: tt.err}
			resolver := &testutil.FakeAutomationResolver{Client: client}
			old := time.Now().AddDate(0, 0, -10)
			recent := time.Now().AddDate(0, 0, -1)
			for i, expiry := range []*time.Time{&recent, &old, &recent} {
				row := domain.VPSInstance{ID: int64(i + 1), UserID: 1, Name: "test", GoodsTypeID: 1, ExpireAt: expiry, AutomationInstanceID: fmt.Sprint(100 + i), SpecJSON: "{}", AccessInfoJSON: "{}"}
				if err := r.CreateInstance(ctx, &row); err != nil {
					t.Fatal(err)
				}
			}
			err := adminvps.NewService(r, resolver, nil, nil, nil, nil).Delete(ctx, 1, 1)
			if tt.remove && err != nil || !tt.remove && !errors.Is(err, tt.err) {
				t.Fatalf("admin result %v", err)
			}
			if err := vps.NewService(r, resolver, r).AutoDeleteExpired(ctx); err != nil {
				t.Fatal(err)
			}
			if fmt.Sprint(client.DeleteCalls) != "[100 101]" {
				t.Fatalf("unexpected calls %v", client.DeleteCalls)
			}
			for id := 1; id <= 3; id++ {
				var count int
				if err := db.QueryRow("SELECT count(*) FROM vps_instances WHERE id=?", id).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if (count == 0) != (tt.remove && id != 3) {
					t.Fatalf("id=%d count=%d", id, count)
				}
			}
		})
	}
}
