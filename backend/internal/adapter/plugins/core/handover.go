package plugins

import (
	"context"
	"fmt"
	"strings"
	"time"
	"xiaoheiplay/internal/domain"
	v1 "xiaoheiplay/plugin/v1"
)

// WarmSwitch starts a separate runtime under the staged, signed directory.
// No production client is replaced until the journal has committed.
func (m *Manager) WarmSwitch(ctx context.Context, root string, list []domain.PluginInstallation) (validate func() error, finish func(bool), err error) {
	next := NewRuntime(root)
	next.children = m.runtime.children
	next.policy = m.runtime.policy
	previous := map[string]*runningPlugin{}
	stop := func() {
		for k := range next.running {
			next.stopAt(k)
		}
	}
	defer func() {
		if err != nil {
			stop()
		}
	}()
	start := func(k, cat, id, instance, owner, cipher string) error {
		raw, e := m.decryptConfig(cipher)
		if e != nil {
			return fmt.Errorf("无法读取实例配置")
		}
		if raw == "" {
			raw = "{}"
		}
		sub, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if _, e = next.startAt(sub, k, cat, id, instance, owner, raw); e != nil {
			return fmt.Errorf("新版本启动或初始化失败，原进程保留")
		}
		rp := next.running[k]
		rp.configCipher = cipher
		h, e := rp.core.Health(sub, &v1.HealthCheckRequest{InstanceId: instance})
		if e != nil || h.GetStatus() != v1.HealthStatus_HEALTH_STATUS_OK {
			return fmt.Errorf("新版本健康检查失败，原进程保留")
		}
		return nil
	}
	// Snapshot the running goods clients, including their encrypted per-goods config.
	snapshot := func() map[string]*runningPlugin {
		m.goodsMu.Lock()
		defer m.goodsMu.Unlock()
		m.runtime.mu.Lock()
		defer m.runtime.mu.Unlock()
		result := map[string]*runningPlugin{}
		for k, r := range m.runtime.running {
			for _, i := range list {
				if r.category == i.Category && r.pluginID == i.PluginID && r.owner == i.InstanceID {
					result[k] = r
					break
				}
			}
		}
		return result
	}
	previous = snapshot()
	for _, i := range list {
		if !i.Enabled {
			continue
		}
		if e := start(next.key(i.Category, i.PluginID, i.InstanceID), i.Category, i.PluginID, i.InstanceID, i.InstanceID, i.ConfigCipher); e != nil {
			return nil, nil, e
		}
		for k, r := range previous {
			if strings.HasPrefix(k, "goods:") && r.owner == i.InstanceID {
				if e := start(k, r.category, r.pluginID, r.instanceID, r.owner, r.configCipher); e != nil {
					return nil, nil, e
				}
			}
		}
	}
	validate = func() error {
		current := snapshot()
		if len(current) != len(previous) {
			return fmt.Errorf("运行实例在预热时变化，请重试")
		}
		for k, r := range previous {
			if current[k] != r {
				return fmt.Errorf("实例配置在预热时变化，请重试")
			}
		}
		for _, r := range next.running {
			if r.exited() {
				return fmt.Errorf("预热进程已退出")
			}
		}
		return nil
	}
	finish = func(commit bool) {
		if !commit {
			stop()
			return
		}
		m.runtime.mu.Lock()
		for k := range previous {
			delete(m.runtime.running, k)
		}
		for k, r := range next.running {
			m.runtime.running[k] = r
		}
		m.runtime.mu.Unlock()
		for _, old := range previous {
			go old.drain()
		}
	}
	return validate, finish, nil
}

func (r *runningPlugin) drain() {
	if r.cancelHB != nil {
		r.cancelHB()
	}
	// Allow a client already handed to an adapter to start its RPC.
	time.Sleep(time.Second)
	until := time.Now().Add(100 * time.Second)
	for r.inflight != nil && r.inflight.Load() > 0 && time.Now().Before(until) {
		time.Sleep(100 * time.Millisecond)
	}
	r.shutdown()
}
