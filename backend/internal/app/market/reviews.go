package market

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"time"
)

// Community content is display-only. It never participates in trust decisions.
type Comment struct {
	User string `json:"user"`
	Body string `json:"body"`
}
type Review struct {
	Comment
	Time       string    `json:"time"`
	Version    string    `json:"version"`
	OwnerStars int       `json:"owner_stars,omitempty"`
	Upvotes    int       `json:"upvotes,omitempty"`
	Stars      int       `json:"stars"`
	URL        string    `json:"url"`
	Replies    []Comment `json:"replies"`
}
type Reviews map[string][]Review

func decodeReviews(b []byte) Reviews {
	var result Reviews
	if len(b) > 4<<20 || json.Unmarshal(b, &result) != nil {
		return nil
	}
	for _, rows := range result {
		for _, row := range rows {
			if row.OwnerStars < 0 || row.OwnerStars > 5 || row.OwnerStars > 0 && row.Stars != 0 || row.Stars < 0 || row.Stars > 5 || row.User == "" || len(row.Body) > 16000 {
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

// Review snapshots have a separate refresh budget and never invalidate the signed catalog.
const reviewCooldown = 10 * time.Second

func (s *Service) RefreshReviews(ctx context.Context) bool {
	s.reviewMu.Lock()
	defer s.reviewMu.Unlock()
	if time.Since(s.reviewChecked) < reviewCooldown {
		return s.reviewOK
	}
	s.mu.RLock()
	source := s.state.Config.Index
	s.mu.RUnlock()
	bases := []string{cnb, github}
	if source == "github" {
		bases = bases[1:]
	} else if source == "cnb" {
		bases = bases[:1]
	}
	s.reviewOK = false
	for _, base := range bases {
		sub, cancel := context.WithTimeout(ctx, 6*time.Second)
		b, err := s.fetch(sub, base+"reviews.json?refresh="+strconv.FormatInt(time.Now().Unix()/10, 10), 4<<20, nil)
		cancel()
		if err == nil && decodeReviews(b) != nil && atomic(s.path("reviews"), b) == nil {
			s.reviewOK = true
			break
		}
	}
	s.reviewChecked = time.Now()
	return s.reviewOK
}
