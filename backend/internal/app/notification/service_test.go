package notification_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	appmessage "xiaoheiplay/internal/app/message"
	appnotification "xiaoheiplay/internal/app/notification"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestNotificationService_SendExpireReminders(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	email := &testutil.FakeEmailSender{}
	msg := appmessage.NewService(repo, repo)
	svc := appnotification.NewService(repo, repo, repo, email, msg)

	user := testutil.CreateUser(t, repo, "n1", "n1@example.com", "pass")
	order := domain.Order{UserID: user.ID, OrderNo: "ORD-NOTIFY-1", Status: domain.OrderStatusApproved, TotalAmount: 1000, Currency: "CNY"}
	if err := repo.CreateOrder(context.Background(), &order); err != nil {
		t.Fatalf("create order: %v", err)
	}
	item := domain.OrderItem{OrderID: order.ID, Amount: 1000, Status: domain.OrderItemStatusApproved, Action: "create", SpecJSON: "{}"}
	if err := repo.CreateOrderItems(context.Background(), []domain.OrderItem{item}); err != nil {
		t.Fatalf("create item: %v", err)
	}
	items, _ := repo.ListOrderItems(context.Background(), order.ID)
	exp := time.Now().Add(24 * time.Hour)
	inst := domain.VPSInstance{
		UserID:               user.ID,
		OrderItemID:          items[0].ID,
		AutomationInstanceID: "1",
		Name:                 "vm",
		SystemID:             1,
		Status:               domain.VPSStatusUnknown,
		SpecJSON:             "{}",
		ExpireAt:             &exp,
	}
	if err := repo.CreateInstance(context.Background(), &inst); err != nil {
		t.Fatalf("create vps: %v", err)
	}

	ctx := context.Background()
	run := func(want int) {
		t.Helper()
		if err := svc.SendExpireReminders(ctx); err != nil {
			t.Fatal(err)
		}
		if got := len(email.Sends); got != want {
			t.Fatalf("got %d sends, want %d", got, want)
		}
	}
	setExpiry := func(at time.Time) {
		t.Helper()
		if err := repo.UpdateInstanceExpireAt(ctx, inst.ID, at); err != nil {
			t.Fatal(err)
		}
	}
	run(0) // SMTP is disabled by default
	if err := repo.UpsertSetting(ctx, domain.Setting{Key: "smtp_enabled", ValueJSON: "true"}); err != nil {
		t.Fatal(err)
	}
	setExpiry(time.Now().Add(-time.Hour))
	overdue, err := repo.ListInstancesExpiring(ctx, time.Now())
	if err != nil || len(overdue) != 1 {
		t.Fatalf("cleanup must still see expired instances: %v", err)
	}
	run(0)
	setExpiry(time.Now().Add(8 * 24 * time.Hour))
	run(0)
	setExpiry(exp)
	if claimed, err := repo.ClaimExpiryReminder(ctx, inst.ID, user.ID, exp.Add(-time.Hour), time.Now()); err != nil || claimed {
		t.Fatal("claimed an obsolete expiry")
	}
	if claimed, err := repo.ClaimExpiryReminder(ctx, inst.ID, user.ID, exp, exp); err != nil || claimed {
		t.Fatal("claimed after deadline")
	}
	run(1)
	if !strings.Contains(email.Sends[0].Body, "vm") || strings.Contains(email.Sends[0].Body, "{{") {
		t.Fatal("missing instance or unrendered template")
	}
	svc = appnotification.NewService(repo, repo, repo, email, msg)
	run(1)
	setExpiry(exp.Add(24 * time.Hour))
	run(2)
	setExpiry(exp.Add(48 * time.Hour))
	email.Err = errors.New("SMTP timeout")
	if svc.SendExpireReminders(ctx) == nil {
		t.Fatal("expected send failure to reach scheduler")
	}
	email.Err = nil
	run(3)
	setExpiry(exp.Add(72 * time.Hour))
	results := make(chan error, 4)
	for range 4 {
		go func() { results <- svc.SendExpireReminders(ctx) }()
	}
	for range 4 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	run(4)
	setExpiry(exp.Add(96 * time.Hour))
	templates, err := repo.ListEmailTemplates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, tmpl := range templates {
		if tmpl.Name == "expire_reminder" {
			tmpl.Enabled = false
			if err := repo.UpsertEmailTemplate(ctx, &tmpl); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(4)
}
