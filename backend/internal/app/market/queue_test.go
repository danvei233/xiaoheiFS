package market

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func waitForJobs(t *testing.T, s *Service) []Job {
	t.Helper()
	until := time.Now().Add(10 * time.Second)
	for time.Now().Before(until) {
		jobs := s.Jobs()
		if len(jobs) > 0 && jobs[0].Ended != 0 {
			return jobs
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("worker did not finish")
	return nil
}

func TestAsyncQueueOrderingAndCancellation(t *testing.T) {
	s, _ := newTest(t)
	started := make(chan bool, 8)
	s.fetch = func(ctx context.Context, _ string, _ int64, _ func(int64)) ([]byte, error) {
		started <- true
		<-ctx.Done()
		return nil, ctx.Err()
	}
	plan := func(i int) Plan {
		item := s.CachedView().Items[i]
		p, err := s.Plan(item.ID, item.Latest, "", Preference{})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	a, b, c := plan(0), plan(1), plan(2)
	if _, e := s.Begin(a.Token); e != nil {
		t.Fatal(e)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("not started")
	}
	if _, e := s.Begin(plan(0).Token); e == nil {
		t.Fatal("duplicate")
	}
	for _, p := range []Plan{b, c} {
		if _, e := s.Begin(p.Token); e != nil {
			t.Fatal(e)
		}
	}
	if len(started) != 0 || s.Jobs()[1].Phase != "排队" {
		t.Fatal("parallel worker")
	}
	if s.Cancel(b.Token) != nil || s.Cancel(a.Token) != nil {
		t.Fatal("cancel failed")
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("queue stalled")
	}
	if s.Jobs()[0].ID != c.Token || s.Cancel(c.Token) != nil {
		t.Fatal("incorrect ordering")
	}
	jobs := waitForJobs(t, s)
	if len(jobs) != 3 || s.Summary().Active != 0 {
		t.Fatal("incorrect history")
	}
	for _, j := range jobs {
		if j.Phase != "已取消" {
			t.Fatal(j.Phase)
		}
	}
}

func TestResumeRevalidatesDigest(t *testing.T) {
	s, m := newTest(t)
	item := s.CachedView().Items[0]
	p, err := s.Plan(item.ID, item.Latest, "", Preference{})
	if err != nil {
		t.Fatal(err)
	}
	s.state.Pending = map[string]intent{p.Token: {Digest: "changed"}}
	s.state.History = []Job{{ID: p.Token, Plugin: p.ID, Version: p.Version, Phase: "下载"}}
	if err = s.save(); err != nil {
		t.Fatal(err)
	}
	saved, _ := os.ReadFile(s.path("state"))
	if strings.Contains(string(saved), "https://") {
		t.Fatal("persisted download URL")
	}
	restored, err := New(m, s.repo, s.hostVersion)
	if err != nil {
		t.Fatal(err)
	}
	restored.fetch = func(context.Context, string, int64, func(int64)) ([]byte, error) {
		t.Error("changed package fetched")
		return nil, errors.New("unexpected")
	}
	restored.mu.Lock()
	restored.nextLocked()
	restored.mu.Unlock()
	if !strings.Contains(waitForJobs(t, restored)[0].Error, "已变化") {
		t.Fatal("unverified target")
	}
}

func TestBackgroundCatalogCheck(t *testing.T) {
	s, _ := newTest(t)
	block := make(chan struct{})
	s.fetch = func(context.Context, string, int64, func(int64)) ([]byte, error) {
		<-block
		return nil, errors.New("offline")
	}
	s.BeginCheck()
	s.BeginCheck()
	if !s.CachedView().Checking {
		t.Fatal("missing progress")
	}
	close(block)
	for i := 0; i < 500; i++ {
		if busy, failed := s.CheckState(); !busy && failed {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("failed check not recorded")
}
