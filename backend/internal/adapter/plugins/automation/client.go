package automation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	"xiaoheiplay/internal/adapter/plugins/core"
	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/pkg/provider"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type PluginInstanceClient struct {
	goods      appports.GoodsTypeRepository
	binding    domain.GoodsType
	mgr        *plugins.Manager
	pluginID   string
	instanceID string
	timeout    time.Duration
	settings   appports.SettingsRepository
	autoLogs   appports.AutomationLogRepository
}

func NewPluginInstanceClient(mgr *plugins.Manager, pluginID, instanceID string, settings appports.SettingsRepository, autoLogs appports.AutomationLogRepository) *PluginInstanceClient {
	return &PluginInstanceClient{
		mgr:        mgr,
		pluginID:   strings.TrimSpace(pluginID),
		instanceID: strings.TrimSpace(instanceID),
		timeout:    12 * time.Second,
		settings:   settings,
		autoLogs:   autoLogs,
	}
}

func (c *PluginInstanceClient) withTimeout(ctx context.Context, action string) (context.Context, context.CancelFunc) {
	budget := c.timeout
	if c.pluginID == "mofang_openapi" || c.pluginID == "xiaohei_proxy" || c.pluginID == "mofang_cloud" {
		switch action {
		case "automation.CreateInstance", "automation.ListPackages", "automation.ListImages", "automation.ElasticUpdate", "automation.Renew":
			budget = 90 * time.Second
		}
	}
	// A control request can include authentication, NAT lookup, status checks
	// and a slow upstream module call. Preserve any shorter caller deadline.
	if c.pluginID == "mofang_openapi" || c.pluginID == "mofang_cloud" {
		switch action {
		case "automation.QueryTask", "automation.ListInstancesSimple", "automation.ListAreas", "automation.ListLines",
			"automation.GetInstance", "automation.Start", "automation.Shutdown", "automation.Reboot",
			"automation.ResetPassword", "automation.Rebuild", "automation.Destroy", "automation.GetVNCURL",
			"automation.Lock", "automation.Unlock", "automation.GetPanelURL", "automation.ListPortMappings", "automation.AddPortMapping", "automation.DeletePortMapping":
			budget = 90 * time.Second
		}
	}
	if budget <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, budget)
}

func (c *PluginInstanceClient) client(ctx context.Context) (pluginv1.AutomationServiceClient, error) {
	if c.mgr == nil {
		return nil, fmt.Errorf("plugin manager missing")
	}
	if c.goods != nil {
		return c.mgr.GoodsClient(ctx, c.goods, c.binding)
	}
	cli, _, err := c.mgr.GetAutomationClient(ctx, c.pluginID, c.instanceID)
	return cli, err
}

func (c *PluginInstanceClient) call(ctx context.Context, action string, req proto.Message, fn func(context.Context, pluginv1.AutomationServiceClient) (proto.Message, error)) (proto.Message, error) {
	cli, err := c.client(ctx)
	if err != nil {
		c.logRPC(ctx, action, req, nil, 0, err)
		return nil, err
	}
	cctx, cancel := c.withTimeout(ctx, action)
	defer cancel()
	if id := appshared.RequestID(ctx); id != "" && action != "automation.QueryTask" {
		cctx = metadata.AppendToOutgoingContext(cctx, "xh-request-id", id)
	}
	start := time.Now()
	resp, err := fn(cctx, cli)
	if r, ok := resp.(interface {
		GetTaskId() string
		GetTaskStatus() string
	}); ok && action != "automation.QueryTask" && err == nil {
		appshared.RecordReceipt(ctx, r.GetTaskId(), r.GetTaskStatus())
	}
	if c.pluginID == "mofang_cloud" && action == "automation.GetInstance" && err != nil {
		err = cloudReadError(err)
	}
	err = mapUnimplemented(err)
	err = mapRPCBusinessError(err)
	c.logRPC(ctx, action, req, resp, time.Since(start), err)
	return resp, err
}

func ensureOpOK(resp proto.Message) error {
	if op, ok := resp.(*pluginv1.OperationResult); ok && op != nil {
		// Backward compatibility: old plugins may return legacy Empty payload and
		// decode into zero-value OperationResult on the host side.
		if !op.GetOk() && strings.TrimSpace(op.GetErrorCode()) == "" && strings.TrimSpace(op.GetErrorMessage()) == "" {
			return nil
		}
		if op.GetOk() {
			return nil
		}
		msg := strings.TrimSpace(op.GetErrorMessage())
		if msg == "" {
			msg = "operation failed"
		}
		code := strings.TrimSpace(op.GetErrorCode())
		if code != "" {
			return fmt.Errorf("%s (%s)", msg, code)
		}
		return fmt.Errorf("%s", msg)
	}
	empty, ok := resp.(*pluginv1.Empty)
	if !ok || empty == nil {
		return nil
	}
	status := strings.ToLower(strings.TrimSpace(empty.GetStatus()))
	if status == "" || status == "ok" || status == "success" || status == "succeeded" || status == "1" || status == "200" {
		return nil
	}
	msg := strings.TrimSpace(empty.GetMsg())
	if msg == "" {
		msg = "operation failed"
	}
	if other := strings.TrimSpace(empty.GetOther()); other != "" {
		return fmt.Errorf("%s (%s)", msg, other)
	}
	return fmt.Errorf("%s", msg)
}

func (c *PluginInstanceClient) Provider(ctx context.Context) (provider.Schema, error) {
	if c.goods == nil {
		return provider.Schema{}, nil
	}
	return c.mgr.GoodsProvider(ctx, c.goods, c.binding)
}
func (c *PluginInstanceClient) CreateHost(ctx context.Context, req appshared.AutomationCreateHostRequest) (appshared.AutomationCreateHostResult, error) {
	pb := &pluginv1.CreateInstanceRequest{ProviderValuesJson: req.ProviderValuesJSON,
		LineId:        req.LineID,
		PackageId:     req.PackageID,
		ImageId:       req.ImageID,
		Os:            req.OS,
		Name:          req.HostName,
		Password:      req.SysPwd,
		VncPassword:   req.VNCPwd,
		ExpireAtUnix:  req.ExpireTime.Unix(),
		PortNum:       int32(req.PortNum),
		Cpu:           int32(req.CPU),
		MemoryGb:      int32(req.MemoryGB),
		DiskGb:        int32(req.DiskGB),
		BandwidthMbps: int32(req.Bandwidth),
	}
	if q := req.Quotas; q != nil {
		pb.Snapshot, pb.Backups, pb.PortSpecified = q.Snapshot, q.Backups, q.PortSpecified
	}
	respAny, err := c.call(ctx, "automation.CreateInstance", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.CreateInstance(cctx, pb)
	})
	if err != nil {
		return appshared.AutomationCreateHostResult{}, err
	}
	resp := respAny.(*pluginv1.CreateInstanceResponse)
	return appshared.AutomationCreateHostResult{HostID: resp.GetInstanceId(), Raw: map[string]any{"instance_id": resp.GetInstanceId()}}, nil
}

func (c *PluginInstanceClient) GetHostInfo(ctx context.Context, hostID int64) (appshared.AutomationHostInfo, error) {
	pb := &pluginv1.GetInstanceRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.GetInstance", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.GetInstance(cctx, pb)
	})
	if err != nil {
		if confirmedMissingHost(c.pluginID, err, "/hostinfo") {
			return appshared.AutomationHostInfo{}, domain.ErrUpstreamHostMissing
		}
		return appshared.AutomationHostInfo{}, err
	}
	resp := respAny.(*pluginv1.GetInstanceResponse)
	inst := resp.GetInstance()
	var expire *time.Time
	if inst.GetExpireAtUnix() > 0 {
		t := time.Unix(inst.GetExpireAtUnix(), 0)
		expire = &t
	}
	return appshared.AutomationHostInfo{
		HostID:                 inst.GetId(),
		UpstreamPanelAvailable: inst.GetUpstreamPanelAvailable(),
		HostName:               inst.GetName(),
		State:                  int(inst.GetState()),
		CPU:                    int(inst.GetCpu()),
		MemoryGB:               int(inst.GetMemoryGb()),
		DiskGB:                 int(inst.GetDiskGb()),
		Bandwidth:              int(inst.GetBandwidthMbps()),
		PanelPassword:          inst.GetPanelPassword(),
		VNCPassword:            inst.GetVncPassword(),
		OSPassword:             inst.GetOsPassword(),
		RemoteIP:               inst.GetRemoteIp(),
		ExpireAt:               expire,
	}, nil
}

func (c *PluginInstanceClient) ListHostSimple(ctx context.Context, searchTag string) ([]appshared.AutomationHostSimple, error) {
	pb := &pluginv1.ListInstancesSimpleRequest{SearchTag: strings.TrimSpace(searchTag)}
	respAny, err := c.call(ctx, "automation.ListInstancesSimple", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.ListInstancesSimple(cctx, pb)
	})
	if err != nil {
		return nil, err
	}
	resp := respAny.(*pluginv1.ListInstancesSimpleResponse)
	out := make([]appshared.AutomationHostSimple, 0, len(resp.GetItems()))
	for _, it := range resp.GetItems() {
		out = append(out, appshared.AutomationHostSimple{ID: it.GetId(), HostName: it.GetName(), IP: it.GetIp()})
	}
	return out, nil
}

func (c *PluginInstanceClient) ElasticUpdate(ctx context.Context, req appshared.AutomationElasticUpdateRequest) error {
	pb := &pluginv1.ElasticUpdateRequest{InstanceId: req.HostID, ProviderValuesJson: req.ProviderValuesJSON}
	if req.CPU != nil {
		pb.Cpu = ptrInt32(int32(*req.CPU))
	}
	if req.MemoryGB != nil {
		pb.MemoryGb = ptrInt32(int32(*req.MemoryGB))
	}
	if req.DiskGB != nil {
		pb.DiskGb = ptrInt32(int32(*req.DiskGB))
	}
	if req.Bandwidth != nil {
		pb.BandwidthMbps = ptrInt32(int32(*req.Bandwidth))
	}
	if req.PortNum != nil {
		pb.PortNum = ptrInt32(int32(*req.PortNum))
	}
	respAny, err := c.call(ctx, "automation.ElasticUpdate", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.ElasticUpdate(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func ptrInt32(v int32) *int32 { return &v }

// QueryTask is an optional extension. Old servers return codes.Unimplemented.
func (c *PluginInstanceClient) QueryTask(ctx context.Context, hostID int64, taskID string) (appshared.TaskReceipt, error) {
	return c.LookupTask(ctx, hostID, taskID, "")
}
func (c *PluginInstanceClient) ControllerID() string { return c.pluginID + "/" + c.instanceID }

func (c *PluginInstanceClient) LookupTask(ctx context.Context, hostID int64, taskID, requestID string) (appshared.TaskReceipt, error) {
	req := &pluginv1.QueryTaskRequest{InstanceId: hostID, TaskId: taskID, RequestId: requestID}
	r, err := c.call(ctx, "automation.QueryTask", req, func(ctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.QueryTask(ctx, req)
	})
	if err != nil {
		return appshared.TaskReceipt{}, err
	}
	op, ok := r.(*pluginv1.OperationResult)
	if !ok || op.GetTaskId() == "" || taskID != "" && op.GetTaskId() != taskID || hostID != 0 && op.HostId != 0 && op.HostId != hostID {
		return appshared.TaskReceipt{}, appshared.ErrInvalidInput
	}
	result := appshared.TaskReceipt{ID: op.TaskId, Status: strings.ToLower(strings.TrimSpace(op.TaskStatus)), HostID: op.HostId, RequestID: requestID, Action: op.Action, Deleted: op.Deleted, FailureReason: op.FailureReason, Controller: c.ControllerID(), RecoveryPointID: op.RecoveryPointId, SubmittedAt: op.SubmittedAt, StartedAt: op.StartedAt, FinishedAt: op.FinishedAt}
	if err := result.DecodeActual(op.ActualConfigJson); err != nil {
		return appshared.TaskReceipt{}, err
	}
	return result, ensureOpOK(op)
}

// VPSRefundAllowed uses the current encrypted configuration, including for old orders.
func (c *PluginInstanceClient) VPSRefundAllowed(ctx context.Context) bool {
	if c.goods != nil && c.pluginID == "mofang_openapi" {
		return c.mgr.GoodsRefundAllowed(ctx, c.goods, c.binding)
	}
	return c.pluginID != "mofang_openapi" || c.mgr != nil && c.mgr.FinanceRefundAllowed(ctx, c.instanceID)
}
