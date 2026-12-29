package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	v1 "xiaoheiplay/plugin/v1"
)

// EncodeGoodsConfig validates before committing the goods row. Blank secrets
// may only be preserved from the same goods type, plugin and endpoint.
func (m *Manager) EncodeGoodsConfig(ctx context.Context, id, previous, raw string) (string, error) {
	if !safeID.MatchString(id) {
		return "", domain.ErrAutomationBindingInvalid
	}
	if err := validatePluginConfigJSONStrict(raw); err != nil {
		return "", err
	}
	var obj map[string]any
	if json.Unmarshal([]byte(raw), &obj) != nil || obj == nil {
		return "", domain.ErrInvalidInput
	}
	if id == "mofang_openapi" {
		var consent appshared.FinanceRefundConsent
		if err := json.Unmarshal([]byte(raw), &consent); err != nil || consent.ForceEnableRefund && !consent.Confirmed() {
			return "", &ConfigValidationError{Code: "invalid_plugin_config", Message: "请逐字输入完整的魔方退款风险确认声明"}
		}
	}
	old, err := m.decryptConfig(previous)
	if err != nil {
		return "", err
	}
	merged, err := m.mergeSecretFields(ctx, automationCategory, id, old, raw)
	if err != nil {
		return "", err
	}
	if upstreamConnector(automationCategory, id) {
		if err = m.validateConfig(ctx, automationCategory, id, merged); err != nil {
			return "", err
		}
	} else {
		var cfg struct {
			URL string `json:"base_url"`
			Key string `json:"api_key"`
		}
		if json.Unmarshal([]byte(merged), &cfg) != nil || strings.TrimSpace(cfg.URL) == "" || strings.TrimSpace(cfg.Key) == "" {
			return "", &ConfigValidationError{Code: "invalid_plugin_config", Message: "请填写接口地址和 API Key，更换地址后需重新输入密钥"}
		}
	}
	return m.encryptConfig(merged)
}

func (m *Manager) RedactedGoodsConfig(ctx context.Context, gt domain.GoodsType) (string, error) {
	if !safeID.MatchString(gt.AutomationPluginID) {
		return "", domain.ErrAutomationBindingInvalid
	}
	raw, err := m.decryptConfig(gt.AutomationConfigCipher)
	if err != nil {
		return "", err
	}
	if raw == "" {
		return "{}", nil
	}
	return m.redactSecretFields(ctx, automationCategory, gt.AutomationPluginID, raw)
}

func (m *Manager) GoodsCapabilities(gt domain.GoodsType, enabled bool) (*appshared.PluginAutomationCapability, error) {
	if !safeID.MatchString(gt.AutomationPluginID) {
		return nil, domain.ErrAutomationBindingInvalid
	}
	manifest, err := ReadManifest(m.PluginDir(automationCategory, gt.AutomationPluginID))
	if err != nil {
		return nil, err
	}
	if gt.AutomationPluginID == "mofang_cloud" {
		cfg, err := m.decryptConfig(gt.AutomationConfigCipher)
		if err != nil {
			return nil, err
		}
		var mode struct {
			API string `json:"api_mode"`
		}
		if json.Unmarshal([]byte(cfg), &mode) != nil {
			return nil, domain.ErrInvalidInput
		}
		if cap := manifest.Capabilities.Automation; cap != nil && (mode.API != "legacy" || !enabled) {
			cap.PortMappingProtocols = nil
			cap.Features = slices.DeleteFunc(cap.Features, func(v string) bool { return v == "port_mapping" })
		}
	}
	if gt.AutomationPluginID == "mofang_openapi" {
		cfg, err := m.decryptConfig(gt.AutomationConfigCipher)
		if err != nil {
			return nil, err
		}
		restrictFinanceResize(&manifest, cfg)
		restrictFinanceNAT(&manifest, cfg)
		if !enabled {
			cfg = ""
		}
		restrictFinanceRefund(&manifest, cfg)
	}
	return mapAutomationCapability(manifest.Capabilities.Automation), nil
}

// Runtime keys are outside the installation namespace. No extra installation
// or configuration is written to the plugin registry.
func goodsKey(id int64) string { return fmt.Sprintf("goods:%d", id) }
func (m *Manager) StopGoods(id int64) {
	m.runtime.launch.RLock()
	defer m.runtime.launch.RUnlock()
	m.goodsMu.Lock()
	defer m.goodsMu.Unlock()
	m.runtime.stopAt(goodsKey(id))
}

func (m *Manager) stopInstallation(category, plugin, instance string) {
	if category == automationCategory {
		m.goodsMu.Lock()
		defer m.goodsMu.Unlock()
		m.runtime.mu.Lock()
		var keys []string
		for k, p := range m.runtime.running {
			if strings.HasPrefix(k, "goods:") && p.pluginID == plugin && p.owner == instance {
				keys = append(keys, k)
			}
		}
		m.runtime.mu.Unlock()
		for _, k := range keys {
			m.runtime.stopAt(k)
		}
	}
	m.runtime.Stop(category, plugin, instance)
}

// Check the binding on every call, including cached clients and async workers.
func (m *Manager) goodsConnection(ctx context.Context, repo appports.GoodsTypeRepository, expected domain.GoodsType) (string, error) {
	gt, err := repo.GetGoodsType(ctx, expected.ID)
	if err != nil {
		return "", err
	}
	if gt.AutomationPluginID != expected.AutomationPluginID || gt.AutomationInstanceID != expected.AutomationInstanceID || gt.AutomationConfigCipher != expected.AutomationConfigCipher {
		return "", domain.ErrGoodsConfigChanged
	}
	p, err := m.repo.GetPluginInstallation(ctx, automationCategory, gt.AutomationPluginID, gt.AutomationInstanceID)
	if err != nil {
		return "", err
	}
	if !p.Enabled {
		return "", domain.ErrPluginInstanceNotEnabled
	}
	if gt.AutomationConfigCipher == "" {
		return "", domain.ErrUseGoodsConfig
	}
	return m.decryptConfig(gt.AutomationConfigCipher)
}

func (m *Manager) GoodsRefundAllowed(ctx context.Context, repo appports.GoodsTypeRepository, gt domain.GoodsType) bool {
	raw, err := m.goodsConnection(ctx, repo, gt)
	return err == nil && appshared.FinanceRefundAllowed(raw)
}

func (m *Manager) GoodsClient(ctx context.Context, repo appports.GoodsTypeRepository, gt domain.GoodsType) (v1.AutomationServiceClient, error) {
	m.runtime.launch.RLock()
	defer m.runtime.launch.RUnlock()
	m.goodsMu.Lock()
	defer m.goodsMu.Unlock()
	cfg, err := m.goodsConnection(ctx, repo, gt)
	if err != nil {
		return nil, err
	}
	k := goodsKey(gt.ID)
	m.runtime.mu.Lock()
	p := m.runtime.running[k]
	m.runtime.mu.Unlock()
	if p != nil && (p.exited() || p.pluginID != gt.AutomationPluginID || p.owner != gt.AutomationInstanceID || p.configCipher != gt.AutomationConfigCipher) {
		m.runtime.stopAt(k)
		p = nil
	}
	if p == nil {
		if _, err = m.runtime.startAt(ctx, k, automationCategory, gt.AutomationPluginID, fmt.Sprintf("goods-%d", gt.ID), gt.AutomationInstanceID, cfg); err != nil {
			return nil, err
		}
		m.runtime.mu.Lock()
		p = m.runtime.running[k]
		p.configCipher = gt.AutomationConfigCipher
		m.runtime.mu.Unlock()
	}
	if p.automation == nil {
		return nil, domain.ErrNotSupported
	}
	return p.automation, nil
}
