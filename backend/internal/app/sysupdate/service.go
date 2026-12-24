package sysupdate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/release"
	"xiaoheiplay/internal/pkg/upgrader"
)

// Version is injected by the release build. Development builds never self-install.
var Version = "dev"

type Settings struct {
	Source  string `json:"source" validate:"required,oneof=auto github cnb"`
	Channel string `json:"channel" validate:"required,oneof=release beta"`
	Auto    bool   `json:"auto"`
}
type Snapshot struct {
	Current, OS, Arch, Blocked, Hint string
	Settings                         Settings
	Checked                          time.Time
	Available, Checking, Running     bool
	Latest                           *release.Version
	Sources                          []release.Status
	Job                              *upgrader.Job
	Received, Total                  int64
	History                          []upgrader.Job
	Rollbacks                        []upgrader.Job
}
type Service struct {
	mu             sync.Mutex
	view           Snapshot
	exe, addr, dir string
	shutdown       func()
}

func New(addr string, shutdown func()) *Service {
	exe, _ := os.Executable()
	s := &Service{exe: exe, addr: addr, dir: upgrader.Dir(exe), shutdown: shutdown}
	v := &s.view
	v.Current = Version
	v.OS = runtime.GOOS
	v.Arch = runtime.GOARCH
	v.Settings = Settings{"auto", "release", true}
	var cfg Settings
	if upgrader.Read(filepath.Join(s.dir, "settings.json"), &cfg) == nil && valid(cfg) {
		v.Settings = cfg
	}
	v.Blocked = upgrader.Blocked(exe)
	if v.Blocked == "" && (release.Parse(Version) == nil || release.Key() == nil) {
		v.Blocked = "当前构建没有正式版本号或可信公钥，请先手动安装签名发行版"
	}
	return s
}
func valid(cfg Settings) bool {
	return (cfg.Source == "auto" || cfg.Source == "github" || cfg.Source == "cnb") && (cfg.Channel == "release" || cfg.Channel == "beta")
}
func (s *Service) Start(ctx context.Context) {
	t := time.NewTicker(6 * time.Hour)
	defer t.Stop()
	for {
		s.mu.Lock()
		auto := s.view.Settings.Auto
		s.mu.Unlock()
		if auto {
			s.Check()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
func (s *Service) Status() Snapshot {
	s.mu.Lock()
	v := s.view
	if v.Job != nil {
		j := *v.Job
		v.Job = &j
	}
	s.mu.Unlock()
	v.History = upgrader.Status(s.dir)
	if len(v.History) > 0 {
		disk := v.History[0]
		if !v.Running {
			v.Job = &disk
			v.Running = upgrader.Busy(s.dir)
		} else if v.Job != nil && disk.ID == v.Job.ID && disk.State == "failed" && !upgrader.Busy(s.dir) {
			// A service manager may have refused restart, leaving this process alive.
			s.mu.Lock()
			if s.view.Job != nil && s.view.Job.ID == disk.ID {
				s.view.Running = false
				s.view.Job = &disk
			}
			s.mu.Unlock()
			v.Running = false
			v.Job = &disk
		}
	}
	for _, j := range v.History {
		if j.State == "success" && j.From != Version && upgrader.HasBackup(s.dir, j.ID) {
			v.Rollbacks = append(v.Rollbacks, j)
		}
	}
	return v
}
func (s *Service) Configure(c Settings) error {
	if !valid(c) {
		return domain.ErrInvalidInput
	}
	s.mu.Lock()
	if s.view.Running || s.view.Checking || upgrader.Busy(s.dir) {
		s.mu.Unlock()
		return domain.ErrUpdating
	}
	if e := upgrader.Ensure(s.dir); e != nil {
		s.mu.Unlock()
		return e
	}
	if e := upgrader.Write(filepath.Join(s.dir, "settings.json"), c); e != nil {
		s.mu.Unlock()
		return e
	}
	s.view.Settings = c
	s.view.Latest = nil
	s.view.Available = false
	s.view.Hint = ""
	s.view.Sources = nil
	s.view.Checked = time.Time{}
	s.mu.Unlock()
	return s.Check()
}
func (s *Service) Check() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.view.Running || s.view.Checking {
		return domain.ErrUpdating
	}
	s.view.Checking = true
	cfg := s.view.Settings
	go func() {
		versions, states := release.Discover(context.Background(), release.Providers(cfg.Source), cfg.Channel)
		s.mu.Lock()
		defer s.mu.Unlock()
		v := &s.view
		v.Checked = time.Now()
		v.Checking = false
		v.Sources = states
		v.Latest = nil
		v.Available = false
		v.Hint = ""
		current := release.Parse(Version)
		if len(versions) == 0 {
			v.Hint = "所选渠道暂无版本，请检查更新源状态"
			return
		}
		latest := versions[0]
		v.Latest = &latest
		if current == nil {
			return
		}
		next := release.Parse(latest.Tag)
		if current.GreaterThan(next) && cfg.Channel == "release" && current.Prerelease() != "" {
			v.Hint = "当前测试版高于最新正式版，请等待后续正式版，不会自动降级"
		}
		v.Available = next.GreaterThan(current)
		if v.Available && len(latest.Sources) == 0 {
			v.Hint = "该版本暂无匹配当前平台的签名安装包"
		}
	}()
	return nil
}
func (s *Service) Begin(admin int64, tag, backup string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := &s.view
	if v.Blocked != "" {
		return domain.ErrUpdateBlocked
	}
	if v.Checking || v.Running {
		return domain.ErrUpdating
	}
	var next release.Version
	if backup == "" {
		if !v.Available || v.Latest == nil || tag != v.Latest.Tag || len(v.Latest.Sources) == 0 || !release.Allowed(tag, v.Settings.Channel) || !release.Parse(tag).GreaterThan(release.Parse(Version)) {
			return domain.ErrRelease
		}
		next = *v.Latest
	} else {
		valid := false
		for _, j := range upgrader.Status(s.dir) {
			if j.ID == backup && j.State == "success" && j.From == tag && tag != Version && upgrader.HasBackup(s.dir, backup) {
				valid = true
				break
			}
		}
		if !valid {
			return domain.ErrInvalidInput
		}
	}
	lock, e := upgrader.Acquire(s.dir)
	if e != nil {
		return e
	}
	now := time.Now()
	j := upgrader.Job{ID: fmt.Sprintf("task-%d", now.UnixNano()), Started: now, From: Version, To: tag, State: "preparing", Admin: admin, Rollback: backup != ""}
	if e = os.Mkdir(filepath.Join(s.dir, j.ID), 0700); e != nil {
		lock.Unlock()
		return e
	}
	if e = upgrader.Save(s.dir, j); e != nil {
		lock.Unlock()
		return e
	}
	v.Running = true
	v.Job = &j
	v.Received = 0
	v.Total = 0
	go func() {
		defer lock.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 21*time.Minute)
		defer cancel()
		progress := func(stage, source string, n, total int64) {
			s.mu.Lock()
			defer s.mu.Unlock()
			j.State = stage
			j.Source = source
			v.Received = n
			v.Total = total
		}
		var data []byte
		var err error
		if backup != "" {
			data, _, err = upgrader.Backup(s.dir, backup)
		} else {
			data, err = next.Download(ctx, release.Key(), progress)
		}
		if err == nil {
			// Read the requested backup before rotating it.
			upgrader.Prune(s.dir)
			progress("backup", j.Source, v.Received, v.Total)
			err = upgrader.Prepare(s.exe, s.addr, j, data)
		}
		s.mu.Lock()
		if err != nil {
			v.Running = false
			j.State = "failed"
			j.Error = err.Error()
			_ = upgrader.Save(s.dir, j)
			s.mu.Unlock()
			return
		}
		j.State = "restarting"
		_ = upgrader.Save(s.dir, j)
		s.mu.Unlock()
		if !upgrader.Managed() {
			s.shutdown()
		}
	}()
	return nil
}
