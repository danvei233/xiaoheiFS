package adminvps_test

import (
	"context"
	"errors"
	"testing"
	"xiaoheiplay/internal/app/adminvps"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/app/vps"
	"xiaoheiplay/internal/app/walletorder"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

type deleteClient struct {
	testutil.FakeAutomationClient
	async bool
}

func (c *deleteClient) DeleteHost(ctx context.Context, id int64) error {
	if c.async {
		shared.RecordReceipt(ctx, "901", "pending")
	}
	return nil
}
func (c *deleteClient) ControllerID() string { return "lightboat/default" }
func (c *deleteClient) LookupTask(ctx context.Context, host int64, id, req string) (shared.TaskReceipt, error) {
	return shared.TaskReceipt{ID: id, HostID: host, Action: "delete", Status: "succeeded", Deleted: true}, nil
}
func TestAdminDeleteRefund(t *testing.T) {
	for _, mode := range []string{"sync", "async", "missing-item", "disabled", "review"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			db, r := testutil.NewTestDB(t, false)
			u := testutil.CreateUser(t, r, "refund", "refund@example.invalid", "pass")
			for k, on := range map[string]bool{"refund_on_admin_delete": mode != "disabled", "refund_requires_approval": mode == "review"} {
				v := "false"
				if on {
					v = "true"
				}
				if err := r.UpsertSetting(ctx, domain.Setting{Key: k, ValueJSON: v}); err != nil {
					t.Fatal(err)
				}
			}
			items := []domain.OrderItem{{OrderID: 1, Action: "create", Amount: 2500, Qty: 1}}
			if err := r.CreateOrderItems(ctx, items); err != nil {
				t.Fatal(err)
			}
			i := domain.VPSInstance{UserID: u.ID, OrderItemID: items[0].ID, Name: "test", AutomationInstanceID: "52"}
			if mode == "missing-item" {
				i.OrderItemID = 999
			}
			if err := r.CreateInstance(ctx, &i); err != nil {
				t.Fatal(err)
			}
			cli := &testutil.FakeAutomationResolver{Client: &deleteClient{async: mode == "async"}}
			w := walletorder.NewService(r, r, r, r, r, cli, r)
			a := adminvps.NewService(r, cli, r, r, r, nil)
			err := a.DeleteWithRefund(ctx, 1, i.ID, "test", w)
			if mode == "missing-item" {
				if !errors.Is(err, domain.ErrDeleteRefund) {
					t.Fatal(err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			check := func(n, credits int) {
				t.Helper()
				var got, amount int
				if e := db.QueryRow("SELECT count(*) FROM wallet_orders WHERE user_id=?", u.ID).Scan(&got); e != nil || got != n {
					t.Fatal(got, e)
				}
				if e := db.QueryRow("SELECT COALESCE(sum(amount),0) FROM wallet_transactions WHERE user_id=?", u.ID).Scan(&amount); e != nil || amount != credits {
					t.Fatal(amount, e)
				}
			}
			if mode == "async" {
				check(0, 0)
				svc := vps.NewService(r, cli, r)
				svc.SetAdminDeleteRefunder(w)
				rows, _, err := r.ListAutomationTasks(ctx, domain.TaskFilter{VPSID: i.ID, Limit: 1})
				if err != nil || len(rows) != 1 {
					t.Fatal(err)
				}
				if err := r.RecheckAutomationTask(ctx, "operation", rows[0].ID); err != nil {
					t.Fatal(err)
				}
				if err := svc.ProcessAutomationTasks(ctx, 10); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := r.GetInstance(ctx, i.ID); !errors.Is(err, domain.ErrNotFound) {
				t.Fatal(err)
			}
			if mode == "disabled" {
				check(0, 0)
			} else if mode == "review" {
				check(1, 0)
			} else {
				check(1, 2500)
			}
		})
	}
}
