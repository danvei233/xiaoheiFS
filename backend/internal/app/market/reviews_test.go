package market

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCommunitySync(t *testing.T) {
	s, _ := newTest(t)
	calls := 0
	s.fetch = func(_ context.Context, url string, _ int64, _ func(int64)) ([]byte, error) {
		calls++
		if strings.HasPrefix(url, cnb) {
			return nil, errors.New("offline")
		}
		if !strings.HasPrefix(url, github+"reviews.json?") {
			t.Fatal(url)
		}
		return []byte(`{"sample":[{"owner_stars":1,"user":"owner","upvotes":3,"version":"1.1.1","stars":0,"body":"photo","replies":[]}]}`), nil
	}
	for range 2 {
		if !s.RefreshReviews(context.Background()) {
			t.Fatal("refresh")
		}
	}
	row := s.Reviews()["sample"][0]
	if calls != 2 || row.Stars != 0 || row.OwnerStars != 1 || row.Upvotes != 3 {
		t.Fatal(row, calls)
	}
	s.reviewChecked = s.reviewChecked.Add(-reviewCooldown)
	s.fetch = func(context.Context, string, int64, func(int64)) ([]byte, error) { return []byte("null"), nil }
	if s.RefreshReviews(context.Background()) || len(s.Reviews()["sample"]) != 1 {
		t.Fatal("invalid snapshot replaced cache")
	}
}
