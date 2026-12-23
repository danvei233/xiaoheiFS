package market

import (
	"context"
	"encoding/json"
	"os"
	"time"
)

// Community content is display-only. It never participates in trust decisions.
type Comment struct {
	User string `json:"user"`
	Body string `json:"body"`
}
type Review struct {
	Comment
	Time    string    `json:"time"`
	Version string    `json:"version"`
	Stars   int       `json:"stars"`
	URL     string    `json:"url"`
	Replies []Comment `json:"replies"`
}
type Reviews map[string][]Review

func decodeReviews(b []byte) Reviews {
	var result Reviews
	if len(b) > 4<<20 || json.Unmarshal(b, &result) != nil {
		return nil
	}
	for _, rows := range result {
		for _, row := range rows {
			if row.Stars < 0 || row.Stars > 5 || row.User == "" || len(row.Body) > 16000 {
				return nil
			}
		}
	}
	return result
}
func (s *Service) Reviews() Reviews {
	b, err := os.ReadFile(s.path("reviews"))
	if err == nil {
		if v := decodeReviews(b); v != nil {
			return v
		}
	}
	return Reviews{}
}
func (s *Service) syncReviews(ctx context.Context, source string) {
	base := cnb
	if source == "github" {
		base = github
	}
	sub, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	b, e := network(sub, base+"reviews.json", 4<<20, nil)
	if e == nil && decodeReviews(b) != nil {
		_ = atomic(s.path("reviews"), b)
	}
}
