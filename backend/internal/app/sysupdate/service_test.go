package sysupdate

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/upgrader"
)

type staticReleases struct{ calls atomic.Int32 }

func (r *staticReleases) RoundTrip(req *http.Request) (*http.Response, error) {
	r.calls.Add(1)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[{"tag_name":"v1.9.0","name":"beta"},{"tag_name":"v3.0.0-rc.1"},{"tag_name":"v2.0.0-beta.2"}]`))}, nil
}
func TestChannelTransition(t *testing.T) {
	transport := &staticReleases{}
	oldVersion, oldTransport := Version, http.DefaultTransport
	Version = "v2.0.0-beta.1"
	http.DefaultTransport = transport
	defer func() { Version = oldVersion; http.DefaultTransport = oldTransport }()
	s := New(":8080", func() { t.Error("unexpected shutdown") })
	s.dir = filepath.Join(t.TempDir(), ".xh-updates")
	if got := s.Status(); got.Settings != (Settings{"auto", "release", true}) {
		t.Fatal(got.Settings)
	}
	waitResult := func() Snapshot {
		t.Helper()
		for i := 0; i < 300; i++ {
			v := s.Status()
			if !v.Checking {
				return v
			}
			time.Sleep(time.Millisecond * 10)
		}
		t.Fatal("check stuck")
		return Snapshot{}
	}
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	v := waitResult()
	if v.Available || !strings.Contains(v.Hint, "等待") || v.Latest.Tag != "v1.9.0" {
		t.Fatal(v)
	}
	for i := 0; i < 10; i++ {
		_ = s.Status()
	}
	if transport.calls.Load() != 2 {
		t.Fatal("status bypassed cache")
	}
	cfg := Settings{"github", "beta", false}
	if err := s.Configure(cfg); err != nil {
		t.Fatal(err)
	}
	v = waitResult()
	if !v.Available || v.Latest.Tag != "v2.0.0-beta.2" || len(v.Latest.Sources) != 0 || transport.calls.Load() != 3 {
		t.Fatal(v)
	}
	var stored Settings
	if upgrader.Read(filepath.Join(s.dir, "settings.json"), &stored) != nil || stored != cfg {
		t.Fatal(stored)
	}
	if s.Configure(Settings{"http://invalid", "release", true}) != domain.ErrInvalidInput {
		t.Fatal("custom URL accepted")
	}
	if s.Begin(1, v.Latest.Tag, "") == nil {
		t.Fatal("missing package accepted")
	}
	if s.Begin(1, "v1.9.0", "") == nil {
		t.Fatal("downgrade accepted")
	}
	l, err := upgrader.Acquire(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Unlock()
	if s.Configure(cfg) != domain.ErrUpdating {
		t.Fatal("concurrent setting change accepted")
	}
}
