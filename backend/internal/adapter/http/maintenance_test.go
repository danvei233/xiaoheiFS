package http

import (
	"testing"
	"time"
	"xiaoheiplay/internal/domain"
)

func TestSlidingMaintenanceWindow(t *testing.T) {
	var w maintenanceWindows
	u := domain.User{ID: 1, PasswordHash: "first"}
	now := time.Unix(1000, 0)
	key := maintenanceKey("token-a", u)
	w.grant(key, now)
	if w.expiry(key, now.Add(29*time.Minute)) != 2800 || w.expiry(key, now.Add(30*time.Minute)) != 0 {
		t.Fatal("reading status extended window")
	}
	w.grant(key, now.Add(29*time.Minute))
	if w.expiry(key, now.Add(35*time.Minute)) != 4540 || w.expiry(maintenanceKey("token-b", u), now) != 0 {
		t.Fatal("bad sliding window or session leak")
	}
	u.PasswordHash = "new"
	if w.expiry(maintenanceKey("token-a", u), now) != 0 {
		t.Fatal("credential change retained grant")
	}
}
