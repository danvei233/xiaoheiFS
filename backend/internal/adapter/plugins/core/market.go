package plugins

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"xiaoheiplay/internal/domain"
	v1 "xiaoheiplay/plugin/v1"
)

func (m *Manager) Stage(root, category, id, version string, data []byte, key ed25519.PublicKey) (string, error) {
	res, e := InstallPackage(root, "package.zip", bytes.NewReader(data), []ed25519.PublicKey{key})
	if e != nil {
		return "", e
	}
	if res.Category != category || res.PluginID != id || res.Manifest.Version != version || len(res.Manifest.Binaries) != 1 || res.SignatureStatus == domain.PluginSignatureUnsigned {
		return "", fmt.Errorf("安装包与目标不符")
	}
	entry, e := ResolveEntry(res.PluginDir, res.Manifest)
	if e != nil {
		return "", e
	}
	return res.PluginDir, os.Chmod(entry.EntryPath, 0755)
}
func (m *Manager) Halt(list []domain.PluginInstallation) {
	for _, inst := range list {
		m.stopInstallation(inst.Category, inst.PluginID, inst.InstanceID)
	}
}
func (m *Manager) Resume(list []domain.PluginInstallation) error {
	for _, inst := range list {
		if !inst.Enabled {
			continue
		}
		cfg, e := m.decryptConfig(inst.ConfigCipher)
		if e != nil {
			return fmt.Errorf("无法读取实例配置")
		}
		if cfg == "" {
			cfg = "{}"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		_, e = m.runtime.start(ctx, inst.Category, inst.PluginID, inst.InstanceID, cfg)
		rp, ok := m.runtime.GetRunning(inst.Category, inst.PluginID, inst.InstanceID)
		if !ok || e != nil {
			cancel()
			return fmt.Errorf("插件握手失败")
		}
		result, e := rp.core.Health(ctx, &v1.HealthCheckRequest{InstanceId: inst.InstanceID})
		cancel()
		if e != nil || result.GetStatus() != v1.HealthStatus_HEALTH_STATUS_OK {
			return fmt.Errorf("插件健康检查失败")
		}
	}
	return nil
}
func (m *Manager) Running(category, id, instance string) bool {
	_, ok := m.runtime.GetRunning(category, id, instance)
	return ok
}
func (m *Manager) Root() string { return filepath.Clean(m.baseDir) }

// ExclusiveSwitch prevents legacy admin mutations and lazy starts from racing
// the two directory renames. Health checks use the already-held launch gate.
func (m *Manager) ExclusiveSwitch() func() {
	m.adminGate.Lock()
	m.runtime.launch.Lock()
	return func() { m.runtime.launch.Unlock(); m.adminGate.Unlock() }
}
