package payment

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"xiaoheiplay/internal/pkg/pluginproc"

	"github.com/fsnotify/fsnotify"
	"github.com/hashicorp/go-plugin"

	"fmt"
	plugins "xiaoheiplay/internal/adapter/plugins/core"
	paymentplugin "xiaoheiplay/internal/adapter/plugins/payment"
	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

const (
	settingPaymentEnabled = "payment_providers_enabled"
	settingPaymentConfig  = "payment_providers_config"
	settingPaymentScene   = "payment_providers_scene_enabled"
	settingPaymentPlugins = "payment_plugins"
)

type providerMeta struct {
	key            string
	defaultEnabled bool
	defaultConfig  string
	factory        func() appshared.PaymentProvider
}

type Registry struct {
	children    *pluginproc.Pool
	settings    appports.SettingsRepository
	pluginDir   string
	dirSpecs    []pluginSpec
	mu          sync.Mutex
	plugins     pluginState
	grpcPlugins paymentPluginManager
	methodRepo  appports.PluginPaymentMethodRepository
}

type pluginState struct {
	hash      string
	clients   map[string]*pluginproc.Client
	providers map[string]appshared.PaymentProvider
}

type pluginSpec struct {
	Key  string `json:"key"`
	Path string `json:"path"`
}

func NewRegistry(settings appports.SettingsRepository) *Registry {
	return &Registry{settings: settings, children: new(pluginproc.Pool)}
}

// SetProcessPool registers legacy payment processes with their owning server.
func (r *Registry) SetProcessPool(pool *pluginproc.Pool) { r.children = pool }

func (r *Registry) SetPluginManager(mgr *plugins.Manager) {
	if mgr == nil {
		r.grpcPlugins = nil
		return
	}
	r.grpcPlugins = mgr
}

func (r *Registry) SetPluginPaymentMethodRepo(repo appports.PluginPaymentMethodRepository) {
	r.methodRepo = repo
}

func (r *Registry) SetPluginDir(dir string) {
	r.pluginDir = strings.TrimSpace(dir)
}

func (r *Registry) StartWatcher(ctx context.Context, dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil
	}
	r.pluginDir = dir
	if err := r.refreshDirSpecs(); err != nil {
		return err
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	if err := watcher.Add(dir); err != nil {
		_ = watcher.Close()
		return err
	}
	go func() {
		defer watcher.Close()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = r.refreshDirSpecs()
			case <-watcher.Events:
				_ = r.refreshDirSpecs()
			case <-watcher.Errors:
			}
		}
	}()
	return nil
}

func (r *Registry) ListProviders(ctx context.Context, includeDisabled bool) ([]appshared.PaymentProvider, error) {
	enabledMap, configMap, err := r.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	providers := make([]appshared.PaymentProvider, 0)
	for _, meta := range r.builtins() {
		enabled := meta.defaultEnabled
		if val, ok := enabledMap[meta.key]; ok {
			enabled = val
		}
		if !enabled && !includeDisabled {
			continue
		}
		provider := meta.factory()
		cfg := meta.defaultConfig
		if val, ok := configMap[meta.key]; ok && len(val) > 0 {
			cfg = string(val)
		}
		if cfg != "" {
			if configurable, ok := provider.(appshared.ConfigurablePaymentProvider); ok {
				_ = configurable.SetConfig(cfg)
			}
		}
		providers = append(providers, provider)
	}
	pluginProviders, err := r.loadPluginProviders(ctx, includeDisabled, enabledMap, configMap)
	if err != nil {
		return nil, err
	}
	providers = append(providers, pluginProviders...)
	if r.grpcPlugins != nil {
		providers = append(providers, r.grpcProviders(ctx, includeDisabled)...)
	}
	sort.SliceStable(providers, func(i, j int) bool {
		return providers[i].Key() < providers[j].Key()
	})
	return providers, nil
}

func (r *Registry) GetProvider(ctx context.Context, key string) (appshared.PaymentProvider, error) {
	enabledMap, configMap, err := r.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	for _, meta := range r.builtins() {
		if meta.key != key {
			continue
		}
		enabled := meta.defaultEnabled
		if val, ok := enabledMap[key]; ok {
			enabled = val
		}
		if !enabled {
			return nil, appshared.ErrForbidden
		}
		provider := meta.factory()
		cfg := meta.defaultConfig
		if val, ok := configMap[key]; ok && len(val) > 0 {
			cfg = string(val)
		}
		if cfg != "" {
			if configurable, ok := provider.(appshared.ConfigurablePaymentProvider); ok {
				_ = configurable.SetConfig(cfg)
			}
		}
		return provider, nil
	}
	pluginProviders, err := r.loadPluginProviders(ctx, true, enabledMap, configMap)
	if err != nil {
		return nil, err
	}
	for _, provider := range pluginProviders {
		if provider.Key() != key {
			continue
		}
		enabled := false
		if val, ok := enabledMap[key]; ok {
			enabled = val
		}
		if !enabled {
			return nil, appshared.ErrForbidden
		}
		return provider, nil
	}
	if r.grpcPlugins != nil {
		return r.grpcProviderByKey(ctx, key, false)
	}
	return nil, appshared.ErrNotFound
}

// GetSettlementProvider lets in-flight payments settle after a method is turned
// off for new purchases. A stopped or disabled plugin remains unavailable.
func (r *Registry) GetSettlementProvider(ctx context.Context, key string) (appshared.PaymentProvider, error) {
	if r.grpcPlugins != nil && strings.Contains(key, ".") {
		return r.grpcProviderByKey(ctx, key, true)
	}
	return r.GetProvider(ctx, key)
}

func (r *Registry) GetProviderConfig(ctx context.Context, key string) (string, bool, error) {
	enabledMap, configMap, err := r.loadSettings(ctx)
	if err != nil {
		return "", false, err
	}
	defaultConfig := ""
	defaultEnabled := false
	isBuiltin := false
	for _, meta := range r.builtins() {
		if meta.key == key {
			defaultConfig = meta.defaultConfig
			defaultEnabled = meta.defaultEnabled
			isBuiltin = true
			break
		}
	}
	if !isBuiltin {
		defaultEnabled = false
	}
	enabled := defaultEnabled
	if val, ok := enabledMap[key]; ok {
		enabled = val
	}
	cfg := defaultConfig
	if val, ok := configMap[key]; ok && len(val) > 0 {
		cfg = string(val)
	}
	if r.grpcPlugins != nil && strings.Contains(key, ".") {
		_, err := r.grpcProviderByKey(ctx, key, false)
		if errors.Is(err, appshared.ErrForbidden) || errors.Is(err, appshared.ErrNotFound) {
			return "", false, nil
		}
		return "", err == nil, err
	}
	return cfg, enabled, nil
}

func (r *Registry) UpdateProviderConfig(ctx context.Context, key string, enabled bool, configJSON string) error {
	if r.settings == nil {
		return appshared.ErrInvalidInput
	}
	if r.grpcPlugins != nil && strings.Contains(key, ".") {
		return appshared.ErrInvalidInput
	}
	enabledMap, configMap, err := r.loadSettings(ctx)
	if err != nil {
		return err
	}
	enabledMap[key] = enabled
	if configJSON != "" {
		configMap[key] = json.RawMessage(configJSON)
	} else {
		delete(configMap, key)
	}
	if err := r.upsertJSON(ctx, settingPaymentEnabled, enabledMap); err != nil {
		return err
	}
	return r.upsertJSON(ctx, settingPaymentConfig, configMap)
}

func (r *Registry) GetProviderSceneEnabled(ctx context.Context, key, scene string) (bool, error) {
	if strings.TrimSpace(key) == "" || strings.TrimSpace(scene) == "" {
		return false, appshared.ErrInvalidInput
	}
	sceneMap, err := r.loadSceneSettings(ctx)
	if err != nil {
		return false, err
	}
	providerMap, ok := sceneMap[key]
	if !ok {
		return true, nil
	}
	enabled, ok := providerMap[scene]
	if !ok {
		return true, nil
	}
	return enabled, nil
}

func (r *Registry) UpdateProviderSceneEnabled(ctx context.Context, key, scene string, enabled bool) error {
	if strings.TrimSpace(key) == "" || strings.TrimSpace(scene) == "" {
		return appshared.ErrInvalidInput
	}
	if r.settings == nil {
		return appshared.ErrInvalidInput
	}
	sceneMap, err := r.loadSceneSettings(ctx)
	if err != nil {
		return err
	}
	providerMap, ok := sceneMap[key]
	if !ok || providerMap == nil {
		providerMap = map[string]bool{}
	}
	providerMap[scene] = enabled
	sceneMap[key] = providerMap
	return r.upsertJSON(ctx, settingPaymentScene, sceneMap)
}

func (r *Registry) builtins() []providerMeta {
	return []providerMeta{
		{
			key:            "approval",
			defaultEnabled: true,
			factory: func() appshared.PaymentProvider {
				return newApprovalProvider()
			},
		},
		{
			key:            "balance",
			defaultEnabled: true,
			factory: func() appshared.PaymentProvider {
				return newBalanceProvider()
			},
		},
	}
}

func (r *Registry) loadSettings(ctx context.Context) (map[string]bool, map[string]json.RawMessage, error) {
	enabledMap := map[string]bool{}
	configMap := map[string]json.RawMessage{}
	if r.settings == nil {
		return enabledMap, configMap, nil
	}
	enabledMap = loadBoolMap(ctx, r.settings, settingPaymentEnabled)
	configMap = loadRawMap(ctx, r.settings, settingPaymentConfig)
	return enabledMap, configMap, nil
}

func (r *Registry) loadSceneSettings(ctx context.Context) (map[string]map[string]bool, error) {
	if r.settings == nil {
		return map[string]map[string]bool{}, nil
	}
	setting, err := r.settings.GetSetting(ctx, settingPaymentScene)
	if err != nil {
		if errors.Is(err, appshared.ErrNotFound) {
			return map[string]map[string]bool{}, nil
		}
		return map[string]map[string]bool{}, err
	}
	if setting.ValueJSON == "" {
		return map[string]map[string]bool{}, nil
	}
	var out map[string]map[string]bool
	if err := json.Unmarshal([]byte(setting.ValueJSON), &out); err != nil {
		return map[string]map[string]bool{}, err
	}
	if out == nil {
		return map[string]map[string]bool{}, nil
	}
	return out, nil
}

func (r *Registry) upsertJSON(ctx context.Context, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.settings.UpsertSetting(ctx, domain.Setting{Key: key, ValueJSON: string(raw)})
}

func loadBoolMap(ctx context.Context, repo appports.SettingsRepository, key string) map[string]bool {
	setting, err := repo.GetSetting(ctx, key)
	if err != nil || setting.ValueJSON == "" {
		return map[string]bool{}
	}
	var out map[string]bool
	if err := json.Unmarshal([]byte(setting.ValueJSON), &out); err != nil {
		return map[string]bool{}
	}
	return out
}

func loadRawMap(ctx context.Context, repo appports.SettingsRepository, key string) map[string]json.RawMessage {
	setting, err := repo.GetSetting(ctx, key)
	if err != nil || setting.ValueJSON == "" {
		return map[string]json.RawMessage{}
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(setting.ValueJSON), &out); err != nil {
		return map[string]json.RawMessage{}
	}
	return out
}

func (r *Registry) loadPluginProviders(ctx context.Context, includeDisabled bool, enabledMap map[string]bool, configMap map[string]json.RawMessage) ([]appshared.PaymentProvider, error) {
	specs := r.loadPluginSpecs(ctx)
	if len(specs) == 0 {
		return nil, nil
	}
	state, err := r.ensurePlugins(specs)
	if err != nil {
		return nil, err
	}
	out := make([]appshared.PaymentProvider, 0, len(state.providers))
	for key, provider := range state.providers {
		enabled := false
		if val, ok := enabledMap[key]; ok {
			enabled = val
		}
		if !enabled && !includeDisabled {
			continue
		}
		if cfg, ok := configMap[key]; ok && len(cfg) > 0 {
			if configurable, ok := provider.(appshared.ConfigurablePaymentProvider); ok {
				_ = configurable.SetConfig(string(cfg))
			}
		}
		out = append(out, provider)
	}
	return out, nil
}

func (r *Registry) loadPluginSpecs(ctx context.Context) []pluginSpec {
	specs := r.loadSettingsSpecs(ctx)
	dirSpecs := r.copyDirSpecs()
	if r.pluginDir != "" {
		if err := r.refreshDirSpecs(); err == nil {
			dirSpecs = r.copyDirSpecs()
		}
	}
	return mergePluginSpecs(specs, dirSpecs)
}

func (r *Registry) ensurePlugins(specs []pluginSpec) (*pluginState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	hash := pluginSpecHash(specs)
	if r.plugins.hash == hash && r.plugins.providers != nil {
		return &r.plugins, nil
	}
	for _, client := range r.plugins.clients {
		client.Kill()
	}
	r.plugins = pluginState{}
	clients := map[string]*pluginproc.Client{}
	defer func() {
		if clients != nil {
			for _, c := range clients {
				c.Kill()
			}
		}
	}()
	providers := map[string]appshared.PaymentProvider{}
	for _, spec := range specs {
		if spec.Path == "" {
			continue
		}
		client, rpcClient, err := r.children.Open(&plugin.ClientConfig{
			HandshakeConfig: paymentplugin.Handshake,
			Plugins: map[string]plugin.Plugin{
				paymentplugin.ProviderPluginName: &paymentplugin.ProviderPlugin{},
			},
			Cmd:              exec.Command(spec.Path),
			AllowedProtocols: []plugin.Protocol{plugin.ProtocolNetRPC},
		})
		if err != nil {
			return nil, err
		}
		raw, err := rpcClient.Dispense(paymentplugin.ProviderPluginName)
		if err != nil {
			client.Kill()
			return nil, err
		}
		provider, ok := raw.(paymentplugin.Provider)
		if !ok {
			client.Kill()
			return nil, fmt.Errorf("invalid payment provider plugin")
		}
		wrapped := &pluginProvider{provider: provider}
		key := wrapped.Key()
		if old := clients[key]; old != nil {
			old.Kill()
		}
		providers[key] = wrapped
		clients[key] = client
	}
	r.plugins = pluginState{hash: hash, clients: clients, providers: providers}
	clients = nil
	return &r.plugins, nil
}

func pluginSpecHash(specs []pluginSpec) string {
	items := make([]string, 0, len(specs))
	for _, spec := range specs {
		items = append(items, spec.Key+"="+spec.Path)
	}
	sort.Strings(items)
	return strings.Join(items, ";")
}

func (r *Registry) loadSettingsSpecs(ctx context.Context) []pluginSpec {
	if r.settings == nil {
		return nil
	}
	setting, err := r.settings.GetSetting(ctx, settingPaymentPlugins)
	if err != nil || setting.ValueJSON == "" {
		return nil
	}
	var specs []pluginSpec
	if err := json.Unmarshal([]byte(setting.ValueJSON), &specs); err != nil {
		return nil
	}
	return specs
}

func (r *Registry) refreshDirSpecs() error {
	if r.pluginDir == "" {
		return nil
	}
	specs, err := scanPluginDir(r.pluginDir)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.dirSpecs = specs
	r.mu.Unlock()
	return nil
}

func (r *Registry) copyDirSpecs() []pluginSpec {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.dirSpecs) == 0 {
		return nil
	}
	out := make([]pluginSpec, len(r.dirSpecs))
	copy(out, r.dirSpecs)
	return out
}

func mergePluginSpecs(specs []pluginSpec, discovered []pluginSpec) []pluginSpec {
	out := make([]pluginSpec, 0, len(specs)+len(discovered))
	seen := map[string]struct{}{}
	for _, spec := range specs {
		key := strings.TrimSpace(spec.Key)
		if key == "" {
			key = strings.TrimSuffix(filepath.Base(spec.Path), filepath.Ext(spec.Path))
		}
		if key == "" {
			continue
		}
		spec.Key = key
		out = append(out, spec)
		seen[key] = struct{}{}
	}
	for _, spec := range discovered {
		if _, ok := seen[spec.Key]; ok {
			continue
		}
		out = append(out, spec)
	}
	return out
}

func scanPluginDir(dir string) ([]pluginSpec, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var specs []pluginSpec
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		path := filepath.Join(dir, name)
		if !isExecutable(path) {
			continue
		}
		key := strings.TrimSuffix(name, filepath.Ext(name))
		if key == "" {
			continue
		}
		specs = append(specs, pluginSpec{Key: key, Path: path})
	}
	return specs, nil
}

func isExecutable(path string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Ext(path), ".exe")
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode()&0o111 != 0
}

type pluginProvider struct {
	provider paymentplugin.Provider
}

func (p *pluginProvider) Key() string {
	return p.provider.Key()
}

func (p *pluginProvider) Name() string {
	return p.provider.Name()
}

func (p *pluginProvider) SchemaJSON() string {
	return p.provider.SchemaJSON()
}

func (p *pluginProvider) SetConfig(configJSON string) error {
	return p.provider.SetConfig(configJSON)
}

func (p *pluginProvider) CreatePayment(ctx context.Context, req appshared.PaymentCreateRequest) (appshared.PaymentCreateResult, error) {
	return p.provider.CreatePayment(req)
}

func (p *pluginProvider) VerifyNotify(ctx context.Context, req appshared.RawHTTPRequest) (appshared.PaymentNotifyResult, error) {
	return p.provider.VerifyNotify(rawToParams(req))
}
