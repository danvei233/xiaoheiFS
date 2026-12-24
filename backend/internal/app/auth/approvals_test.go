package auth

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"xiaoheiplay/internal/domain"
)

func TestApprovalsIsolation(t *testing.T) {
	var a AdminApprovals
	now := time.Now()
	u := domain.User{ID: 1, Role: domain.UserRoleAdmin, Status: domain.UserStatusActive}
	other := u
	other.ID = 2
	create := func() BrowserChallenge {
		c, e := a.Start(now, "qr", "private", "127.0.0.1", "test", u)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = a.Scan(now, c.ID, other); e == nil {
			t.Fatal("cross-account scan")
		}
		if _, e = a.Scan(now, c.ID, u); e != nil {
			t.Fatal(e)
		}
		if e = a.Decide(now, c.ID, other, true, true); e == nil {
			t.Fatal("cross-account decision")
		}
		return c
	}
	for _, state := range []string{"expired", "cancelled"} {
		c := create()
		at := now
		if state == "expired" {
			at = now.Add(120 * time.Second)
		}
		if r, e := a.Result(at, c.ID, c.PollToken, state == "cancelled"); e != nil || r.Status != state {
			t.Fatal(state)
		}
		if a.Decide(at, c.ID, u, true, true) == nil {
			t.Fatal("stale decision")
		}
	}
	c := create()
	if e := a.Decide(now, c.ID, u, true, true); e != nil {
		t.Fatal(e)
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if r, e := a.Result(now, c.ID, c.PollToken, false); e == nil && r.ValidFor(u) {
				wins.Add(1)
			}
		})
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatal("redemption must be single-use")
	}
}

func TestApprovalForegroundWait(t *testing.T) {
	var a AdminApprovals
	u := domain.User{ID: 1}
	other := domain.User{ID: 2}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	done := make(chan Approval, 2)
	for range 2 {
		go func() { done <- a.Pending(ctx, u, true) }()
	}
	if _, err := a.Start(time.Now(), "push", "admin", "test", "ua", other); err != nil {
		t.Fatal(err)
	}
	expected, err := a.Start(time.Now(), "push", "admin", "test", "ua", u)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if got := <-done; got.ID != expected.ID {
			t.Fatal("wrong foreground request")
		}
	}
	if err = a.Decide(time.Now(), expected.ID, u, false, false); err != nil {
		t.Fatal(err)
	}
	cancel()
	if got := a.Pending(ctx, u, true); got.ID != "" {
		t.Fatal("replayed a denied request")
	}
}
