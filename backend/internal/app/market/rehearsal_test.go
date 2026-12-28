package market

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	plugins "xiaoheiplay/internal/adapter/plugins/core"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/cryptox"
	trust "xiaoheiplay/internal/pkg/plugintrust"
	"xiaoheiplay/internal/testutil"
)

type failOnce struct {
	Host
	fail bool
}

func (h *failOnce) Resume(list []domain.PluginInstallation) error {
	if h.fail {
		h.fail = false
		return fmt.Errorf("test health rejection")
	}
	return h.Host.Resume(list)
}

// MARKET_TEMPLATE must point to an isolated, trusted, locally built SMS template.
// No keys or registrations from this test are ever added to production trust.
func TestTemplateUpgrade(t *testing.T) {
	root := os.Getenv("MARKET_TEMPLATE")
	if root == "" {
		t.Skip("requires local SMS template rehearsal")
	}
	_, repo := testutil.NewTestDB(t, false)
	b := make([]byte, 32)
	rand.Read(b)
	cipher, err := cryptox.NewAESGCM(base64.RawURLEncoding.EncodeToString(b))
	if err != nil {
		t.Fatal(err)
	}
	m := plugins.NewManager(filepath.Join(t.TempDir(), "plugins"), repo, cipher, nil)
	host := &failOnce{Host: m}
	s, err := New(host, repo, "v0.4.2-beta.7")
	if err != nil {
		t.Fatal(err)
	}
	m.SetLaunchPolicy(s.Launch)
	pub, err := os.ReadFile(filepath.Join(root, "internal/pkg/plugintrust/author.pub"))
	if err != nil {
		t.Fatal(err)
	}
	p := Plugin{ID: "example.example_sms", Publisher: "example", Category: "sms", PluginID: "example_sms", Protocol: 1, Config: 1, Host: ">=0.4.2-0", AuthorKey: strings.TrimSpace(string(pub))}
	versions := []string{"1.0.0", "1.0.1", "1.1.0-beta.1"}
	files := map[string][]byte{}
	for _, ver := range versions {
		name := "example_sms-v" + ver + "-" + s.platform + ".zip"
		file := filepath.Join(root, "v"+ver, name)
		data, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		files[name] = data
		z, e := zip.OpenReader(file)
		if e != nil {
			t.Fatal(e)
		}
		f, e := z.Open("plugins/sms/example_sms/bin/" + s.platform + "/plugin")
		if e != nil {
			t.Fatal(e)
		}
		exe, e := io.ReadAll(f)
		if e != nil {
			t.Fatal(e)
		}
		f.Close()
		z.Close()
		p.Versions = append(p.Versions, Version{Version: ver, Tree: map[string]string{s.platform: trust.Digest(exe)}, Platforms: map[string]Asset{s.platform: {Filename: name, Size: int64(len(data)), SHA256: trust.Digest(data), Sources: []Source{{ID: "example", URL: name, Enabled: true}}}}})
	}
	s.index.Plugins = []Plugin{p}
	s.fetch = func(ctx context.Context, url string, _ int64, _ func(int64)) ([]byte, error) {
		if b, ok := files[url]; ok {
			return b, nil
		}
		return nil, context.DeadlineExceeded
	}
	run := func(v, backup string, wantFail bool) {
		t.Helper()
		plan, e := s.Plan(p.ID, v, backup, Preference{})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.Begin(plan.Token); e != nil {
			t.Fatal(e)
		}
		end := time.Now().Add(60 * time.Second)
		for s.Jobs()[0].Ended == 0 {
			if time.Now().After(end) {
				t.Fatal("timeout")
			}
			time.Sleep(40 * time.Millisecond)
		}
		j := s.Jobs()[0]
		t.Log(plan.Action, v, j.Phase, j.Error)
		if (j.Error != "") != wantFail {
			t.Fatal(j)
		}
	}
	if _, e := s.Plan(p.ID, versions[2], "", Preference{}); e == nil {
		t.Fatal("beta allowed")
	}
	run(versions[0], "", false)
	ctx := context.Background()
	enc, e := cipher.EncryptToString([]byte(`{"test":true}`))
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{"default", "secondary"} {
		if e = repo.UpsertPluginInstallation(ctx, &domain.PluginInstallation{Category: p.Category, PluginID: p.PluginID, InstanceID: id, Enabled: true, ConfigCipher: enc}); e != nil {
			t.Fatal(e)
		}
	}
	list, _ := s.instances(p.Category, p.PluginID)
	defer m.Halt(list)
	if e = m.Resume(list); e != nil {
		t.Fatal(e)
	}
	if s.Summary().Updates != 1 {
		t.Fatal("update not shown")
	}
	// Test the production handover path and keep one disabled installation.
	if e = repo.UpsertPluginInstallation(ctx, &domain.PluginInstallation{Category: p.Category, PluginID: p.PluginID, InstanceID: "inactive", Enabled: false, ConfigCipher: enc}); e != nil {
		t.Fatal(e)
	}
	s.host = m
	run(versions[1], "", false)
	if m.Running(p.Category, p.PluginID, "inactive") {
		t.Fatal("started disabled instance")
	}
	dir := filepath.Join(m.Root(), p.Category, p.PluginID)
	history := s.index.Plugins[0].Versions
	s.index.Plugins[0].Versions = history[:1]
	if e = s.Launch(dir); e != nil {
		t.Fatal("signed plugin missing from stale catalog", e)
	}
	s.index.Plugins[0].Versions = history
	s.host = host
	cfg := s.View().Config
	cfg.Channel = "beta"
	if e = s.Configure(cfg); e != nil {
		t.Fatal(e)
	}
	host.fail = true
	run(versions[2], "", true)
	check := func(v string) {
		t.Helper()
		if s.View().Items[0].Current != v {
			t.Fatal("wrong current version")
		}
		saved, _ := s.instances(p.Category, p.PluginID)
		if len(saved) != 3 {
			t.Fatal("instance loss")
		}
		for _, inst := range saved {
			if inst.InstanceID == "inactive" {
				if inst.Enabled || m.Running(p.Category, p.PluginID, inst.InstanceID) || inst.ConfigCipher != enc {
					t.Fatal("disabled state lost")
				}
				continue
			}
			if !m.Running(p.Category, p.PluginID, inst.InstanceID) || inst.ConfigCipher != enc || !inst.Enabled {
				t.Fatal("state lost")
			}
		}
	}
	check(versions[1])
	run(versions[2], "", false)
	check(versions[2])
	for _, b := range s.View().Items[0].Backups {
		if b.Version == versions[1] {
			run(versions[1], b.ID, false)
			break
		}
	}
	check(versions[1])
	cfg.Preferences = map[string]Preference{p.ID: {Locked: true}}
	if e = s.Configure(cfg); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Plan(p.ID, versions[2], "", Preference{}); e == nil {
		t.Fatal("lock bypass")
	}
	s.security.Rules = []Rule{{ID: p.ID, Reason: "test", Range: "1.0.1"}}
	s.Refresh(ctx, false)
	if m.Running(p.Category, p.PluginID, "default") || s.Summary().Revoked != 1 || m.Resume(list) == nil {
		t.Fatal("revoked version can run")
	}
	cfg.Preferences = nil
	if e = s.Configure(cfg); e != nil {
		t.Fatal(e)
	}
	run(versions[2], "", false)
	check(versions[2])
}
