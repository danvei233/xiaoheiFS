package plugins

import (
	"context"
	"time"
	"xiaoheiplay/internal/app/shared"
)

type retryState struct {
	next  time.Time
	delay time.Duration
}

func (m *Manager) StartEnabled(ctx context.Context) {
	if m.repo == nil {
		return
	}
	retries := map[string]retryState{}
	m.recoverEnabled(ctx, retries)
	if ctx.Done() != nil {
		go func() {
			ticker := time.NewTicker(15 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					m.recoverEnabled(ctx, retries)
				}
			}
		}()
	}
}

func (m *Manager) recoverEnabled(ctx context.Context, retries map[string]retryState) {
	// Serialize recovery with explicit disables and market handovers.
	if !m.adminGate.TryLock() {
		return
	}
	defer m.adminGate.Unlock()
	list, err := m.repo.ListPluginInstallations(ctx)
	if err != nil {
		if ctx.Err() == nil {
			shared.PluginEvent(m.repo, "recovery.failed", "runtime", "无法读取插件启用状态")
		}
		return
	}
	for _, i := range list {
		id := i.Category + "/" + i.PluginID + "/" + i.InstanceID
		if !i.Enabled {
			delete(retries, id)
			continue
		}
		st, seen := retries[id]
		if m.Running(i.Category, i.PluginID, i.InstanceID) {
			if seen && st.delay > 0 {
				shared.PluginEvent(m.repo, "recovered", id, "插件已恢复运行")
			}
			retries[id] = retryState{}
			continue
		}
		if time.Now().Before(st.next) || ctx.Err() != nil {
			continue
		}
		cfg, e := m.decryptConfig(i.ConfigCipher)
		reason := "配置解密失败"
		if e == nil {
			if cfg == "" {
				cfg = "{}"
			}
			reason = "验签或进程启动失败"
			_, e = m.runtime.Start(ctx, i.Category, i.PluginID, i.InstanceID, cfg)
		}
		if e == nil {
			if seen {
				shared.PluginEvent(m.repo, "recovered", id, "插件已自动恢复运行")
			}
			retries[id] = retryState{next: time.Now().Add(15 * time.Second)}
			continue
		}
		st.delay = min(5*time.Minute, max(15*time.Second, 2*st.delay))
		st.next = time.Now().Add(st.delay)
		retries[id] = st
		shared.PluginEvent(m.repo, "start.failed", id, reason+"，将在 "+st.delay.String()+" 后重试")
	}
}
