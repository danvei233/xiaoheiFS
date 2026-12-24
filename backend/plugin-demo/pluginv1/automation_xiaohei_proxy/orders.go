package main

import (
	"context"
	"fmt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"net/http"
	"strconv"
	"time"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type cycle struct {
	ID     int64
	Months int
	Active bool
	Min    int `json:"min_qty"`
	Max    int `json:"max_qty"`
}
type catalog struct {
	Regions  []regionDTO
	Plans    []planGroupDTO `json:"plan_groups"`
	Packages []packageDTO
	Cycles   []cycle `json:"billing_cycles"`
}

// Each RPC has its own client. Reuse the same signed catalog snapshot while
// resolving the selected line, SKU and billing cycle.
func (c *Client) loadCatalog(ctx context.Context) (*catalog, error) {
	if c.catalog != nil {
		return c.catalog, nil
	}
	var data catalog
	q := map[string]string{"goods_type_id": strconv.FormatInt(c.goodsTypeID, 10)}
	err := c.openJSON(ctx, http.MethodGet, "/api/v1/open/catalog", q, nil, &data)
	if err != nil {
		if c.adminAPIKey == "" || c.lastStatus != 404 {
			return nil, err
		}
		// Compatibility with upstream versions before signed catalogs.
		var regions struct{ Items []regionDTO }
		var plans struct{ Items []planGroupDTO }
		var pkgs struct{ Items []packageDTO }
		for _, req := range []struct {
			path string
			v    any
		}{{"regions", &regions}, {"plan-groups", &plans}, {"packages", &pkgs}} {
			if err := c.adminJSON(ctx, "GET", "/admin/api/v1/"+req.path, q, nil, req.v); err != nil {
				return nil, err
			}
		}
		data.Regions = regions.Items
		data.Plans = plans.Items
		data.Packages = pkgs.Items
	}
	c.catalog = &data
	return &data, nil
}
func (c *Client) images(ctx context.Context, lineID int64) ([]imageDTO, error) {
	var resp struct{ Items []imageDTO }
	q := map[string]string{"line_id": strconv.FormatInt(lineID, 10)}
	err := c.openJSON(ctx, "GET", "/api/v1/open/system-images", q, nil, &resp)
	if err != nil && c.lastStatus == 404 && c.adminAPIKey != "" {
		err = c.adminJSON(ctx, "GET", "/admin/api/v1/system-images", q, nil, &resp)
	}
	return resp.Items, err
}

func monthsBetween(start, end time.Time) int {
	if !end.After(start) {
		return 0
	}
	// The finance server uses calendar months for creation and 30 days for renewals.
	return maxInt(1, int(end.Sub(start).Hours()/24/30.4375+0.5))
}
func (c *Client) billing(months int) (int64, int, error) {
	if months <= 0 {
		return 0, 0, fmt.Errorf("invalid billing period")
	}
	var best cycle
	for _, v := range c.catalog.Cycles {
		if !v.Active || v.Months <= 0 || months%v.Months != 0 {
			continue
		}
		qty := months / v.Months
		if qty >= v.Min && (v.Max == 0 || qty <= v.Max) && v.Months > best.Months {
			best = v
		}
	}
	if best.ID > 0 {
		return best.ID, months / best.Months, nil
	}
	if months == 1 && len(c.catalog.Cycles) == 0 {
		return 0, 1, nil
	}
	return 0, 0, fmt.Errorf("upstream has no matching %d-month cycle", months)
}

type orderResult struct {
	Order struct {
		ID     int64
		Status string
	}
	Items []struct {
		ID        int64
		PackageID int64 `json:"package_id"`
		SystemID  int64 `json:"system_id"`
	}
}

func (c *Client) findItem(ctx context.Context, id int64) (int64, error) {
	items, err := c.listVPS(ctx)
	if err != nil {
		return 0, err
	}
	var found int64
	for _, v := range items {
		if v.OrderItemID != id {
			continue
		}
		if found != 0 || v.ID <= 0 {
			return 0, fmt.Errorf("ambiguous upstream order item %d", id)
		}
		found = v.ID
	}
	return found, nil
}

func (a *automationServer) QueryTask(ctx context.Context, req *pluginv1.QueryTaskRequest) (*pluginv1.OperationResult, error) {
	if req.TaskId == "" {
		return nil, status.Error(codes.Unimplemented, "no upstream task reference")
	}
	c, err := a.core.newClient()
	if err != nil {
		return nil, err
	}
	var orderID, itemID int64
	if _, err = fmt.Sscanf(req.TaskId, "xh-create:%d:%d", &orderID, &itemID); err != nil || orderID <= 0 || itemID <= 0 || req.TaskId != fmt.Sprintf("xh-create:%d:%d", orderID, itemID) {
		return nil, fmt.Errorf("missing upstream order reference")
	}
	result := &pluginv1.OperationResult{Ok: true, TaskId: req.TaskId, Action: "create_host", TaskStatus: "pending"}
	var data orderResult
	err = c.openJSON(ctx, "GET", fmt.Sprintf("/api/v1/open/orders/%d", orderID), nil, nil, &data)
	if err == nil {
		if data.Order.ID != orderID || len(data.Items) != 1 || data.Items[0].ID != itemID {
			return nil, fmt.Errorf("order item mismatch")
		}
		switch data.Order.Status {
		case "failed", "rejected", "canceled":
			result.TaskStatus = "failed"
			result.FailureReason = "upstream order " + data.Order.Status
			return result, nil
		}
	} else if c.lastStatus != 404 {
		return nil, err
	}
	host, err := c.findItem(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if host > 0 {
		if req.InstanceId != 0 && req.InstanceId != host {
			return nil, fmt.Errorf("order host mismatch")
		}
		result.HostId = host
		result.TaskStatus = "succeeded"
	}
	return result, nil
}

func setCreateKey(ctx context.Context, r *http.Request) {
	if keys := metadata.ValueFromIncomingContext(ctx, "xh-request-id"); len(keys) > 0 {
		r.Header.Set("Idempotency-Key", keys[0])
	}
}

// Instant orders have already passed balance payment when the API returns.
// The order itself may still be awaiting upstream approval.
func (c *Client) submitOrder(ctx context.Context, kind string, body any) error {
	var r orderResult
	if err := c.openJSON(ctx, "POST", "/api/v1/open/orders/instant/"+kind, nil, body, &r); err != nil {
		return err
	}
	if r.Order.ID <= 0 {
		return fmt.Errorf("结果未知，未收到上游订单编号")
	}
	switch r.Order.Status {
	case "failed", "rejected", "canceled":
		return fmt.Errorf("上游订单 %d 已失败", r.Order.ID)
	}
	return nil
}
