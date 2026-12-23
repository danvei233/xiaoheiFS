package market

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"
	plugins "xiaoheiplay/internal/adapter/plugins/core"
	trust "xiaoheiplay/internal/pkg/plugintrust"
	"xiaoheiplay/internal/testutil"
)

func newTest(t *testing.T) (*Service, *plugins.Manager) {
	_, repo := testutil.NewTestDB(t, false)
	m := plugins.NewManager(filepath.Join(t.TempDir(), "plugins"), repo, nil, nil)
	s, e := New(m, repo, "v0.4.2-beta.7")
	if e != nil {
		t.Fatal(e)
	}
	m.SetLaunchPolicy(s.Launch)
	return s, m
}
func TestProtocol(t *testing.T) {
	if !parse("V1.10.0").GreaterThan(parse("1.9.0")) || allowed("1.0.0-beta.3", "release") || !allowed("v1.0.0-beta.1", "beta") || allowed("1.0.0-rc.1", "beta") {
		t.Fatal("channel")
	}
	for _, v := range []string{"127.0.0.1", "169.254.169.254", "::1", "10.0.0.1", "::ffff:192.168.1.1", "100.70.1.2"} {
		if public(netip.MustParseAddr(v)) {
			t.Fatal(v)
		}
	}
	if secureURL("http://example.org") || secureURL("https://usr:pw@example.org") {
		t.Fatal("url")
	}
	s := Snapshot{Sequence: 2, Expires: time.Now().Unix() + 1}
	if newer(s, s, []byte("x"), nil) || newer(Snapshot{Sequence: 1, Expires: s.Expires}, s, nil, nil) || newer(Snapshot{Sequence: 3}, s, nil, nil) {
		t.Fatal("invalid snapshot")
	}
	bad := append([]byte{}, builtinIndex...)
	bad[40] ^= 1
	if _, e := decode(bad, trust.Index, false); e == nil {
		t.Fatal("invalid signature")
	}
}
func TestSources(t *testing.T) {
	a := Asset{Sources: []Source{{"one", "one", 3, true}, {"two", "two", 1, true}, {"three", "three", 2, true}}}
	got, e := choose(a, Config{}, Preference{Mode: "only", Source: "two"}, Preference{Mode: "prefer", Source: "one"})
	if e != nil || len(got) != 3 || got[0].ID != "one" {
		t.Fatal(e, got)
	}
	var calls []string
	s := Service{state: State{History: []Job{{}}}, fetch: func(ctx context.Context, addr string, max int64, _ func(int64)) ([]byte, error) {
		calls = append(calls, addr)
		return []byte(addr), nil
	}}
	plan := Plan{Size: 3, Digest: trust.Digest([]byte("two")), Sources: got}
	if _, e = s.download(context.Background(), plan); e != nil || len(calls) != 2 {
		t.Fatal(e, calls)
	}
	plan.Sources, _ = choose(a, Config{}, Preference{}, Preference{Mode: "only", Source: "one"})
	if _, e = s.download(context.Background(), plan); e == nil || len(calls) != 3 {
		t.Fatal("switched from strict", calls)
	}
}
func TestRevocation(t *testing.T) {
	p := Plugin{ID: "x.a", Publisher: "x", RepoID: 1}
	v := Version{Version: "1.0.0", Platforms: map[string]Asset{"linux_amd64": {KeyID: "k", SHA256: "h"}}}
	for _, r := range []Rule{{ID: p.ID}, {Range: "< 1.2", RepoID: 1}, {KeyID: "k"}, {Publisher: "x"}, {SHA256: "h"}} {
		if revoked([]Rule{r}, p, v, "linux_amd64") == "" {
			t.Fatal(r)
		}
	}
	if revoked([]Rule{{Range: ">=2"}}, p, v, "linux_amd64") != "" {
		t.Fatal("wrong version")
	}
}
func TestRegistryAssets(t *testing.T) {
	if os.Getenv("MARKET_ASSETS") == "" {
		t.Skip("requires signed release files")
	}
	s, m := newTest(t)
	for _, p := range s.index.Plugins {
		for _, v := range p.Versions {
			for target, a := range v.Platforms {
				file, e := os.ReadFile(filepath.Join(os.Getenv("MARKET_ASSETS"), a.Filename))
				if e != nil || trust.Digest(file) != a.SHA256 || len(file) != int(a.Size) {
					t.Fatal(a.Filename, e)
				}
				if target != s.platform {
					continue
				}
				dir, e := m.Stage(t.TempDir(), p.Category, p.PluginID, v.Version, file, ed25519.PublicKey(trust.Public(p.AuthorKey)))
				if e != nil {
					t.Fatal(e)
				}
				if e = s.Launch(dir); e != nil {
					t.Fatal(e)
				}
				if e = os.WriteFile(filepath.Join(dir, "unlisted"), nil, 0600); e != nil {
					t.Fatal(e)
				}
				if s.Launch(dir) == nil {
					t.Fatal("extra file accepted")
				}
			}
		}
	}
}
func TestLiveInstall(t *testing.T) {
	if os.Getenv("MARKET_LIVE") != "1" {
		t.Skip("explicit anonymous network test")
	}
	selected := os.Getenv("MARKET_LIVE_SOURCE")
	if selected != "" && selected != "github" && selected != "cnb" {
		t.Fatal("unknown MARKET_LIVE_SOURCE")
	}
	for _, source := range []string{"cnb", "github"} {
		if selected != "" && selected != source {
			continue
		}
		t.Run(source, func(t *testing.T) { liveInstall(t, source) })
	}
}

func liveInstall(t *testing.T, source string) {
	s, m := newTest(t)
	s.state.Config.Index = source
	if !s.Refresh(context.Background(), true) {
		t.Fatal(s.state.Network)
	}
	for i, version := range []string{"1.1.0", "1.1.1", "1.1.1", "1.1.0"} {
		view := s.View()
		var backup string
		for _, p := range view.Items {
			if p.ID == "xiaohei.ezpay" && i == 3 {
				if len(p.Backups) == 0 {
					t.Fatal("no backup")
				}
				for _, b := range p.Backups {
					if b.Version == version {
						backup = b.ID
					}
				}
				if backup == "" {
					t.Fatal("missing original backup")
				}
			}
		}
		plan, e := s.Plan("xiaohei.ezpay", version, backup, Preference{Mode: "only", Source: source})
		if e != nil {
			t.Fatal(e)
		}
		t.Log(plan.Action, plan.Platform)
		j, e := s.Begin(plan.Token)
		if e != nil {
			t.Fatal(e)
		}
		if other, e := s.Begin(plan.Token); e != nil || other.ID != j.ID {
			t.Fatal("idempotency")
		}
		for {
			s.mu.RLock()
			done := s.cancel == nil
			s.mu.RUnlock()
			if done {
				break
			}
			time.Sleep(time.Millisecond * 200)
		}
		j = s.View().Jobs[0]
		b, _ := json.Marshal(j)
		t.Log(string(b))
		if backup == "" && j.Source != source {
			t.Fatalf("expected %s package, got %s", source, j.Source)
		}
		if j.Error != "" || m.Running("payment", "ezpay", "default") {
			t.Fatal(j)
		}
	}
	s.security.Rules = []Rule{{ID: "xiaohei.ezpay", Reason: "test"}}
	if s.Launch(filepath.Join(s.root, "payment", "ezpay")) == nil {
		t.Fatal("revoked plugin")
	}
}

func TestTransferFallback(t *testing.T) {
	s, _ := newTest(t)
	payload := []byte("signed")
	s.state.History = []Job{{}}
	var calls []string
	s.fetch = func(ctx context.Context, url string, n int64, f func(int64)) ([]byte, error) {
		calls = append(calls, url)
		switch url {
		case "slow":
			return nil, context.DeadlineExceeded
		case "bad":
			return []byte("broken"), nil
		}
		return payload, nil
	}
	p := Plan{Size: 6, Digest: trust.Digest(payload), Sources: []Source{{URL: "slow"}, {URL: "bad"}, {URL: "ok"}, {URL: "unused"}}}
	if b, e := s.download(context.Background(), p); e != nil || string(b) != "signed" || len(calls) != 3 || len(s.state.History[0].Failures) != 2 {
		t.Fatal(calls, e)
	}
	p.Sources = p.Sources[:1]
	calls = nil
	if _, e := s.download(context.Background(), p); e == nil || len(calls) != 1 {
		t.Fatal("strict mode")
	}
}
func TestRecovery(t *testing.T) {
	s, _ := newTest(t)
	j := journal{ID: "xiaohei.ezpay", Category: "payment", Plugin: "ezpay", Existing: true, Token: random()}
	old := filepath.Join(s.dir, "backups", j.ID, j.Token, j.Category, j.Plugin)
	live := filepath.Join(s.root, j.Category, j.Plugin)
	for _, d := range []string{old, live} {
		if e := os.MkdirAll(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.WriteFile(filepath.Join(old, "original"), []byte("preserved"), 0600); e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(j)
	if e := atomic(s.path("journal"), b); e != nil {
		t.Fatal(e)
	}
	if e := s.recover(); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(live, "original")); e != nil || string(b) != "preserved" {
		t.Fatal(e)
	}
	if e := s.recover(); e != nil {
		t.Fatal(e)
	}
}

func TestCachedOfficialCatalog(t *testing.T) {
	s, _ := newTest(t)
	v := s.CachedView()
	if len(v.Items) != 15 {
		t.Fatal("incomplete catalog")
	}
	seen := map[int]bool{}
	for _, item := range v.Items {
		if item.Discussion <= 0 || seen[item.Discussion] || item.Icon == "" {
			t.Fatalf("bad discussion or logo %s", item.ID)
		}
		seen[item.Discussion] = true
	}
	first := s.display
	s.CachedView()
	if first != s.display {
		t.Fatal("repeated scan")
	}
	s.mu.Lock()
	s.state.LastCheck = 42
	err := s.save()
	s.mu.Unlock()
	if err != nil || s.CachedView().LastCheck != 42 || first == s.display {
		t.Fatal("stale catalog")
	}
}
