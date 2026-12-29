package plugins

import (
	"context"
	"encoding/json"
	"slices"
	"time"
	appports "xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/pkg/provider"
	v1 "xiaoheiplay/plugin/v1"
)

// Query the isolated goods process, never the shared default plugin.
// Only the installed manifest can authorize disk shrink.
func (m *Manager) GoodsProvider(ctx context.Context, repo appports.GoodsTypeRepository, gt domain.GoodsType) (provider.Schema, error) {
	var out provider.Schema
	if !safeID.MatchString(gt.AutomationPluginID) {
		return out, domain.ErrAutomationBindingInvalid
	}
	manifest, e := ReadManifest(m.PluginDir(automationCategory, gt.AutomationPluginID))
	if e != nil {
		return out, e
	}
	cap := manifest.Capabilities.Automation
	if cap == nil {
		return out, nil
	}
	out.Shrink = slices.Contains(cap.Features, "disk_shrink")
	if !slices.Contains(cap.Features, "provider_schema") {
		return out, nil
	}
	cli, e := m.GoodsClient(ctx, repo, gt)
	if e != nil {
		return out, e
	}
	m.runtime.mu.Lock()
	p := m.runtime.running[goodsKey(gt.ID)]
	m.runtime.mu.Unlock()
	if p == nil || p.automation != cli {
		return out, domain.ErrGoodsConfigChanged
	}
	call, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, e := p.core.GetConfigSchema(call, &v1.Empty{})
	if e != nil {
		return out, e
	}
	var cfg struct {
		Profile *provider.Schema `json:"x-provider"`
	}
	if json.Unmarshal([]byte(response.GetJsonSchema()), &cfg) != nil || cfg.Profile == nil || !cfg.Profile.Valid() {
		return out, domain.ErrInvalidProvider
	}
	cfg.Profile.Shrink = out.Shrink && !slices.Contains(cfg.Profile.Disabled, "disk_shrink")
	return *cfg.Profile, nil
}
