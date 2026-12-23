package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/money"
)

type Client struct {
	// Each automation RPC constructs its own client.
	operationData json.RawMessage
	baseURL       string
	apiKey        string
	http          *http.Client
	logFn         func(context.Context, HTTPLogEntry)
}

func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 12 * time.Second
	}
	return &Client{
		baseURL: normalizeBaseURL(baseURL),
		apiKey:  apiKey,
		http: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) WithLogger(fn func(context.Context, HTTPLogEntry)) *Client {
	c.logFn = fn
	return c
}

type apiResponse struct {
	Code   int             `json:"code"`
	Msg    string          `json:"msg"`
	Data   json.RawMessage `json:"data"`
	Status any             `json:"status"`
	Other  json.RawMessage `json:"other"`
}

type findPortResponse struct {
	Code    int     `json:"code"`
	Msg     string  `json:"msg"`
	Content []int64 `json:"content"`
	Type    string  `json:"type"`
}

type HTTPLogEntry struct {
	Action   string
	Request  map[string]any
	Response map[string]any
	Success  bool
	Message  string
}

type hostInfoResp struct {
	ID            int64  `json:"id"`
	HostName      string `json:"host_name"`
	State         int    `json:"state"`
	CPU           int    `json:"cpu"`
	MemoryGB      int    `json:"memory"`
	DiskGB        int    `json:"hard_disks"`
	Bandwidth     int    `json:"bandwidth"`
	PanelPassword string `json:"panel_password"`
	VNCPassword   string `json:"vnc_password"`
	OSPassword    string `json:"os_password"`
	RemoteIP      string `json:"remote_ip"`
	EndTime       string `json:"end_time"`
}

type hostListItem struct {
	ID       int64  `json:"id"`
	HostName string `json:"host_name"`
	IP       string `json:"ip"`
}

type lineItem struct {
	AreaName    string            `json:"area_name"`
	ID          int64             `json:"id"`
	LineID      int64             `json:"line_id"`
	ThirdLineID int64             `json:"third_line_id"`
	LineName    string            `json:"line_name"`
	Name        string            `json:"name"`
	Remark      string            `json:"remark"`
	LineAPI     string            `json:"line_api"`
	AreaID      int64             `json:"area_id"`
	State       int               `json:"state"`
	ImageIDs    optionalInt64List `json:"image_ids"`
}

type imageItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type areaItem struct {
	AreaID int64  `json:"area_id"`
	Label  string `json:"name"`
	ID     int64  `json:"id"`
	Name   string `json:"area_name"`
	State  int    `json:"state"`
}
type productItem struct {
	ID         int64  `json:"id"`
	Name       string `json:"product_name"`
	CPU        int    `json:"host_cpu"`
	MemoryGB   int    `json:"host_ram"`
	DiskGB     int    `json:"host_data"`
	Bandwidth  int    `json:"bandwidth"`
	NatPortNum *int   `json:"nat_port_num"`
	domain.PackageQuotas
	Price json.RawMessage `json:"price"`
}

type monitorResp struct {
	StorageStats float64         `json:"StorageStats"`
	NetworkStats json.RawMessage `json:"NetworkStats"`
	CpuStats     float64         `json:"CpuStats"`
	MemoryStats  float64         `json:"MemoryStats"`
	Traffic      json.RawMessage `json:"Traffic"`
}

func (c *Client) CreateHost(ctx context.Context, req appshared.AutomationCreateHostRequest) (appshared.AutomationCreateHostResult, error) {
	params := url.Values{}
	params.Set("line_id", strconv.FormatInt(req.LineID, 10))
	params.Set("os", req.OS)
	params.Set("cpu", strconv.Itoa(req.CPU))
	params.Set("memory", strconv.Itoa(req.MemoryGB))
	params.Set("hard_disks", strconv.Itoa(req.DiskGB))
	params.Set("bandwidth", strconv.Itoa(req.Bandwidth))
	params.Set("expire_time", req.ExpireTime.Format("2006-01-02 15:04:05"))
	if req.HostName != "" {
		params.Set("host_name", req.HostName)
	}
	if req.SysPwd != "" {
		params.Set("sys_pwd", req.SysPwd)
	}
	if req.VNCPwd != "" {
		params.Set("vnc_pwd", req.VNCPwd)
	}
	if req.PortNum > 0 || (req.Quotas != nil && req.Quotas.PortSpecified) {
		params.Set("port_num", strconv.Itoa(req.PortNum))
	}
	if req.Snapshot > 0 {
		params.Set("snapshot", strconv.Itoa(req.Snapshot))
	}
	if req.Backups > 0 {
		params.Set("backups", strconv.Itoa(req.Backups))
	}

	// A zero from an imported package must override a nonzero line default.
	if q := req.Quotas; q != nil {
		if q.Snapshot != nil {
			params.Set("snapshot", strconv.Itoa(int(*q.Snapshot)))
		}
		if q.Backups != nil {
			params.Set("backups", strconv.Itoa(int(*q.Backups)))
		}
	}
	endpoint := c.baseURL + "/create_host?" + params.Encode()
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, nil, "")
	if err != nil {
		return appshared.AutomationCreateHostResult{}, err
	}
	if resp.Code != 1 {
		return appshared.AutomationCreateHostResult{}, fmt.Errorf("automation error: %s", resp.Msg)
	}
	result := appshared.AutomationCreateHostResult{}
	if len(resp.Data) > 0 {
		var data map[string]any
		if err := json.Unmarshal(resp.Data, &data); err == nil {
			if v, ok := data["host_id"]; ok {
				result.HostID = toInt64(v)
			} else if v, ok := data["id"]; ok {
				result.HostID = toInt64(v)
			}
			result.Raw = data
		}
	}
	return result, nil
}

func (c *Client) GetHostInfo(ctx context.Context, hostID int64) (appshared.AutomationHostInfo, error) {
	form := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(form, hostID)
	endpoint := c.baseURL + "/hostinfo"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return appshared.AutomationHostInfo{}, err
	}
	if resp.Code != 1 {
		if strings.Contains(resp.Msg, "创建中") {
			return appshared.AutomationHostInfo{HostID: hostID, State: 0}, nil
		}
		return appshared.AutomationHostInfo{}, fmt.Errorf("automation error: %s", resp.Msg)
	}
	var data hostInfoResp
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return appshared.AutomationHostInfo{}, err
	}
	var expire *time.Time
	if data.EndTime != "" {
		if t, err := time.Parse("2006-01-02", data.EndTime); err == nil {
			expire = &t
		}
	}
	return appshared.AutomationHostInfo{
		HostID:        data.ID,
		HostName:      data.HostName,
		State:         data.State,
		CPU:           data.CPU,
		MemoryGB:      data.MemoryGB,
		DiskGB:        data.DiskGB,
		Bandwidth:     data.Bandwidth,
		PanelPassword: data.PanelPassword,
		VNCPassword:   data.VNCPassword,
		OSPassword:    data.OSPassword,
		RemoteIP:      data.RemoteIP,
		ExpireAt:      expire,
	}, nil
}

func (c *Client) ListHostSimple(ctx context.Context, searchTag string) ([]appshared.AutomationHostSimple, error) {
	params := url.Values{}
	params.Set("limit", "50")
	params.Set("pages", "1")
	if searchTag != "" {
		params.Set("search_tag", searchTag)
	}
	endpoint := c.baseURL + "/hostlist?" + params.Encode()
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	var items []hostListItem
	if err := json.Unmarshal(resp.Data, &items); err != nil {
		return nil, err
	}
	var out []appshared.AutomationHostSimple
	for _, item := range items {
		out = append(out, appshared.AutomationHostSimple{ID: item.ID, HostName: item.HostName, IP: item.IP})
	}
	return out, nil
}

func (c *Client) ElasticUpdate(ctx context.Context, req appshared.AutomationElasticUpdateRequest) error {
	params := url.Values{}
	params.Set("host_id", strconv.FormatInt(req.HostID, 10))
	if req.CPU != nil {
		params.Set("cpu", strconv.Itoa(*req.CPU))
	}
	if req.MemoryGB != nil {
		params.Set("memory", strconv.Itoa(*req.MemoryGB))
	}
	if req.DiskGB != nil {
		params.Set("hard_disks", strconv.Itoa(*req.DiskGB))
	}
	if req.Bandwidth != nil {
		params.Set("bandwidth", strconv.Itoa(*req.Bandwidth))
	}
	if req.PortNum != nil {
		params.Set("port_num", strconv.Itoa(*req.PortNum))
	}
	endpoint := c.baseURL + "/elastic_update?" + params.Encode()
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, nil, "")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) RenewHost(ctx context.Context, hostID int64, nextDueDate time.Time) error {
	form := url.Values{}
	setHostID(form, hostID)
	form.Set("nextduedate", nextDueDate.Format("2006-01-02 15:04:05"))
	endpoint := c.baseURL + "/renew"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) StartHost(ctx context.Context, hostID int64) error {
	return c.simpleHostAction(ctx, "/start", hostID)
}

func (c *Client) ShutdownHost(ctx context.Context, hostID int64) error {
	return c.simpleHostAction(ctx, "/shutdown", hostID)
}

func (c *Client) RebootHost(ctx context.Context, hostID int64) error {
	return c.simpleHostAction(ctx, "/reboot", hostID)
}

func (c *Client) ResetOS(ctx context.Context, hostID int64, templateID int64, password string) error {
	form := url.Values{}
	setHostID(form, hostID)
	form.Set("template_id", strconv.FormatInt(templateID, 10))
	if password != "" {
		form.Set("password", password)
	}
	endpoint := c.baseURL + "/reset_os"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) ResetOSPassword(ctx context.Context, hostID int64, password string) error {
	form := url.Values{}
	setHostID(form, hostID)
	if password != "" {
		form.Set("password", password)
	}
	endpoint := c.baseURL + "/reset_password"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) ListSnapshots(ctx context.Context, hostID int64) ([]appshared.AutomationSnapshot, error) {
	form := url.Values{}
	setHostID(form, hostID)
	endpoint := c.baseURL + "/snapshot_list"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	items, err := parseAutomationList(resp.Data)
	if err != nil {
		return nil, err
	}
	out := make([]appshared.AutomationSnapshot, 0, len(items))
	for _, item := range items {
		out = append(out, appshared.AutomationSnapshot(item))
	}
	return out, nil
}

func (c *Client) CreateSnapshot(ctx context.Context, hostID int64) error {
	form := url.Values{}
	setHostID(form, hostID)
	endpoint := c.baseURL + "/snapshot_add"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) DeleteSnapshot(ctx context.Context, hostID int64, snapshotID int64) error {
	form := url.Values{}
	setHostID(form, hostID)
	form.Set("id", strconv.FormatInt(snapshotID, 10))
	endpoint := c.baseURL + "/snapshot_del"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) RestoreSnapshot(ctx context.Context, hostID int64, snapshotID int64) error {
	form := url.Values{}
	setHostID(form, hostID)
	form.Set("id", strconv.FormatInt(snapshotID, 10))
	endpoint := c.baseURL + "/snapshot_restore"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) ListBackups(ctx context.Context, hostID int64) ([]appshared.AutomationBackup, error) {
	form := url.Values{}
	setHostID(form, hostID)
	endpoint := c.baseURL + "/backups_list"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	items, err := parseAutomationList(resp.Data)
	if err != nil {
		return nil, err
	}
	out := make([]appshared.AutomationBackup, 0, len(items))
	for _, item := range items {
		out = append(out, appshared.AutomationBackup(item))
	}
	return out, nil
}

func (c *Client) CreateBackup(ctx context.Context, hostID int64) error {
	form := url.Values{}
	setHostID(form, hostID)
	endpoint := c.baseURL + "/backups_add"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) DeleteBackup(ctx context.Context, hostID int64, backupID int64) error {
	form := url.Values{}
	setHostID(form, hostID)
	form.Set("id", strconv.FormatInt(backupID, 10))
	endpoint := c.baseURL + "/backups_del"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) RestoreBackup(ctx context.Context, hostID int64, backupID int64) error {
	form := url.Values{}
	setHostID(form, hostID)
	form.Set("id", strconv.FormatInt(backupID, 10))
	endpoint := c.baseURL + "/backups_restore"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) ListFirewallRules(ctx context.Context, hostID int64) ([]appshared.AutomationFirewallRule, error) {
	form := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(form, hostID)
	endpoint := c.baseURL + "/security_acl_list"
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint+"?"+form.Encode(), nil, "")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	items, err := parseAutomationList(resp.Data)
	if err != nil {
		return nil, err
	}
	out := make([]appshared.AutomationFirewallRule, 0, len(items))
	for _, item := range items {
		out = append(out, appshared.AutomationFirewallRule(item))
	}
	return out, nil
}

func (c *Client) AddFirewallRule(ctx context.Context, req appshared.AutomationFirewallRuleCreate) error {
	form := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(form, req.HostID)
	if req.Direction != "" {
		form.Set("direction", req.Direction)
	}
	if req.Protocol != "" {
		form.Set("protocol", req.Protocol)
	}
	if req.Method != "" {
		form.Set("method", req.Method)
	}
	if req.Port != "" {
		form.Set("port", req.Port)
	}
	if req.IP != "" {
		form.Set("ip", req.IP)
	}
	if req.Priority > 0 {
		form.Set("priority", strconv.Itoa(req.Priority))
	}
	endpoint := c.baseURL + "/security_acl_add"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) DeleteFirewallRule(ctx context.Context, hostID int64, ruleID int64) error {
	form := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(form, hostID)
	form.Set("id", strconv.FormatInt(ruleID, 10))
	endpoint := c.baseURL + "/security_acl_del"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) ListPortMappings(ctx context.Context, hostID int64) ([]appshared.AutomationPortMapping, error) {
	form := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(form, hostID)
	endpoint := c.baseURL + "/nat_acl_list"
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint+"?"+form.Encode(), nil, "")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	items, err := parseAutomationList(resp.Data)
	if err != nil {
		return nil, err
	}
	out := make([]appshared.AutomationPortMapping, 0, len(items))
	for _, item := range items {
		out = append(out, appshared.AutomationPortMapping(item))
	}
	return out, nil
}

func (c *Client) AddPortMapping(ctx context.Context, req appshared.AutomationPortMappingCreate) error {
	form := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(form, req.HostID)
	if req.Name != "" {
		form.Set("name", req.Name)
	}
	if req.Sport != "" {
		form.Set("sport", req.Sport)
	}
	if req.Dport > 0 {
		form.Set("dport", strconv.FormatInt(req.Dport, 10))
	}
	endpoint := c.baseURL + "/add_port_host"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) DeletePortMapping(ctx context.Context, hostID int64, mappingID int64) error {
	form := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(form, hostID)
	form.Set("id", strconv.FormatInt(mappingID, 10))
	endpoint := c.baseURL + "/remove_port_host"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) FindPortCandidates(ctx context.Context, hostID int64, keywords string) ([]int64, error) {
	params := url.Values{}
	// automation endpoints are inconsistent about host_id vs hostid
	setHostID(params, hostID)
	if strings.TrimSpace(keywords) != "" {
		params.Set("keywords", strings.TrimSpace(keywords))
	}
	endpoint := c.baseURL + "/findport?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.apiKey)
	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		c.emitLog(ctx, http.MethodGet, endpoint, req.Header, "", nil, nil, time.Since(start), err)
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.emitLog(ctx, http.MethodGet, endpoint, req.Header, "", resp, nil, time.Since(start), err)
		return nil, err
	}
	var parsed findPortResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		c.emitLog(ctx, http.MethodGet, endpoint, req.Header, "", resp, body, time.Since(start), err)
		return nil, fmt.Errorf("decode response: %w", err)
	}
	c.emitLog(ctx, http.MethodGet, endpoint, req.Header, "", resp, body, time.Since(start), nil)
	if parsed.Code != 0 {
		msg := parsed.Msg
		if strings.TrimSpace(msg) == "" {
			msg = "findport failed"
		}
		return nil, fmt.Errorf("automation error: %s", msg)
	}
	if parsed.Content == nil {
		return []int64{}, nil
	}
	return parsed.Content, nil
}

func (c *Client) LockHost(ctx context.Context, hostID int64) error {
	return c.simpleHostAction(ctx, "/lock", hostID)
}

func (c *Client) UnlockHost(ctx context.Context, hostID int64) error {
	return c.simpleHostAction(ctx, "/unlock", hostID)
}

func (c *Client) DeleteHost(ctx context.Context, hostID int64) error {
	return c.simpleHostAction(ctx, "/delete", hostID)
}

func (c *Client) simpleHostAction(ctx context.Context, path string, hostID int64) error {
	form := url.Values{}
	setHostID(form, hostID)
	endpoint := c.baseURL + path
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return err
	}
	if resp.Code != 1 {
		return fmt.Errorf("automation error: %s", resp.Msg)
	}
	return nil
}

func (c *Client) GetPanelURL(ctx context.Context, hostName string, panelPassword string) (string, error) {
	form := url.Values{}
	form.Set("host_name", hostName)
	form.Set("panel_password", panelPassword)
	endpoint := c.baseURL + "/panel"
	client := &http.Client{
		Timeout: c.http.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("apikey", c.apiKey)
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		c.emitLog(ctx, http.MethodPost, endpoint, req.Header, form.Encode(), nil, nil, time.Since(start), err)
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.emitLog(ctx, http.MethodPost, endpoint, req.Header, form.Encode(), resp, body, time.Since(start), nil)
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusTemporaryRedirect {
		return "", fmt.Errorf("automation panel failed: %d", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", fmt.Errorf("missing panel location")
	}
	return resolveRedirectURL(c.baseURL, loc), nil
}

func (c *Client) ListImages(ctx context.Context, lineID int64) ([]appshared.AutomationImage, error) {
	endpoint := c.baseURL + "/mirror_image"
	if lineID > 0 {
		endpoint += "?line_id=" + strconv.FormatInt(lineID, 10)
	}
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	var items []imageItem
	if err := json.Unmarshal(resp.Data, &items); err != nil {
		return nil, err
	}
	var out []appshared.AutomationImage
	for _, item := range items {
		out = append(out, appshared.AutomationImage{ImageID: item.ID, Name: item.Name, Type: item.Type})
	}
	return out, nil
}

func (c *Client) getLineImageIDs(ctx context.Context, lineID int64) ([]int64, bool, bool, error) {
	endpoint := c.baseURL + "/line"
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return nil, false, false, err
	}
	if resp.Code != 1 {
		return nil, false, false, fmt.Errorf("automation error: %s", resp.Msg)
	}
	items, err := catalogRows[lineItem](resp.Data)
	if err != nil {
		return nil, false, false, err
	}
	for _, item := range items {
		id := item.ID
		if id <= 0 {
			id = item.LineID
		}
		if id <= 0 {
			id = item.ThirdLineID
		}
		if id == lineID {
			if !item.ImageIDs.Present {
				return nil, true, false, nil
			}
			return item.ImageIDs.Values, true, true, nil
		}
	}
	return nil, false, false, nil
}

type int64List []int64

type optionalInt64List struct {
	Present bool
	Values  int64List
}

func (l *optionalInt64List) UnmarshalJSON(data []byte) error {
	l.Present = true
	return (&l.Values).UnmarshalJSON(data)
}

func (l *int64List) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*l = nil
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") && strings.HasSuffix(trimmed, "\"") {
		raw, err := strconv.Unquote(trimmed)
		if err != nil {
			return err
		}
		parts := strings.Split(raw, ",")
		out := make([]int64, 0, len(parts))
		for _, part := range parts {
			val := strings.TrimSpace(part)
			if val == "" {
				continue
			}
			n, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return err
			}
			out = append(out, n)
		}
		*l = out
		return nil
	}
	if strings.HasPrefix(trimmed, "[") {
		var arr []any
		if err := json.Unmarshal(data, &arr); err != nil {
			return err
		}
		out := make([]int64, 0, len(arr))
		for _, item := range arr {
			switch v := item.(type) {
			case float64:
				out = append(out, int64(v))
			case string:
				n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
				if err != nil {
					return err
				}
				out = append(out, n)
			default:
				return fmt.Errorf("unsupported image_ids item type %T", item)
			}
		}
		*l = out
		return nil
	}
	n, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return err
	}
	*l = []int64{n}
	return nil
}

// PHP controllers can encode IDs and numeric fields as strings and return
// collections keyed by ID. Normalize only known numeric fields, never labels.
func catalogRows[T lineItem | areaItem | productItem](data json.RawMessage) ([]T, error) {
	type row map[string]json.RawMessage
	var rows []row
	if err := json.Unmarshal(data, &rows); err != nil {
		var keyed map[string]row
		if e := json.Unmarshal(data, &keyed); e != nil {
			return nil, err
		}
		for k, r := range keyed {
			if r == nil {
				continue
			}
			var kind T
			missing := len(r["id"]) == 0
			switch any(kind).(type) {
			case areaItem:
				missing = missing && len(r["area_id"]) == 0
			case lineItem:
				missing = missing && len(r["line_id"]) == 0 && len(r["third_line_id"]) == 0
			}
			if missing {
				if id, e := strconv.ParseInt(k, 10, 64); e == nil && id > 0 {
					r["id"] = json.RawMessage(strconv.FormatInt(id, 10))
				}
			}
			rows = append(rows, r)
		}
	}
	out := make([]T, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		for _, field := range []string{"id", "line_id", "third_line_id", "area_id", "state", "host_cpu", "host_ram", "host_data", "bandwidth", "nat_port_num", "snapshot_num", "backup_num", "traffic", "ipnum", "nat_domain_num", "is_nat"} {
			raw := r[field]
			if len(raw) == 0 || raw[0] != '"' {
				continue
			}
			var value string
			if err := json.Unmarshal(raw, &value); err != nil {
				return nil, err
			}
			value = strings.TrimSpace(value)
			if value == "" {
				delete(r, field)
				continue
			}
			v, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid catalog field %s: %w", field, err)
			}
			r[field] = json.RawMessage(strconv.FormatInt(v, 10))
		}
		b, err := json.Marshal(r)
		if err != nil {
			return nil, err
		}
		var item T
		if err = json.Unmarshal(b, &item); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func (c *Client) ListAreas(ctx context.Context) ([]appshared.AutomationArea, error) {
	lines, err := c.lineItems(ctx)
	if err != nil {
		return nil, err
	}
	uniq := map[int64]appshared.AutomationArea{}
	for _, line := range lines {
		if line.AreaID <= 0 {
			continue
		}
		a := uniq[line.AreaID]
		a.ID = line.AreaID
		if a.Name == "" {
			a.Name = strings.TrimSpace(line.AreaName)
		}
		if line.State == 1 {
			a.State = 1
		}
		uniq[a.ID] = a
	}
	for _, a := range uniq {
		if a.Name != "" {
			continue
		}
		// Older controllers have no /area endpoint. Keep line-derived IDs.
		resp, e := c.doRequest(ctx, http.MethodGet, c.baseURL+"/area", nil, "")
		if e == nil && resp.Code == 1 {
			items, _ := catalogRows[areaItem](resp.Data)
			for _, x := range items {
				if x.ID <= 0 {
					x.ID = x.AreaID
				}
				if v, ok := uniq[x.ID]; ok && v.Name == "" {
					v.Name = strings.TrimSpace(x.Name)
					if v.Name == "" {
						v.Name = strings.TrimSpace(x.Label)
					}
					uniq[x.ID] = v
				}
			}
		}
		break
	}
	out := make([]appshared.AutomationArea, 0, len(uniq))
	for _, area := range uniq {
		if area.Name == "" {
			area.Name = fmt.Sprintf("Area %d", area.ID)
		}
		out = append(out, area)
	}
	return out, nil
}

func (c *Client) lineItems(ctx context.Context) ([]lineItem, error) {
	endpoint := c.baseURL + "/line"
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	items, err := catalogRows[lineItem](resp.Data)
	if err != nil {
		return nil, err
	}
	return items, nil
}
func (c *Client) ListLines(ctx context.Context) ([]appshared.AutomationLine, error) {
	items, err := c.lineItems(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]appshared.AutomationLine, 0, len(items))
	for _, item := range items {
		id := item.ID
		if id <= 0 {
			id = item.LineID
		}
		if id <= 0 {
			id = item.ThirdLineID
		}
		name := strings.TrimSpace(item.LineName)
		if name == "" {
			name = strings.TrimSpace(item.Name)
		}
		if name == "" {
			name = strings.TrimSpace(item.Remark)
		}
		if name == "" {
			name = strings.TrimSpace(item.LineAPI)
		}
		if name == "" {
			name = fmt.Sprintf("line-%d", id)
		}
		out = append(out, appshared.AutomationLine{ID: id, Name: name, AreaID: item.AreaID, State: item.State})
	}
	return out, nil
}

func (c *Client) ListProducts(ctx context.Context, lineID int64) ([]appshared.AutomationProduct, error) {
	endpoint := c.baseURL + "/product"
	if lineID > 0 {
		endpoint += "?line_id=" + strconv.FormatInt(lineID, 10)
	}
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.Code != 1 {
		return nil, fmt.Errorf("automation error: %s", resp.Msg)
	}
	raw, err := catalogRows[productItem](resp.Data)
	if err != nil {
		return nil, err
	}
	out := make([]appshared.AutomationProduct, 0, len(raw))
	for _, item := range raw {
		// PHP returns decimal strings, some compatible controllers return JSON numbers.
		priceText := string(item.Price)
		if strings.HasPrefix(priceText, `"`) {
			_ = json.Unmarshal(item.Price, &priceText)
		}
		price, err := money.ParseNumberStringToCents(priceText)
		if err != nil || len(strings.SplitN(strings.TrimSpace(priceText), ".", 2)[0]) > 16 {
			price = 0
		}
		var ports int
		q := item.PackageQuotas
		q.PortSpecified = item.NatPortNum != nil && *item.NatPortNum >= 0
		if q.PortSpecified {
			ports = *item.NatPortNum
		}
		var quotas *domain.PackageQuotas
		if q != (domain.PackageQuotas{}) {
			quotas = &q
		}
		out = append(out, appshared.AutomationProduct{
			Quotas:            quotas,
			ID:                item.ID,
			Name:              item.Name,
			CPU:               item.CPU,
			MemoryGB:          item.MemoryGB,
			DiskGB:            item.DiskGB,
			Bandwidth:         item.Bandwidth,
			Price:             price,
			PortNum:           ports,
			CapacityRemaining: -1,
		})
	}
	return out, nil
}

func (c *Client) GetMonitor(ctx context.Context, hostID int64) (appshared.AutomationMonitor, error) {
	form := url.Values{}
	setHostID(form, hostID)
	endpoint := c.baseURL + "/monitor"
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return appshared.AutomationMonitor{}, err
	}
	if resp.Code != 1 {
		return appshared.AutomationMonitor{}, fmt.Errorf("automation error: %s", resp.Msg)
	}
	var data monitorResp
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return appshared.AutomationMonitor{}, err
	}
	bytesIn, bytesOut := parseNetworkStats(data.NetworkStats)
	return appshared.AutomationMonitor{
		CPUPercent:     int(math.Round(data.CpuStats)),
		MemoryPercent:  int(math.Round(data.MemoryStats)),
		StoragePercent: int(math.Round(data.StorageStats)),
		BytesIn:        bytesIn,
		BytesOut:       bytesOut,
	}, nil
}

func parseNetworkStats(raw json.RawMessage) (int64, int64) {
	if len(raw) == 0 {
		return 0, 0
	}
	var legacy struct {
		BytesSentPersec     int64 `json:"BytesSentPersec"`
		BytesReceivedPersec int64 `json:"BytesReceivedPersec"`
	}
	if err := json.Unmarshal(raw, &legacy); err == nil && (legacy.BytesSentPersec != 0 || legacy.BytesReceivedPersec != 0) {
		return legacy.BytesReceivedPersec, legacy.BytesSentPersec
	}
	var series [][]any
	if err := json.Unmarshal(raw, &series); err != nil || len(series) == 0 {
		return 0, 0
	}
	last := series[len(series)-1]
	if len(last) < 3 {
		return 0, 0
	}
	return toInt64(last[1]), toInt64(last[2])
}

func parseAutomationList(raw json.RawMessage) ([]map[string]any, error) {
	if len(raw) == 0 {
		return []map[string]any{}, nil
	}
	var items []map[string]any
	if err := json.Unmarshal(raw, &items); err == nil {
		return items, nil
	}
	var wrapper map[string]any
	if err := json.Unmarshal(raw, &wrapper); err == nil {
		if list, ok := wrapper["list"]; ok {
			if arr, ok := list.([]any); ok {
				out := make([]map[string]any, 0, len(arr))
				for _, item := range arr {
					if m, ok := item.(map[string]any); ok {
						out = append(out, m)
					}
				}
				return out, nil
			}
		}
	}
	return []map[string]any{}, nil
}

func (c *Client) GetVNCURL(ctx context.Context, hostID int64) (string, error) {
	form := url.Values{}
	setHostID(form, hostID)
	endpoint := c.baseURL + "/vnc_view"
	client := &http.Client{
		Timeout: c.http.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("apikey", c.apiKey)
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		c.emitLog(ctx, http.MethodPost, endpoint, req.Header, form.Encode(), nil, nil, time.Since(start), err)
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.emitLog(ctx, http.MethodPost, endpoint, req.Header, form.Encode(), resp, body, time.Since(start), nil)
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusTemporaryRedirect {
		return "", fmt.Errorf("automation vnc failed: %d", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", fmt.Errorf("missing vnc location")
	}
	return resolveRedirectURL(c.baseURL, loc), nil
}

func resolveRedirectURL(baseURL, location string) string {
	trimmed := strings.TrimSpace(location)
	if trimmed == "" {
		return location
	}
	parsed, err := url.Parse(trimmed)
	if err == nil && parsed.IsAbs() {
		return trimmed
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return trimmed
	}
	origin := &url.URL{Scheme: base.Scheme, Host: base.Host}
	if origin.Scheme == "" || origin.Host == "" {
		return trimmed
	}
	if parsed == nil {
		return trimmed
	}
	path := parsed.Path
	if path == "" && parsed.RawQuery != "" {
		path = "/"
	}
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	origin.Path = path
	origin.RawQuery = parsed.RawQuery
	origin.Fragment = parsed.Fragment
	return origin.String()
}

func normalizeBaseURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return strings.TrimRight(trimmed, "/")
	}
	if parsed.Path == "" || parsed.Path == "/" {
		parsed.Path = "/index.php/api/cloud"
	}
	return strings.TrimRight(parsed.String(), "/")
}

func (c *Client) doRequest(ctx context.Context, method, endpoint string, body io.Reader, contentType string) (apiResponse, error) {
	var reqBody []byte
	if body != nil {
		if b, err := io.ReadAll(body); err == nil {
			reqBody = b
			body = bytes.NewReader(b)
		}
	}
	if method == http.MethodPost {
		if id := mutationRequestID(ctx, endpoint); id != "" {
			u, e := url.Parse(endpoint)
			if e != nil {
				return apiResponse{}, e
			}
			form, e := url.ParseQuery(string(reqBody))
			if e != nil {
				return apiResponse{}, e
			}
			for k, values := range u.Query() {
				form[k] = values
			}
			u.RawQuery = ""
			endpoint = u.String()
			form.Set("request_id", id)
			reqBody = []byte(form.Encode())
			body = bytes.NewReader(reqBody)
			contentType = "application/x-www-form-urlencoded"
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return apiResponse{}, err
	}
	req.Header.Set("apikey", c.apiKey)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		c.emitLog(ctx, method, endpoint, req.Header, string(reqBody), nil, nil, time.Since(start), err)
		return apiResponse{}, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		c.emitLog(ctx, method, endpoint, req.Header, string(reqBody), resp, nil, time.Since(start), err)
		return apiResponse{}, err
	}
	if isLikelyHTML(bytes.TrimSpace(b)) {
		err := fmt.Errorf("upstream returned HTML (status=%d) for %s %s; likely wrong API route", resp.StatusCode, method, endpointPath(endpoint))
		c.emitLog(ctx, method, endpoint, req.Header, string(reqBody), resp, b, time.Since(start), err)
		return apiResponse{}, err
	}
	var parsed apiResponse
	if err := json.Unmarshal(b, &parsed); err != nil {
		c.emitLog(ctx, method, endpoint, req.Header, string(reqBody), resp, b, time.Since(start), err)
		return apiResponse{}, fmt.Errorf("decode response: %w", err)
	}
	parsed = normalizeAPIResponse(parsed)
	// A provider may persist a failed task and return its receipt with code=0.
	if method == http.MethodPost && parsed.Code != 1 && mutationRequestID(ctx, endpoint) != "" && operationResult(parsed.Data).TaskId != "" {
		parsed.Code = 1
	}
	if method == http.MethodPost && parsed.Code == 1 {
		c.operationData = parsed.Data
	}
	c.emitLog(ctx, method, endpoint, req.Header, string(reqBody), resp, b, time.Since(start), nil)
	return parsed, nil
}

func normalizeAPIResponse(resp apiResponse) apiResponse {
	if resp.Code != 0 {
		return resp
	}
	if isSuccessStatus(resp.Status) {
		resp.Code = 1
	} else if hasStatusField(resp.Status) {
		resp.Code = 0
	}
	if len(resp.Data) == 0 && len(resp.Other) > 0 {
		resp.Data = resp.Other
	}
	if strings.TrimSpace(resp.Msg) == "" && len(resp.Other) > 0 {
		var other map[string]any
		if json.Unmarshal(resp.Other, &other) == nil {
			if msg, ok := other["msg"].(string); ok && strings.TrimSpace(msg) != "" {
				resp.Msg = msg
			}
		}
	}
	return resp
}

func hasStatusField(status any) bool {
	if status == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(fmt.Sprint(status))) {
	case "":
		return false
	default:
		return true
	}
}

func isSuccessStatus(status any) bool {
	if status == nil {
		return false
	}
	switch v := status.(type) {
	case bool:
		return v
	case float64:
		return int(v) == 1 || int(v) == 200
	case float32:
		return int(v) == 1 || int(v) == 200
	case int:
		return v == 1 || v == 200
	case int32:
		return v == 1 || v == 200
	case int64:
		return v == 1 || v == 200
	case json.Number:
		i, _ := v.Int64()
		return i == 1 || i == 200
	default:
		s := strings.ToLower(strings.TrimSpace(fmt.Sprint(status)))
		return s == "1" || s == "200" || s == "ok" || s == "success" || s == "succeeded"
	}
}

func toInt64(v any) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int64:
		return t
	case string:
		id, _ := strconv.ParseInt(t, 10, 64)
		return id
	default:
		return 0
	}
}

func (c *Client) emitLog(ctx context.Context, method, endpoint string, headers http.Header, body string, resp *http.Response, respBody []byte, duration time.Duration, err error) {
	if c.logFn == nil {
		return
	}
	action := actionFromEndpoint(method, endpoint)
	reqPayload := map[string]any{
		"method":  method,
		"url":     endpoint,
		"headers": headerMap(headers),
		"body":    body,
	}
	var respPayload map[string]any
	if resp != nil {
		format, bodyJSON := detectBodyFormat(resp.Header, respBody)
		respPayload = map[string]any{
			"status":      resp.StatusCode,
			"headers":     headerMap(resp.Header),
			"body":        string(respBody),
			"format":      format,
			"duration_ms": duration.Milliseconds(),
		}
		if bodyJSON != nil {
			respPayload["body_json"] = bodyJSON
		}
	} else {
		respPayload = map[string]any{
			"status":      0,
			"headers":     map[string]string{},
			"body":        "",
			"format":      "none",
			"duration_ms": duration.Milliseconds(),
		}
	}
	success := err == nil
	message := "ok"
	if err != nil {
		message = err.Error()
	}
	c.logFn(ctx, HTTPLogEntry{
		Action:   action,
		Request:  reqPayload,
		Response: respPayload,
		Success:  success,
		Message:  message,
	})
}

func actionFromEndpoint(method, endpoint string) string {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Path == "" {
		return strings.TrimSpace(method) + " " + endpoint
	}
	return strings.TrimSpace(method) + " " + parsed.Path
}

func endpointPath(endpoint string) string {
	parsed, err := url.Parse(endpoint)
	if err != nil || strings.TrimSpace(parsed.Path) == "" {
		return endpoint
	}
	if strings.TrimSpace(parsed.RawQuery) == "" {
		return parsed.Path
	}
	return parsed.Path + "?" + parsed.RawQuery
}

func shouldRetryAreaEndpoint(msg string) bool {
	s := strings.ToLower(strings.TrimSpace(msg))
	if s == "" {
		return false
	}
	return strings.Contains(s, "method not exists") ||
		strings.Contains(s, "returned html") ||
		strings.Contains(s, "invalid character '<'")
}

func headerMap(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, v := range h {
		if strings.EqualFold(k, "apikey") {
			out[k] = "***"
			continue
		}
		out[k] = strings.Join(v, ",")
	}
	return out
}

func detectBodyFormat(headers http.Header, body []byte) (string, any) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return "empty", nil
	}
	contentType := strings.ToLower(headers.Get("Content-Type"))
	if strings.Contains(contentType, "application/json") || strings.Contains(contentType, "+json") || isLikelyJSON(trimmed) {
		var parsed any
		if err := json.Unmarshal(trimmed, &parsed); err == nil {
			return "json", parsed
		}
	}
	if strings.Contains(contentType, "text/html") || strings.Contains(contentType, "application/xhtml") || isLikelyHTML(trimmed) {
		return "html", nil
	}
	return "text", nil
}

func setHostID(values url.Values, hostID int64) {
	if values == nil {
		return
	}
	id := strconv.FormatInt(hostID, 10)
	values.Set("host_id", id)
	values.Set("hostid", id)
}

func isLikelyJSON(body []byte) bool {
	switch body[0] {
	case '{', '[':
		return true
	default:
		return false
	}
}

func isLikelyHTML(body []byte) bool {
	sampleLen := 64
	if len(body) < sampleLen {
		sampleLen = len(body)
	}
	sample := strings.ToLower(string(body[:sampleLen]))
	return strings.HasPrefix(sample, "<!doctype") ||
		strings.HasPrefix(sample, "<html") ||
		strings.HasPrefix(sample, "<head") ||
		strings.HasPrefix(sample, "<body")
}
