package vps

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/domain"
)

// ApplyHostInfo merges late-arriving provisioning data. Incomplete reports
// must never erase credentials, customer metadata or billing terms.
func ApplyHostInfo(ctx context.Context, repo ports.VPSRepository, inst domain.VPSInstance, h AutomationHostInfo) error {
	if h.HostID <= 0 || h.HostID != parseHostID(inst.AutomationInstanceID) {
		return domain.ErrInvalidInput
	}
	inst.Status = MapAutomationState(h.State)
	inst.AutomationState = h.State
	if h.CPU > 0 {
		inst.CPU = h.CPU
	}
	if h.MemoryGB > 0 {
		inst.MemoryGB = h.MemoryGB
	}
	if h.DiskGB > 0 {
		inst.DiskGB = h.DiskGB
	}
	if h.Bandwidth > 0 {
		inst.BandwidthMB = h.Bandwidth
	}
	if spec := mergeSpecInfo(inst.SpecJSON, h); spec != "" {
		inst.SpecJSON = spec
	}
	access := map[string]any{}
	if inst.AccessInfoJSON == "" || json.Unmarshal([]byte(inst.AccessInfoJSON), &access) == nil {
		if access == nil {
			access = map[string]any{}
		}
		for k, v := range map[string]string{"remote_ip": h.RemoteIP, "panel_password": h.PanelPassword, "vnc_password": h.VNCPassword, "os_password": h.OSPassword} {
			if strings.TrimSpace(v) != "" && v != "******" {
				access[k] = v
			}
		}
		if h.UpstreamPanelAvailable {
			access["upstream_panel_available"] = true
		} else {
			delete(access, "upstream_panel_available")
		}
		if len(access) > 0 || inst.AccessInfoJSON != "" {
			inst.AccessInfoJSON = mustJSON(access)
		}
	}
	// A date-only report cannot replace a precise billing deadline.
	if h.ExpireAt != nil && !h.ExpireAt.IsZero() {
		var spec map[string]any
		if inst.SpecJSON == "" || json.Unmarshal([]byte(inst.SpecJSON), &spec) == nil {
			if spec == nil {
				spec = map[string]any{}
			}
			spec["upstream_expire_at"] = h.ExpireAt.Format(time.RFC3339)
			inst.SpecJSON = mustJSON(spec)
		}
		if inst.OrderItemID == 0 && (inst.ExpireAt == nil || h.ExpireAt.Unix()%86400 != 0) {
			inst.ExpireAt = h.ExpireAt
		}
	}
	if syncer, ok := repo.(interface {
		SyncHostInfo(context.Context, domain.VPSInstance) error
	}); ok {
		return syncer.SyncHostInfo(ctx, inst)
	}
	if err := repo.UpdateInstanceStatus(ctx, inst.ID, inst.Status, h.State); err != nil {
		return err
	}
	if inst.AccessInfoJSON != "" {
		if err := repo.UpdateInstanceAccessInfo(ctx, inst.ID, inst.AccessInfoJSON); err != nil {
			return err
		}
	}
	if inst.SpecJSON != "" {
		return repo.UpdateInstanceSpec(ctx, inst.ID, inst.SpecJSON)
	}
	return nil
}
