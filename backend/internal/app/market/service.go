package market

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/rs/zerolog/log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"
	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/domain"
	trust "xiaoheiplay/internal/pkg/plugintrust"
)

//go:embed index.json
var builtinIndex []byte

//go:embed revoke.json
var builtinSafety []byte

type Host interface {
	ExclusiveSwitch() func()
	Root() string
	Stage(root, category, id, version string, data []byte, key ed25519.PublicKey) (string, error)
	Running(category, id, instance string) bool
	Halt([]domain.PluginInstallation)
	Resume([]domain.PluginInstallation) error
}
type Status struct {
	Source, Error         string
	Latency, Sequence, At int64
}
type State struct {
	Config    Config
	LastCheck int64
	Network   []Status
	History   []Job
	Trust     map[string]string
}
type Service struct {
	// Display-only snapshot. Never used for planning, trust or launch.
	reviewMu                         sync.Mutex
	reviewChecked                    time.Time
	reviewOK                         bool
	displayMu                        sync.Mutex
	display                          *View
	mu                               sync.RWMutex
	change, refresh                  sync.Mutex
	root, dir, platform, hostVersion string
	host                             Host
	repo                             ports.PluginInstallationRepository
	state                            State
	index, security                  Snapshot
	raw, rev                         []byte
	plans                            map[string]Plan
	cancel                           context.CancelFunc
	fetch                            func(context.Context, string, int64, func(int64)) ([]byte, error)
}

func New(host Host, repo ports.PluginInstallationRepository, version string) (*Service, error) {
	root, e := filepath.Abs(host.Root())
	if e != nil {
		return nil, e
	}
	dir := filepath.Join(filepath.Dir(root), ".xh-plugin-market")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	s := &Service{root: root, dir: dir, platform: runtime.GOOS + "_" + runtime.GOARCH, hostVersion: version, host: host, repo: repo, fetch: network, plans: map[string]Plan{}}
	s.state.Config = Config{Channel: "release", Index: "auto", Preference: Preference{Mode: "auto"}, Keep: 3}
	if b, e := os.ReadFile(s.path("state")); e == nil {
		if e = json.Unmarshal(b, &s.state); e != nil {
			return nil, e
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	if s.state.Trust == nil {
		s.state.Trust = map[string]string{}
	}
	for _, sec := range []bool{true, false} {
		data, name, key := builtinIndex, "index", trust.Index
		if sec {
			data, name, key = builtinSafety, "security", trust.Revoke
		}
		base, err := decode(data, key, sec)
		if err != nil {
			return nil, err
		}
		if raw, e := os.ReadFile(s.path(name)); e == nil {
			cached, err := decode(raw, key, sec)
			if err != nil {
				return nil, err
			}
			if cached.Sequence >= base.Sequence {
				data, base = raw, cached
			}
		} else if !os.IsNotExist(e) {
			return nil, e
		}
		if e := atomic(s.path(name), data); e != nil {
			return nil, e
		}
		if sec {
			s.security, s.rev = base, data
		} else {
			s.index, s.raw = base, data
		}
	}
	if s.index.MinSecurity > s.security.Sequence {
		return nil, fmt.Errorf("缺少匹配的撤销清单")
	}
	if e := s.recover(); e != nil {
		return nil, e
	}
	return s, nil
}
func (s *Service) path(name string) string { return filepath.Join(s.dir, name+".json") }
func (s *Service) save() error {
	s.display = nil
	b, e := json.Marshal(s.state)
	if e != nil {
		return e
	}
	return atomic(s.path("state"), b)
}
func (s *Service) expired() bool {
	now := time.Now().Unix()
	return s.index.Expires <= now || s.security.Expires <= now
}
func (s *Service) instances(c, id string) ([]domain.PluginInstallation, error) {
	all, e := s.repo.ListPluginInstallations(context.Background())
	return slices.DeleteFunc(all, func(v domain.PluginInstallation) bool { return v.Category != c || v.PluginID != id }), e
}
func indexPlugin(list []Plugin, c, id string) Plugin {
	for _, p := range list {
		if p.Category == c && p.PluginID == id {
			return p
		}
	}
	return Plugin{}
}
func findVersion(p Plugin, version string) Version {
	for _, v := range p.Versions {
		if v.Version == version {
			return v
		}
	}
	return Version{Version: version}
}

type Identity struct {
	PluginID string `json:"plugin_id"`
	Version  string
	Binaries map[string]string
}

func identify(dir string) (Identity, error) {
	var m Identity
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		return m, e
	}
	if json.Unmarshal(b, &m) != nil || m.PluginID != filepath.Base(dir) || m.Version == "" {
		return m, fmt.Errorf("插件身份不匹配")
	}
	return m, nil
}
func fingerprint(dir string) (string, error) {
	c, e := trust.Scan(dir)
	if e != nil {
		return "", e
	}
	b, _ := json.Marshal(c)
	return trust.Digest(b), nil
}
func (s *Service) launchLocked(dir string) error {
	m, e := identify(dir)
	if e != nil {
		return e
	}
	category := filepath.Base(filepath.Dir(dir))
	p := indexPlugin(s.index.Plugins, category, m.PluginID)
	v := findVersion(p, m.Version)
	var keys []ed25519.PublicKey
	if p.ID != "" {
		keys = append(keys, trust.Public(p.AuthorKey))
	}
	status, e := trust.Verify(dir, keys)
	if e != nil {
		return e
	}
	if s.expired() {
		return fmt.Errorf("市场安全元数据已过期，需联网刷新")
	}
	if p.ID != "" {
		if msg := revoked(s.security.Rules, p, v, s.platform); msg != "" {
			return fmt.Errorf("%s", msg)
		}
		if status != "unsigned" {
			if (status == "official") != (p.Publisher == "xiaohei") {
				return fmt.Errorf("发布者与签名不符")
			}
			c, e := trust.Scan(dir)
			if e != nil {
				return e
			}
			digest := v.Tree[s.platform]
			if digest == "" {
				return fmt.Errorf("当前市场目录未收录已安装版本或平台，请先检查更新")
			}
			if digest != c.Files[m.Binaries[s.platform]] {
				return fmt.Errorf("插件入口文件与市场记录不一致，请核对来源或重装官方版本")
			}
			return nil
		}
	}
	if status == "unsigned" && s.state.Config.AllowLocal {
		hash, e := fingerprint(dir)
		if e == nil && s.state.Trust[category+"/"+m.PluginID] == hash {
			return nil
		}
	}
	return fmt.Errorf("未授信的本地插件，请先在插件市场核对来源")
}
func (s *Service) Launch(dir string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.launchLocked(dir)
}
func (s *Service) Configure(c Config) error {
	if !s.change.TryLock() {
		return domain.ErrUpdating
	}
	defer s.change.Unlock()
	if !slices.Contains([]string{"release", "beta"}, c.Channel) || !slices.Contains([]string{"auto", "github", "cnb"}, c.Index) || c.Keep < 1 || c.Keep > 10 || len(c.Mirrors) > 12 {
		return domain.ErrInvalidInput
	}
	seen := map[string]bool{"github": true, "cnb": true}
	for _, m := range c.Mirrors {
		if !safe.MatchString(m.ID) || seen[m.ID] || !secureURL(m.URL) {
			return domain.ErrInvalidInput
		}
		seen[m.ID] = true
	}
	for _, p := range c.Preferences {
		if !validPreference(p, seen) {
			return domain.ErrInvalidInput
		}
	}
	if !validPreference(c.Preference, seen) {
		return domain.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.state
	s.state.Config = c
	if !c.AllowLocal {
		s.state.Trust = map[string]string{}
	}
	if e := s.save(); e != nil {
		s.state = old
		return e
	}
	s.plans = map[string]Plan{}
	return nil
}
func validPreference(p Preference, seen map[string]bool) bool {
	return p.Mode == "" || p.Mode == "auto" || ((p.Mode == "only" || p.Mode == "prefer") && seen[p.Source])
}
func (s *Service) Approve(local, hash, confirmation string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.state.Config.AllowLocal || confirmation != "我接受运行此未签名插件的风险" || !localID.MatchString(local) {
		return domain.ErrInvalidInput
	}
	dir := filepath.Join(s.root, local)
	status, e := trust.Verify(dir, nil)
	if e != nil || status != "unsigned" {
		return domain.ErrInvalidInput
	}
	sum, e := fingerprint(dir)
	if e != nil || sum != hash {
		return domain.ErrInvalidInput
	}
	s.state.Trust[local] = sum
	if e = s.launchLocked(dir); e == nil {
		e = s.save()
	}
	if e != nil {
		delete(s.state.Trust, local)
	}
	return e
}
func (s *Service) Start(ctx context.Context) {
	go func() {
		s.CachedView()
		next := time.Time{}
		for {
			full := time.Now().After(next)
			if s.Refresh(ctx, full) && full {
				next = time.Now().Add(6 * time.Hour)
			}
			s.RefreshReviews(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(14*time.Minute + time.Duration(rand.IntN(120))*time.Second):
			}
		}
	}()
}
func (s *Service) Refresh(ctx context.Context, full bool) bool {
	if !s.refresh.TryLock() {
		return false
	}
	defer s.refresh.Unlock()
	s.mu.RLock()
	index := s.state.Config.Index
	s.mu.RUnlock()
	type reply struct {
		status   Status
		cat, sec Snapshot
		raw, rev []byte
	}
	q := make(chan reply, 2)
	count := 0
	for name, base := range map[string]string{"cnb": cnb, "github": github} {
		if index != "auto" && name != index {
			continue
		}
		count++
		go func() {
			start := time.Now()
			sub, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			a := reply{status: Status{Source: name, At: start.Unix()}}
			var e error
			a.rev, e = s.fetch(sub, base+"revoke.json", 1<<20, nil)
			if e == nil {
				a.sec, e = decode(a.rev, trust.Revoke, true)
			}
			if e == nil && full {
				a.raw, e = s.fetch(sub, base+"index.json", 8<<20, nil)
				if e == nil {
					a.cat, e = decode(a.raw, trust.Index, false)
				}
			}
			if e != nil {
				a.status.Error = e.Error()
			}
			a.status.Latency = time.Since(start).Milliseconds()
			a.status.Sequence = a.sec.Sequence
			q <- a
		}()
	}
	var replies []reply
	for range count {
		replies = append(replies, <-q)
	}
	s.change.Lock()
	defer s.change.Unlock()
	s.mu.Lock()
	if index != s.state.Config.Index {
		s.mu.Unlock()
		return false
	}
	s.state.Network = nil
	good, fresh := false, !full
	for i, a := range replies {
		if newer(a.sec, s.security, a.rev, s.rev) && atomic(s.path("security"), a.rev) == nil {
			s.rev, s.security = a.rev, a.sec
			good = true
		} else if a.status.Error == "" {
			replies[i].status.Error = "撤销信息过期、冲突或回退"
		}
	}
	for _, a := range replies {
		if full && a.status.Error == "" {
			if a.cat.MinSecurity <= s.security.Sequence && newer(a.cat, s.index, a.raw, s.raw) && atomic(s.path("index"), a.raw) == nil {
				s.raw, s.index = a.raw, a.cat
				fresh = true
			} else {
				a.status.Error = "目录过期、冲突或回退"
			}
		}
		s.state.Network = append(s.state.Network, a.status)
	}
	if good && fresh {
		s.state.LastCheck = time.Now().Unix()
	}
	_ = s.save()
	cat, rules := s.index, s.security.Rules
	s.mu.Unlock()
	for _, p := range cat.Plugins {
		m, e := identify(filepath.Join(s.root, p.Category, p.PluginID))
		if e != nil {
			continue
		}
		if reason := revoked(rules, p, findVersion(p, m.Version), s.platform); reason != "" {
			list, e := s.instances(p.Category, p.PluginID)
			if e == nil {
				s.host.Halt(list)
				log.Error().Str("plugin", p.ID).Msg("market revocation enforced")
			}
		}
	}
	s.CachedView()
	return good && fresh
}
