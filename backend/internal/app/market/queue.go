package market

import (
	"context"
	"regexp"
	"slices"
	"time"

	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

var tokenPattern = regexp.MustCompile("^[a-f0-9]{32}$")

// Persist only the confirmed target. Rebuild sources from the signed catalog
// at execution time, including after restart. Never replay a persisted URL.
type intent struct {
	Current, Digest, Backup string
	Preference              Preference
	Instances, Active       int
}

func cloneJobs(src []Job) []Job {
	dst := slices.Clone(src)
	for i := range dst {
		dst[i].Failures = slices.Clone(dst[i].Failures)
	}
	return dst
}

func (s *Service) Begin(token string) (Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.state.History {
		if j.ID == token {
			return j, nil
		}
	}
	p, ok := s.plans[token]
	if !ok || p.Sequence != s.index.Sequence || p.Security != s.security.Sequence || s.expired() || time.Now().Unix() >= p.Until || s.state.Config.Preferences[p.ID].Locked {
		return Job{}, domain.ErrMarketPlanExpired
	}
	if len(s.state.Pending) >= 20 {
		return Job{}, domain.ErrUpdating
	}
	at := 0
	for _, j := range s.state.History {
		if j.Ended == 0 {
			if j.Plugin == p.ID {
				return Job{}, domain.ErrUpdating
			}
			at++
		}
	}
	j := Job{ID: token, Plugin: p.ID, Version: p.Version, Size: p.Size, Phase: "排队", Started: time.Now().Unix()}
	if s.state.Pending == nil {
		s.state.Pending = make(map[string]intent)
	}
	s.state.Pending[token] = intent{p.Current, p.Digest, p.Backup, p.preference, p.Instances, p.Active}
	prev := s.state.History
	s.state.History = slices.Insert(slices.Clone(prev), at, j)
	if len(s.state.History) > 50 {
		s.state.History = s.state.History[:50]
	}
	if e := s.save(); e != nil {
		s.state.History = prev
		delete(s.state.Pending, token)
		return Job{}, e
	}
	delete(s.plans, token)
	s.nextLocked()
	return j, nil
}

// One worker owns the first row. Completed rows follow all queued jobs.
func (s *Service) nextLocked() {
	if s.cancel != nil {
		return
	}
	ctx := s.lifetime
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return
	}
	i := slices.IndexFunc(s.state.History, func(j Job) bool { return j.Ended == 0 })
	if i < 0 {
		return
	}
	j := s.state.History[i]
	if i > 0 {
		copy(s.state.History[1:i+1], s.state.History[:i])
		s.state.History[0] = j
	}
	sub, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.state.History[0].Phase = "准备"
	go s.execute(sub, cancel, j)
}

func (s *Service) execute(ctx context.Context, cancel context.CancelFunc, j Job) {
	defer cancel()
	shared.PluginEvent(s.repo, "update.started", j.Plugin, "开始处理版本 "+j.Version)
	s.mu.Lock()
	in := s.state.Pending[j.ID]
	p, e := s.planLocked(j.Plugin, j.Version, in.Backup, in.Preference)
	delete(s.plans, p.Token)
	p.Token = j.ID
	var plugin Plugin
	for _, candidate := range s.index.Plugins {
		if candidate.ID == j.Plugin {
			plugin = candidate
			break
		}
	}
	s.mu.Unlock()
	if e == nil && (in.Digest != p.Digest || p.Current != in.Current || p.Instances != in.Instances || p.Active != in.Active || !tokenPattern.MatchString(j.ID)) {
		e = domain.ErrMarketTargetChanged
	}
	if e == nil {
		e = s.run(ctx, plugin, p)
	}
	s.mu.Lock()
	job := &s.state.History[0]
	switching := job.Phase == "切换"
	job.Ended = time.Now().Unix()
	job.Phase = "完成"
	event := "update.completed"
	if e != nil {
		job.Error = e.Error()
		job.Phase = "失败"
		event = "update.failed"
		if !switching && s.lifetime != nil && s.lifetime.Err() != nil {
			job.Phase = "排队"
			job.Ended = 0
			job.Error = ""
			event = "update.paused"
		} else if ctx.Err() != nil && !switching {
			job.Phase = "已取消"
			job.Error = ""
			event = "update.cancelled"
		}
	}
	phase := job.Phase
	if job.Ended > 0 {
		delete(s.state.Pending, j.ID)
		s.orderLocked()
	}
	saveErr := s.save()
	s.cancel = nil
	s.nextLocked()
	s.mu.Unlock()
	shared.PluginEvent(s.repo, event, j.Plugin, "版本 "+j.Version+" "+phase+"，任务 "+j.ID)
	if saveErr != nil {
		shared.PluginEvent(s.repo, "history.failed", j.Plugin, "任务记录写入失败")
	}
}

func (s *Service) Cancel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.state.History {
		j := &s.state.History[i]
		if j.ID != id || j.Ended != 0 || j.Phase == "切换" {
			continue
		}
		if i == 0 && s.cancel != nil {
			s.cancel()
			return nil
		}
		old := *j
		in := s.state.Pending[id]
		j.Phase = "已取消"
		j.Ended = time.Now().Unix()
		delete(s.state.Pending, id)
		if err := s.save(); err != nil {
			*j = old
			s.state.Pending[id] = in
			return err
		}
		s.orderLocked()
		return nil
	}
	return domain.ErrInvalidInput
}

func (s *Service) orderLocked() {
	slices.SortStableFunc(s.state.History, func(a, b Job) int {
		if a.Ended == 0 && b.Ended > 0 {
			return -1
		}
		if a.Ended > 0 && b.Ended == 0 {
			return 1
		}
		return 0
	})
}
