package vps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

type (
	AutomationClient             = appshared.AutomationClient
	AutomationHostInfo           = appshared.AutomationHostInfo
	AutomationSnapshot           = appshared.AutomationSnapshot
	AutomationBackup             = appshared.AutomationBackup
	AutomationFirewallRule       = appshared.AutomationFirewallRule
	AutomationFirewallRuleCreate = appshared.AutomationFirewallRuleCreate
	AutomationPortMapping        = appshared.AutomationPortMapping
	AutomationPortMappingCreate  = appshared.AutomationPortMappingCreate
	AutomationMonitor            = appshared.AutomationMonitor
)

type Service struct {
	refunder   AdminDeleteRefunder
	vps        appports.VPSRepository
	automation appports.AutomationClientResolver
	settings   appports.SettingsRepository
}

func NewService(vps appports.VPSRepository, automation appports.AutomationClientResolver, settings appports.SettingsRepository) *Service {
	return &Service{vps: vps, automation: automation, settings: settings}
}

func (s *Service) client(ctx context.Context, goodsTypeID int64) (AutomationClient, error) {
	if s.automation == nil {
		return nil, appshared.ErrInvalidInput
	}
	return s.automation.ClientForGoodsType(ctx, goodsTypeID)
}

func (s *Service) ListByUser(ctx context.Context, userID int64) ([]domain.VPSInstance, error) {
	return s.vps.ListInstancesByUser(ctx, userID)
}

func (s *Service) RefreshAll(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	offset := 0
	refreshed := 0
	for {
		items, total, err := s.vps.ListInstances(ctx, limit, offset)
		if err != nil {
			return refreshed, err
		}
		for _, inst := range items {
			if _, err := s.RefreshStatus(ctx, inst); err == nil {
				refreshed++
			}
		}
		offset += len(items)
		if offset >= total || len(items) == 0 {
			break
		}
	}
	return refreshed, nil
}

func (s *Service) Get(ctx context.Context, id int64, userID int64) (domain.VPSInstance, error) {
	inst, err := s.vps.GetInstance(ctx, id)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	if inst.UserID != userID {
		return domain.VPSInstance{}, appshared.ErrForbidden
	}
	return inst, nil
}

func (s *Service) UpdateLocalSystemID(ctx context.Context, inst domain.VPSInstance, systemID int64) error {
	if inst.ID <= 0 || systemID <= 0 {
		return appshared.ErrInvalidInput
	}
	latest, err := s.vps.GetInstance(ctx, inst.ID)
	if err != nil {
		return err
	}
	latest.SystemID = systemID
	return s.vps.UpdateInstanceLocal(ctx, latest)
}

func (s *Service) RefreshStatus(ctx context.Context, inst domain.VPSInstance) (domain.VPSInstance, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return domain.VPSInstance{}, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	info, err := cli.GetHostInfo(ctx, hostID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	if err := ApplyHostInfo(ctx, s.vps, inst, info); err != nil {
		return domain.VPSInstance{}, err
	}
	return s.vps.GetInstance(ctx, inst.ID)
}

func (s *Service) SetStatus(ctx context.Context, inst domain.VPSInstance, status domain.VPSStatus, automationState int) error {
	return s.vps.UpdateInstanceStatus(ctx, inst.ID, status, automationState)
}

func (s *Service) GetPanelURL(ctx context.Context, inst domain.VPSInstance) (string, error) {
	hostID, err := strconv.ParseInt(strings.TrimSpace(inst.AutomationInstanceID), 10, 64)
	if err != nil || hostID <= 0 {
		return "", appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return "", err
	}
	// Finance nodes must resolve each hop using its own binding, never a name or password.
	controller := appshared.Controller(cli)
	if strings.HasPrefix(controller, "mofang_openapi/") || strings.HasPrefix(controller, "xiaohei_proxy/") {
		panel, ok := cli.(interface {
			GetBoundPanelURL(context.Context, int64) (string, error)
		})
		if !ok {
			return "", appshared.ErrNotSupported
		}
		return panel.GetBoundPanelURL(ctx, hostID)
	}
	info, err := cli.GetHostInfo(ctx, hostID)
	if err != nil {
		return "", err
	}
	if (info.HostID > 0 && info.HostID != hostID) || strings.TrimSpace(info.HostName) == "" {
		return "", appshared.ErrInvalidInput
	}
	// A terminal provider can also issue a one-time bearer link.
	return cli.GetPanelURL(ctx, info.HostName, info.PanelPassword)
}

func (s *Service) RenewNow(ctx context.Context, inst domain.VPSInstance, days int) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	if days <= 0 {
		days = 30
	}
	// Cap days to prevent time.Duration overflow (same bound as order creation: 600 months).
	const maxRenewDays = 600 * 30
	if days > maxRenewDays {
		return appshared.ErrInvalidInput
	}
	next := time.Now().Add(time.Duration(days) * 24 * time.Hour)
	if inst.ExpireAt != nil && inst.ExpireAt.After(time.Now()) {
		next = inst.ExpireAt.Add(time.Duration(days) * 24 * time.Hour)
	}
	if err := Renew(ctx, s.vps, cli, inst, next, inst.AdminStatus != domain.VPSAdminStatusNormal || inst.Status == domain.VPSStatusExpiredLocked); err != nil {
		return err
	}
	return nil
}

func (s *Service) Start(ctx context.Context, inst domain.VPSInstance) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "start", func(call context.Context) error { return cli.StartHost(call, hostID) })
}

func (s *Service) Shutdown(ctx context.Context, inst domain.VPSInstance) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "shutdown", func(call context.Context) error { return cli.ShutdownHost(call, hostID) })
}

func (s *Service) Reboot(ctx context.Context, inst domain.VPSInstance) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "reboot", func(call context.Context) error { return cli.RebootHost(call, hostID) })
}

func (s *Service) ResetOS(ctx context.Context, inst domain.VPSInstance, templateID int64, password string) error {
	if s.automation == nil {
		return appshared.ErrInvalidInput
	}
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	if templateID <= 0 {
		return appshared.ErrInvalidInput
	}
	if password == "" && inst.AccessInfoJSON != "" {
		var existing map[string]any
		if err := json.Unmarshal([]byte(inst.AccessInfoJSON), &existing); err == nil {
			if v, ok := existing["os_password"]; ok {
				password = strings.TrimSpace(fmt.Sprintf("%v", v))
			}
		}
	}
	if password == "" {
		return appshared.ErrInvalidInput
	}
	validatedPassword, validateErr := trimAndValidateRequired(password, maxLenPassword)
	if validateErr != nil {
		return appshared.ErrInvalidInput
	}
	password = validatedPassword
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	done, err := SubmitOperation(ctx, s.vps, cli, inst, "reinstall", nil, func(call context.Context) error { return cli.ResetOS(call, hostID, templateID, password) })
	if err != nil {
		return err
	}
	_ = s.vps.UpdateInstanceStatus(ctx, inst.ID, domain.VPSStatusReinstalling, 4)
	if !done {
		return nil
	}
	access := map[string]any{}
	if inst.AccessInfoJSON != "" {
		_ = json.Unmarshal([]byte(inst.AccessInfoJSON), &access)
	}
	access["os_password"] = password
	_ = s.vps.UpdateInstanceAccessInfo(ctx, inst.ID, mustJSON(access))
	return nil
}

func (s *Service) ResetOSPassword(ctx context.Context, inst domain.VPSInstance, password string) error {
	if s.automation == nil {
		return appshared.ErrInvalidInput
	}
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	password = strings.TrimSpace(password)
	if password == "" {
		return appshared.ErrInvalidInput
	}
	validatedPassword, validateErr := trimAndValidateRequired(password, maxLenPassword)
	if validateErr != nil {
		return appshared.ErrInvalidInput
	}
	password = validatedPassword
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	done, err := SubmitOperation(ctx, s.vps, cli, inst, "reset_password", nil, func(call context.Context) error { return cli.ResetOSPassword(call, hostID, password) })
	if err != nil || !done {
		return err
	}
	access := map[string]any{}
	if inst.AccessInfoJSON != "" {
		_ = json.Unmarshal([]byte(inst.AccessInfoJSON), &access)
	}
	access["os_password"] = password
	_ = s.vps.UpdateInstanceAccessInfo(ctx, inst.ID, mustJSON(access))
	return nil
}

func (s *Service) ListSnapshots(ctx context.Context, inst domain.VPSInstance) ([]AutomationSnapshot, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return nil, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return nil, err
	}
	return cli.ListSnapshots(ctx, hostID)
}

func (s *Service) CreateSnapshot(ctx context.Context, inst domain.VPSInstance) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "create_snapshot", func(call context.Context) error { return cli.CreateSnapshot(call, hostID) })
}

func (s *Service) DeleteSnapshot(ctx context.Context, inst domain.VPSInstance, snapshotID int64) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 || snapshotID <= 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "delete_snapshot", func(call context.Context) error { return cli.DeleteSnapshot(call, hostID, snapshotID) })
}

func (s *Service) RestoreSnapshot(ctx context.Context, inst domain.VPSInstance, snapshotID int64) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 || snapshotID <= 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "restore_snapshot", func(call context.Context) error { return cli.RestoreSnapshot(call, hostID, snapshotID) })
}

func (s *Service) ListBackups(ctx context.Context, inst domain.VPSInstance) ([]AutomationBackup, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return nil, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return nil, err
	}
	return cli.ListBackups(ctx, hostID)
}

func (s *Service) CreateBackup(ctx context.Context, inst domain.VPSInstance) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "create_backup", func(call context.Context) error { return cli.CreateBackup(call, hostID) })
}

func (s *Service) DeleteBackup(ctx context.Context, inst domain.VPSInstance, backupID int64) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 || backupID <= 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "delete_backup", func(call context.Context) error { return cli.DeleteBackup(call, hostID, backupID) })
}

func (s *Service) RestoreBackup(ctx context.Context, inst domain.VPSInstance, backupID int64) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 || backupID <= 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "restore_backup", func(call context.Context) error { return cli.RestoreBackup(call, hostID, backupID) })
}

func (s *Service) ListFirewallRules(ctx context.Context, inst domain.VPSInstance) ([]AutomationFirewallRule, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return nil, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return nil, err
	}
	return cli.ListFirewallRules(ctx, hostID)
}

func (s *Service) AddFirewallRule(ctx context.Context, inst domain.VPSInstance, req AutomationFirewallRuleCreate) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	req.HostID = hostID
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "add_rule", func(call context.Context) error { return cli.AddFirewallRule(call, req) })
}

func (s *Service) DeleteFirewallRule(ctx context.Context, inst domain.VPSInstance, ruleID int64) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 || ruleID <= 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "delete_rule", func(call context.Context) error { return cli.DeleteFirewallRule(call, hostID, ruleID) })
}

func (s *Service) ListPortMappings(ctx context.Context, inst domain.VPSInstance) ([]AutomationPortMapping, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return nil, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return nil, err
	}
	return cli.ListPortMappings(ctx, hostID)
}

func (s *Service) AddPortMapping(ctx context.Context, inst domain.VPSInstance, req AutomationPortMappingCreate) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return appshared.ErrInvalidInput
	}
	if req.Name != "" {
		name, err := trimAndValidateOptional(req.Name, maxLenPortMappingName)
		if err != nil {
			return appshared.ErrInvalidInput
		}
		req.Name = name
	}
	req.HostID = hostID
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "add_port", func(call context.Context) error { return cli.AddPortMapping(call, req) })
}

func (s *Service) DeletePortMapping(ctx context.Context, inst domain.VPSInstance, mappingID int64) error {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 || mappingID <= 0 {
		return appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	return s.submit(ctx, cli, inst, "delete_port", func(call context.Context) error { return cli.DeletePortMapping(call, hostID, mappingID) })
}

func (s *Service) FindPortCandidates(ctx context.Context, inst domain.VPSInstance, keywords string) ([]int64, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return nil, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return nil, err
	}
	return cli.FindPortCandidates(ctx, hostID, keywords)
}

func (s *Service) Monitor(ctx context.Context, inst domain.VPSInstance) (AutomationMonitor, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return AutomationMonitor{}, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return AutomationMonitor{}, err
	}
	return cli.GetMonitor(ctx, hostID)
}

func mergeSpecInfo(existing string, info AutomationHostInfo) string {
	spec := map[string]any{}
	if existing != "" {
		if err := json.Unmarshal([]byte(existing), &spec); err != nil {
			spec = map[string]any{}
		}
	}
	if spec == nil {
		spec = map[string]any{}
	}
	if info.CPU > 0 {
		spec["cpu"] = info.CPU
	}
	if info.MemoryGB > 0 {
		spec["memory_gb"] = info.MemoryGB
	}
	if info.DiskGB > 0 {
		spec["disk_gb"] = info.DiskGB
	}
	if info.Bandwidth > 0 {
		spec["bandwidth_mbps"] = info.Bandwidth
	}
	if len(spec) == 0 {
		return ""
	}
	return mustJSON(spec)
}

func (s *Service) VNCURL(ctx context.Context, inst domain.VPSInstance) (string, error) {
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return "", appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return "", err
	}
	return cli.GetVNCURL(ctx, hostID)
}

func (s *Service) EmergencyRenew(ctx context.Context, inst domain.VPSInstance) (domain.VPSInstance, error) {
	if s.settings == nil {
		return domain.VPSInstance{}, appshared.ErrInvalidInput
	}
	fresh, err := s.vps.GetInstance(ctx, inst.ID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	if fresh.UserID != inst.UserID || fresh.AutomationInstanceID != inst.AutomationInstanceID || fresh.GoodsTypeID != inst.GoodsTypeID {
		return domain.VPSInstance{}, appshared.ErrConflict
	}
	inst = fresh
	policy := loadEmergencyRenewPolicy(ctx, s.settings)
	if !policy.Enabled {
		return domain.VPSInstance{}, appshared.ErrForbidden
	}
	if !emergencyRenewInWindow(time.Now(), inst.ExpireAt, policy.WindowDays) {
		return domain.VPSInstance{}, appshared.ErrForbidden
	}
	if inst.LastEmergencyRenewAt != nil {
		if time.Since(*inst.LastEmergencyRenewAt) < time.Duration(policy.IntervalHours)*time.Hour {
			return domain.VPSInstance{}, appshared.ErrConflict
		}
	}
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return domain.VPSInstance{}, appshared.ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	next := time.Now().Add(time.Duration(policy.RenewDays) * 24 * time.Hour)
	if inst.ExpireAt != nil && inst.ExpireAt.After(time.Now()) {
		next = inst.ExpireAt.Add(time.Duration(policy.RenewDays) * 24 * time.Hour)
	}
	if err := Renew(ctx, s.vps, cli, inst, next, inst.AdminStatus != domain.VPSAdminStatusNormal || inst.Status == domain.VPSStatusExpiredLocked); err != nil {
		return domain.VPSInstance{}, err
	}
	now := time.Now()
	_ = s.vps.UpdateInstanceEmergencyRenewAt(ctx, inst.ID, now)
	return s.vps.GetInstance(ctx, inst.ID)
}

func (s *Service) AutoDeleteExpired(ctx context.Context) error {
	if s.settings == nil || s.vps == nil || s.automation == nil {
		return nil
	}
	enabled, ok := getSettingBool(ctx, s.settings, "auto_delete_enabled")
	if !ok || !enabled {
		return nil
	}
	days := 0
	if v, ok := getSettingInt(ctx, s.settings, "auto_delete_days"); ok {
		days = v
	}
	if days < 0 {
		days = 0
	}
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	items, err := s.vps.ListInstancesExpiring(ctx, cutoff)
	if err != nil {
		return err
	}
	for _, inst := range items {
		if inst.ExpireAt == nil || inst.ExpireAt.After(cutoff) {
			continue
		}
		hostID := parseHostID(inst.AutomationInstanceID)
		if hostID == 0 {
			continue
		}
		cli, err := s.client(ctx, inst.GoodsTypeID)
		if err != nil {
			continue
		}
		_, _ = SubmitDelete(ctx, s.vps, cli, inst, nil, nil, func(call context.Context) error {
			e := cli.DeleteHost(call, hostID)
			if errors.Is(e, domain.ErrUpstreamHostMissing) {
				return nil
			}
			return e
		})
	}
	return nil
}

func (s *Service) AutoLockExpired(ctx context.Context) error {
	if s.vps == nil || s.automation == nil {
		return nil
	}
	now := time.Now()
	items, err := s.vps.ListInstancesExpiring(ctx, now)
	if err != nil {
		return err
	}
	for _, inst := range items {
		if inst.ExpireAt == nil || inst.ExpireAt.After(now) {
			continue
		}
		if inst.Status == domain.VPSStatusLocked || inst.Status == domain.VPSStatusExpiredLocked {
			continue
		}
		if inst.AdminStatus != "" && inst.AdminStatus != domain.VPSAdminStatusNormal {
			continue
		}
		hostID := parseHostID(inst.AutomationInstanceID)
		if hostID == 0 {
			continue
		}
		cli, err := s.client(ctx, inst.GoodsTypeID)
		if err != nil {
			continue
		}
		if _, err := SubmitOperation(ctx, s.vps, cli, inst, "lock", nil, func(call context.Context) error { return cli.LockHost(call, hostID) }); err != nil {
			continue
		}
		_ = s.vps.UpdateInstanceStatus(ctx, inst.ID, domain.VPSStatusExpiredLocked, 10)
		_ = s.vps.UpdateInstanceAdminStatus(ctx, inst.ID, domain.VPSAdminStatusLocked)
	}
	return nil
}
