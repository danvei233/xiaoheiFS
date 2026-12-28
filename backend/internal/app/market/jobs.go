package market

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/rs/zerolog/log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"time"
	"xiaoheiplay/internal/domain"
	trust "xiaoheiplay/internal/pkg/plugintrust"
	"xiaoheiplay/internal/pkg/upgrader"
)

var localID = regexp.MustCompile(`^[a-z0-9_]+/[a-z0-9_]+$`)

func random() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

type Job struct {
	ID, Plugin, Version, Phase, Source, Error string
	Bytes, Size, Started, Ended               int64
	Failures                                  []string
}
type Plan struct {
	Token, ID, Version, Platform, Current, Action, Backup, Signature, Digest string
	Sequence, Security, Until, Size                                          int64
	Sources                                                                  []Source
	Instances, Active                                                        int
}
type Backup struct {
	ID, Version string
	Date        int64
}
type Entry struct {
	Plugin
	Current, Latest, Newest, Signature, Warning string
	Update                                      bool
	Backups                                     []Backup
	Revoked                                     map[string]string
}
type Local struct{ ID, Version, Hash, Status string }
type View struct {
	Config                                 Config
	Platform, Host                         string
	LastCheck, Sequence, Security, Expires int64
	Network                                []Status
	Items                                  []Entry
	Local                                  []Local
	Jobs                                   []Job
}

func (s *Service) backups(p Plugin) []Backup {
	dir := filepath.Join(s.dir, "backups", p.ID)
	dirs, _ := os.ReadDir(dir)
	var list []Backup
	for _, d := range dirs {
		if !d.IsDir() || len(d.Name()) != 32 {
			continue
		}
		m, e := identify(filepath.Join(dir, d.Name(), p.Category, p.PluginID))
		if e == nil {
			if st, e := d.Info(); e == nil {
				list = append(list, Backup{d.Name(), m.Version, st.ModTime().Unix()})
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Date > list[j].Date })
	return list
}
func (s *Service) Jobs() []Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.state.History)
}
func (s *Service) CachedView() View {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.displayMu.Lock()
	defer s.displayMu.Unlock()
	if s.display == nil {
		v := s.viewLocked()
		s.display = &v
	}
	v := *s.display
	v.Jobs = slices.Clone(s.state.History)
	return v
}
func (s *Service) View() View {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.viewLocked()
}
func (s *Service) viewLocked() View {
	cfg := s.state.Config
	view := View{Config: cfg, Platform: s.platform, Host: s.hostVersion, LastCheck: s.state.LastCheck, Network: s.state.Network, Sequence: s.index.Sequence, Security: s.security.Sequence, Expires: min(s.index.Expires, s.security.Expires), Jobs: slices.Clone(s.state.History), Items: []Entry{}}
	for _, p := range s.index.Plugins {
		dir := filepath.Join(s.root, p.Category, p.PluginID)
		item := Entry{Plugin: p, Backups: s.backups(p), Revoked: map[string]string{}}
		if m, e := identify(dir); e == nil {
			item.Current = m.Version
			item.Signature, _ = trust.Verify(dir, []ed25519.PublicKey{trust.Public(p.AuthorKey)})
			if e = s.launchLocked(dir); e != nil {
				item.Warning = e.Error()
			}
		}
		pref := cfg.Preferences[p.ID]
		for _, v := range p.Versions {
			if msg := revoked(s.security.Rules, p, v, s.platform); msg != "" {
				item.Revoked[v.Version] = msg
				continue
			}
			if !allowed(v.Version, cfg.Channel) {
				continue
			}
			if item.Newest == "" || parse(v.Version).GreaterThan(parse(item.Newest)) {
				item.Newest = v.Version
			}
			if compatible(p, s.hostVersion, s.platform, cfg.Channel, v) && (item.Latest == "" || parse(v.Version).GreaterThan(parse(item.Latest))) {
				item.Latest = v.Version
			}
		}
		item.Update = !p.Withdrawn && !pref.Locked && item.Latest != pref.Skip && item.Latest != "" && parse(item.Current) != nil && parse(item.Latest).GreaterThan(parse(item.Current))
		view.Items = append(view.Items, item)
	}
	paths, _ := filepath.Glob(filepath.Join(s.root, "*", "*", "manifest.json"))
	for _, f := range paths {
		dir := filepath.Dir(f)
		m, e := identify(dir)
		if e != nil {
			continue
		}
		id := filepath.Base(filepath.Dir(dir)) + "/" + m.PluginID
		if !localID.MatchString(id) {
			continue
		}
		st, _ := trust.Verify(dir, nil)
		if st == "unsigned" {
			hash, e := fingerprint(dir)
			if e == nil {
				if s.state.Trust[id] == hash && cfg.AllowLocal {
					st = "approved"
				}
				view.Local = append(view.Local, Local{id, m.Version, hash, st})
			}
		}
	}
	return view
}
func (s *Service) Plan(id, version, backup string, pref Preference) (Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Unix()
	for k, v := range s.plans {
		if now >= v.Until {
			delete(s.plans, k)
		}
	}
	if len(s.plans) > 128 || s.expired() {
		return Plan{}, fmt.Errorf("请稍后重试或刷新市场安全信息")
	}
	cfg := s.state.Config
	for _, p := range s.index.Plugins {
		if p.ID != id {
			continue
		}
		v := findVersion(p, version)
		if p.Withdrawn || cfg.Preferences[id].Locked || !compatible(p, s.hostVersion, s.platform, cfg.Channel, v) {
			return Plan{}, fmt.Errorf("版本不兼容、已下架或已锁定")
		}
		if reason := revoked(s.security.Rules, p, v, s.platform); reason != "" {
			return Plan{}, fmt.Errorf("%s", reason)
		}
		a := v.Platforms[s.platform]
		req := Plan{Token: random(), Action: "安装", ID: id, Version: version, Platform: s.platform, Size: a.Size, Sequence: s.index.Sequence, Security: s.security.Sequence, Until: now + 300, Digest: a.SHA256, Signature: a.KeyID}
		dir := filepath.Join(s.root, p.Category, p.PluginID)
		if m, e := identify(dir); e == nil {
			req.Current = m.Version
			req.Action = "升级"
			if parse(m.Version) == nil || parse(version).LessThan(parse(m.Version)) {
				req.Action = "降级"
			}
			if m.Version == version {
				req.Action = "重装"
			}
		} else if !os.IsNotExist(e) {
			return Plan{}, fmt.Errorf("本地目录冲突")
		}
		list, e := s.instances(p.Category, p.PluginID)
		if e != nil {
			return Plan{}, e
		}
		req.Instances = len(list)
		for _, i := range list {
			if i.Enabled {
				req.Active++
			}
		}
		if backup != "" {
			if !slices.ContainsFunc(s.backups(p), func(b Backup) bool { return b.ID == backup && b.Version == version }) {
				return Plan{}, domain.ErrInvalidInput
			}
			req.Action = "回滚"
			req.Backup = backup
			req.Size = 0
		} else {
			if pref.Mode != "" && pref.Mode != "auto" && pref.Mode != "prefer" && pref.Mode != "only" {
				return Plan{}, domain.ErrInvalidInput
			}
			req.Sources, e = choose(a, cfg, cfg.Preferences[id], pref)
			if e != nil {
				return Plan{}, e
			}
		}
		s.plans[req.Token] = req
		return req, nil
	}
	return Plan{}, domain.ErrInvalidInput
}
func (s *Service) Begin(token string) (Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.state.History {
		if j.ID == token {
			return j, nil
		}
	}
	plan, ok := s.plans[token]
	if !ok || plan.Sequence != s.index.Sequence || plan.Security != s.security.Sequence || s.expired() || time.Now().Unix() >= plan.Until {
		return Job{}, fmt.Errorf("计划已失效，请重新预览")
	}
	if s.cancel != nil {
		return Job{}, domain.ErrUpdating
	}
	var p Plugin
	for _, entry := range s.index.Plugins {
		if entry.ID == plan.ID {
			p = entry
		}
	}
	if p.ID == "" || s.state.Config.Preferences[p.ID].Locked {
		return Job{}, domain.ErrInvalidInput
	}
	j := Job{ID: token, Plugin: plan.ID, Phase: "准备", Version: plan.Version, Size: plan.Size, Started: time.Now().Unix()}
	s.state.History = append([]Job{j}, s.state.History...)
	if len(s.state.History) > 50 {
		s.state.History = s.state.History[:50]
	}
	if e := s.save(); e != nil {
		s.state.History = s.state.History[1:]
		return Job{}, e
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go func() {
		defer cancel()
		e := s.run(ctx, p, plan)
		s.mu.Lock()
		defer s.mu.Unlock()
		job := &s.state.History[0]
		job.Phase = "完成"
		job.Ended = time.Now().Unix()
		if e != nil {
			job.Phase = "失败"
			job.Error = e.Error()
		}
		s.cancel = nil
		_ = s.save()
	}()
	return j, nil
}
func (s *Service) Cancel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil || s.state.History[0].ID != id || s.state.History[0].Phase == "切换" {
		return domain.ErrInvalidInput
	}
	s.cancel()
	return nil
}
func (s *Service) download(ctx context.Context, plan Plan) ([]byte, error) {
	for _, src := range plan.Sources {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		s.mu.Lock()
		s.state.History[0].Phase = "下载"
		s.state.History[0].Source = src.ID
		s.state.History[0].Bytes = 0
		s.mu.Unlock()
		data, e := s.fetch(ctx, src.URL, plan.Size, func(n int64) { s.mu.Lock(); s.state.History[0].Bytes = n; s.mu.Unlock() })
		if e == nil && int64(len(data)) == plan.Size && trust.Digest(data) == plan.Digest {
			return data, nil
		}
		if e == nil {
			e = fmt.Errorf("文件大小或 SHA256 不符")
		}
		s.mu.Lock()
		j := &s.state.History[0]
		j.Failures = append(j.Failures, src.ID+" "+e.Error())
		s.mu.Unlock()
	}
	return nil, fmt.Errorf("下载失败，请检查来源或重新选源")
}

type journal struct {
	ID, Category, Plugin, Token string
	Existing                    bool
	Instances                   []domain.PluginInstallation
}

func (s *Service) recover() error {
	if len(s.state.History) > 0 && s.state.History[0].Ended == 0 {
		j := &s.state.History[0]
		j.Ended = time.Now().Unix()
		j.Phase = "中断"
		j.Error = "服务重启，重新核对后重试"
		if e := s.save(); e != nil {
			return e
		}
	}
	data, e := os.ReadFile(s.path("journal"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var j journal
	if json.Unmarshal(data, &j) != nil || !localID.MatchString(j.Category+"/"+j.Plugin) || !regexp.MustCompile(`^[a-z0-9_]+\.[a-z0-9_]+$`).MatchString(j.ID) || !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(j.Token) {
		return fmt.Errorf("安装记录无效")
	}
	return s.restore(j)
}
func (s *Service) restore(j journal) error {
	live := filepath.Join(s.root, j.Category, j.Plugin)
	old := filepath.Join(s.dir, "backups", j.ID, j.Token, j.Category, j.Plugin)
	if _, e := os.Stat(old); e == nil || !j.Existing {
		if _, e = os.Stat(live); e == nil {
			if e = os.Rename(live, filepath.Join(s.dir, "failed-"+j.Token)); e != nil {
				return e
			}
		}
		if j.Existing {
			if e = os.Rename(old, live); e != nil {
				return e
			}
		}
		if len(j.Instances) == 0 {
			if _, err := s.repo.GetPluginInstallation(context.Background(), j.Category, j.Plugin, "default"); err == nil {
				if err = s.repo.DeletePluginInstallation(context.Background(), j.Category, j.Plugin, "default"); err != nil {
					return err
				}
			}
		}
	}
	return os.Remove(s.path("journal"))
}
func (s *Service) run(ctx context.Context, p Plugin, plan Plan) error {
	temp, e := os.MkdirTemp(s.dir, "stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	staged := filepath.Join(temp, p.Category, p.PluginID)
	if plan.Backup != "" {
		from := filepath.Join(s.dir, "backups", p.ID, plan.Backup, p.Category, p.PluginID)
		if e = os.CopyFS(staged, os.DirFS(from)); e != nil {
			return e
		}
	} else {
		b, err := s.download(ctx, plan)
		if err != nil {
			return err
		}
		s.mu.Lock()
		s.state.History[0].Phase = "校验"
		s.mu.Unlock()
		staged, e = s.host.Stage(temp, p.Category, p.PluginID, plan.Version, b, trust.Public(p.AuthorKey))
		if e != nil {
			return fmt.Errorf("解包或验签失败：%w", e)
		}
	}
	if _, e = trust.Verify(staged, []ed25519.PublicKey{trust.Public(p.AuthorKey)}); e != nil {
		return e
	}
	s.change.Lock()
	defer s.change.Unlock()
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	lock, e := upgrader.Acquire(upgrader.Dir(exe))
	if e != nil {
		return e
	}
	defer lock.Unlock()
	s.mu.Lock()
	if s.security.Sequence != plan.Security || s.index.Sequence != plan.Sequence || s.state.Config.Preferences[p.ID].Locked || ctx.Err() != nil {
		s.mu.Unlock()
		return fmt.Errorf("计划已变更或取消")
	}
	s.state.History[0].Phase = "切换"
	keep := s.state.Config.Keep
	s.mu.Unlock()
	release := s.host.ExclusiveSwitch()
	defer release()
	if e = s.Launch(staged); e != nil {
		return e
	}
	list, e := s.instances(p.Category, p.PluginID)
	if e != nil {
		return e
	}
	active := 0
	for _, i := range list {
		if i.Enabled {
			active++
		}
	}
	if len(list) != plan.Instances || active != plan.Active {
		return fmt.Errorf("受影响的实例已变化")
	}
	live := filepath.Join(s.root, p.Category, p.PluginID)
	if e = os.MkdirAll(filepath.Dir(live), 0755); e != nil {
		return e
	}
	cat, err := os.Lstat(filepath.Dir(live))
	if err != nil || !cat.IsDir() {
		return fmt.Errorf("分类目录异常")
	}
	old := filepath.Join(s.dir, "backups", p.ID, plan.Token, p.Category, p.PluginID)
	j := journal{p.ID, p.Category, p.PluginID, plan.Token, plan.Current != "", list}
	if j.Existing {
		m, err := identify(live)
		if err != nil || m.Version != plan.Current {
			return fmt.Errorf("本地版本发生变化")
		}
		if e = os.MkdirAll(filepath.Dir(old), 0700); e != nil {
			return e
		}
		b, _ := json.Marshal(list)
		if e = atomic(filepath.Join(filepath.Dir(filepath.Dir(old)), "instances.json"), b); e != nil {
			return e
		}
	} else if _, err := os.Lstat(live); !os.IsNotExist(err) {
		return fmt.Errorf("目录冲突")
	}
	b, _ := json.Marshal(j)
	if e = atomic(s.path("journal"), b); e != nil {
		return e
	}
	s.host.Halt(list)
	rollback := func(reason error) error {
		s.host.Halt(list)
		if err := s.restore(j); err != nil {
			return fmt.Errorf("切换失败（%w），恢复文件失败（%w），请核对安装日志", reason, err)
		}
		if active > 0 {
			if err := s.host.Resume(list); err != nil {
				s.host.Halt(list)
				return fmt.Errorf("切换失败（%w），原版文件已就位但未恢复运行（%w），请核对原版签名与健康状态", reason, err)
			}
		}
		return reason
	}
	if j.Existing {
		if e = os.Rename(live, old); e != nil {
			return rollback(e)
		}
	}
	if e = os.Rename(staged, live); e != nil {
		return rollback(e)
	}
	if len(list) == 0 {
		status, _ := trust.Verify(live, []ed25519.PublicKey{trust.Public(p.AuthorKey)})
		e = s.repo.UpsertPluginInstallation(ctx, &domain.PluginInstallation{Category: p.Category, PluginID: p.PluginID, InstanceID: "default", SignatureStatus: domain.PluginSignatureStatus(status)})
	} else {
		e = s.host.Resume(list)
	}
	if e != nil {
		return rollback(e)
	}
	if e = os.Remove(s.path("journal")); e != nil {
		return rollback(e)
	}
	if len(list) > 0 {
		status, _ := trust.Verify(live, []ed25519.PublicKey{trust.Public(p.AuthorKey)})
		if err := s.repo.UpdatePluginSignatureStatus(ctx, p.Category, p.PluginID, domain.PluginSignatureStatus(status)); err != nil {
			log.Error().Err(err).Msg("refresh installed plugin status")
		}
	}
	for i, b := range s.backups(p) {
		if i >= keep {
			_ = os.RemoveAll(filepath.Join(s.dir, "backups", p.ID, b.ID))
		}
	}
	return nil
}

// Summary is used by the admin sidebar. Avoid hashing executables or doing
// network I/O on page navigation. Installation and launch still recheck bytes.
type Summary struct {
	Updates, Revoked int
	Expired          bool
}

func (s *Service) Summary() Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	summary := Summary{Expired: s.expired()}
	for _, p := range s.index.Plugins {
		m, err := identify(filepath.Join(s.root, p.Category, p.PluginID))
		if err != nil {
			continue
		}
		if revoked(s.security.Rules, p, findVersion(p, m.Version), s.platform) != "" {
			summary.Revoked++
			continue
		}
		pref := s.state.Config.Preferences[p.ID]
		if p.Withdrawn || pref.Locked || parse(m.Version) == nil {
			continue
		}
		latest := m.Version
		for _, v := range p.Versions {
			if compatible(p, s.hostVersion, s.platform, s.state.Config.Channel, v) && parse(v.Version).GreaterThan(parse(latest)) && revoked(s.security.Rules, p, v, s.platform) == "" {
				latest = v.Version
			}
		}
		if latest != m.Version && latest != pref.Skip {
			summary.Updates++
		}
	}
	return summary
}

func (s *Service) InvalidateView() {
	s.mu.Lock()
	s.display = nil
	s.mu.Unlock()
}
