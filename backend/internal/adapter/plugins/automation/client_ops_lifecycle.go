package automation

import (
	"context"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func (c *PluginInstanceClient) RenewHost(ctx context.Context, hostID int64, nextDueDate time.Time) error {
	pb := &pluginv1.RenewRequest{InstanceId: hostID, NextDueAtUnix: nextDueDate.Unix()}
	respAny, err := c.call(ctx, "automation.Renew", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Renew(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) LockHost(ctx context.Context, hostID int64) error {
	pb := &pluginv1.LockRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.Lock", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Lock(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) UnlockHost(ctx context.Context, hostID int64) error {
	pb := &pluginv1.UnlockRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.Unlock", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Unlock(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) DeleteHost(ctx context.Context, hostID int64) error {
	pb := &pluginv1.DestroyRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.Destroy", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Destroy(cctx, pb)
	})
	return destroyResult(c.pluginID, respAny, err)
}

// Preserve the distinction between an absent host and other destroy failures.
// Refund callers must still see an error when no host was destroyed.
func destroyResult(pluginID string, resp proto.Message, err error) error {
	if err != nil {
		// Lightboat reports an absent record as a business error in an HTTP 200 response.
		// Never infer host absence from a transport error, a generic 404 or raw trace text.
		if confirmedMissingHost(pluginID, err, "/delete") {
			return domain.ErrUpstreamHostMissing
		}
		return err
	}
	if op, ok := resp.(*pluginv1.OperationResult); ok && !op.GetOk() {
		switch strings.ToUpper(strings.TrimSpace(op.GetErrorCode())) {
		case "HOST_NOT_FOUND", "VPS_NOT_FOUND":
			return domain.ErrUpstreamHostMissing
		}
	}
	return ensureOpOK(resp)
}

func (c *PluginInstanceClient) StartHost(ctx context.Context, hostID int64) error {
	pb := &pluginv1.StartRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.Start", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Start(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) ShutdownHost(ctx context.Context, hostID int64) error {
	pb := &pluginv1.ShutdownRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.Shutdown", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Shutdown(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) RebootHost(ctx context.Context, hostID int64) error {
	pb := &pluginv1.RebootRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.Reboot", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Reboot(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) ResetOS(ctx context.Context, hostID int64, templateID int64, password string) error {
	pb := &pluginv1.RebuildRequest{InstanceId: hostID, ImageId: templateID, Password: password}
	respAny, err := c.call(ctx, "automation.Rebuild", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.Rebuild(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) ResetOSPassword(ctx context.Context, hostID int64, password string) error {
	pb := &pluginv1.ResetPasswordRequest{InstanceId: hostID, Password: password}
	respAny, err := c.call(ctx, "automation.ResetPassword", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.ResetPassword(cctx, pb)
	})
	if err != nil {
		return err
	}
	return ensureOpOK(respAny)
}

func (c *PluginInstanceClient) GetPanelURL(ctx context.Context, hostName string, panelPassword string) (string, error) {
	return c.getPanelURL(ctx, &pluginv1.GetPanelURLRequest{InstanceName: hostName, PanelPassword: panelPassword})
}

// GetBoundPanelURL requests a one-time client link by the financial host ID.
func (c *PluginInstanceClient) GetBoundPanelURL(ctx context.Context, id int64) (string, error) {
	return c.getPanelURL(ctx, &pluginv1.GetPanelURLRequest{InstanceId: id})
}

func (c *PluginInstanceClient) getPanelURL(ctx context.Context, pb *pluginv1.GetPanelURLRequest) (string, error) {
	respAny, err := c.call(ctx, "automation.GetPanelURL", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.GetPanelURL(cctx, pb)
	})
	if err != nil {
		return "", err
	}
	resp := respAny.(*pluginv1.GetPanelURLResponse)
	return resp.GetUrl(), nil
}

func (c *PluginInstanceClient) GetVNCURL(ctx context.Context, hostID int64) (string, error) {
	pb := &pluginv1.GetVNCURLRequest{InstanceId: hostID}
	respAny, err := c.call(ctx, "automation.GetVNCURL", pb, func(cctx context.Context, cli pluginv1.AutomationServiceClient) (proto.Message, error) {
		return cli.GetVNCURL(cctx, pb)
	})
	if err != nil {
		return "", err
	}
	resp := respAny.(*pluginv1.GetVNCURLResponse)
	return resp.GetUrl(), nil
}

var _ appshared.AutomationClient = (*PluginInstanceClient)(nil)

func confirmedMissingHost(pluginID string, err error, suffix string) bool {
	if pluginID != "lightboat" || err == nil {
		return false
	}
	_, response, action, _, ok := extractHTTPTrace(err)
	if !ok || !strings.HasPrefix(action, "POST /") || !strings.HasSuffix(action, suffix) || response["status"] != float64(200) {
		return false
	}
	body, _ := response["body_json"].(map[string]any)
	return body["code"] == float64(0) && body["msg"] == "找不到对应的记录，请刷新后重试"
}
