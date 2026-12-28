package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type object = map[string]any
type client struct {
	cfg     config
	http    *http.Client
	mu      sync.Mutex
	token   string
	expires time.Time
}

func field(d object, keys ...string) string {
	for _, k := range keys {
		if d[k] != nil && fmt.Sprint(d[k]) != "" {
			return fmt.Sprint(d[k])
		}
	}
	return ""
}
func number(d object, keys ...string) int64 {
	n, _ := strconv.ParseInt(field(d, keys...), 10, 64)
	return n
}
func signature(data []byte, secret, nonce, ts string) string {
	digest := func(b []byte) string {
		h := hmac.New(sha256.New, []byte(secret))
		h.Write(b)
		return hex.EncodeToString(h.Sum(nil))
	}
	v := url.Values{"secret": {secret}, "nonce": {nonce}, "timestamp": {ts}, "data": {digest(data)}}
	// PHP http_build_query uses RFC 1738, including an escaped tilde.
	return digest([]byte(strings.ReplaceAll(v.Encode(), "~", "%7E")))
}
func (c *client) login(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.expires) {
		return c.token, nil
	}
	path := "/v1/login?a=a"
	if c.cfg.Agent {
		path = "/index.php?path=token"
	}
	v := url.Values{"username": {c.cfg.Account}, "password": {c.cfg.Secret}}
	req, err := http.NewRequestWithContext(ctx, "POST", c.cfg.BaseURL+path, strings.NewReader(v.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 65536))
	if err != nil || (res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated) {
		return "", fmt.Errorf("魔方云登录失败 HTTP %d", res.StatusCode)
	}
	token := strings.Trim(strings.TrimSpace(string(b)), "\"")
	var m object
	if json.Unmarshal(b, &m) == nil {
		d, _ := m["data"].(object)
		token = field(d, "token")
		if token == "" {
			token = field(m, "token")
		}
	}
	if token == "" || strings.ContainsAny(token, " <>{}\r\n") {
		return "", fmt.Errorf("魔方云缺少有效登录令牌")
	}
	c.token = token
	c.expires = time.Now().Add(5 * time.Hour)
	return token, nil
}
func (c *client) request(ctx context.Context, method, path string, params object) (object, error) {
	if params == nil {
		params = object{}
	}
	modern := c.cfg.Mode == "dcims"
	prefix := "/v1"
	if modern {
		prefix = "/api/v1"
	}
	target := c.cfg.BaseURL + prefix + path
	form := url.Values{}
	for k, v := range params {
		form.Set(k, fmt.Sprint(v))
	}
	var data []byte
	if method == "GET" {
		params = object{}
		for k := range form {
			params[k] = form.Get(k)
		}
		if len(form) > 0 {
			target += "?" + form.Encode()
		}
	}
	if modern {
		// encoding/json orders string keys recursively. The signed bytes and POST body must match.
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(params); err != nil {
			return nil, err
		}
		data = bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	} else {
		data = []byte(form.Encode())
	}
	var reader io.Reader
	if method != "GET" {
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, err
	}
	if modern {
		var b [8]byte
		if _, err = rand.Read(b[:]); err != nil {
			return nil, err
		}
		nonce, ts := hex.EncodeToString(b[:]), strconv.FormatInt(time.Now().Unix(), 10)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Dcims-X-Appid", c.cfg.Account)
		req.Header.Set("Dcims-X-Nonce", nonce)
		req.Header.Set("Dcims-X-Timestamp", ts)
		req.Header.Set("Dcims-X-Sign", signature(data, c.cfg.Secret, nonce, ts))
	} else {
		token, e := c.login(ctx)
		if e != nil {
			return nil, e
		}
		req.Header.Set("access-token", token)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("魔方云 %s 结果未知，请先核对主控任务", path)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 && !modern {
		c.mu.Lock()
		c.token = ""
		c.mu.Unlock()
	}
	if resp.StatusCode == http.StatusBadRequest && !modern && path == "/clouds" {
		return nil, fmt.Errorf("魔方云拒绝开通（400），请核对节点库存、镜像下载状态、用户编号和网络模式")
	}
	if !modern && method == "GET" && resp.StatusCode == 404 && strings.HasPrefix(path, "/clouds/") && strings.Count(path, "/") == 2 {
		return nil, status.Error(codes.NotFound, "魔方云未找到该实例")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("魔方云 %s HTTP %d 结果未知", path, resp.StatusCode)
	}
	if resp.StatusCode == 204 && !modern && method != "GET" {
		return object{}, nil
	}
	var m object
	dec := json.NewDecoder(io.LimitReader(resp.Body, 8<<20))
	dec.UseNumber()
	if !modern && path == "/clouds/real_data" && method == "POST" {
		var rows []object
		if err := dec.Decode(&rows); err != nil {
			return nil, fmt.Errorf("魔方云监控响应格式异常")
		}
		return object{"rows": rows}, nil
	}
	decodeErr := dec.Decode(&m)
	if !modern && decodeErr == io.EOF {
		// Legacy returns an empty 201 for NAT and empty 200 for both resize calls.
		parts := strings.Split(strings.TrimPrefix(path, "/clouds/"), "/")
		if id, parseErr := strconv.ParseInt(parts[0], 10, 64); parseErr == nil && id > 0 && strings.HasPrefix(path, "/clouds/") {
			if resp.StatusCode == 201 && method == "POST" && len(parts) == 2 && parts[1] == "nat_acl" ||
				resp.StatusCode == 200 && method == "PUT" && (len(parts) == 1 || len(parts) == 2 && parts[1] == "bw") {
				return object{}, nil
			}
		}
	}
	if decodeErr != nil || m == nil {
		return nil, fmt.Errorf("魔方云 %s 结果未知，响应格式异常", path)
	}
	status := field(m, "status", "code")
	ok := status == "200" || status == "success"
	if !modern {
		switch {
		case method == "GET":
			ok = status != "error" && number(m, "code", "status") < 400
		case method == "POST" && path == "/clouds" && (status == "" || status == "201"):
			ok = m["id"] != nil
		case method == "POST" && strings.HasSuffix(path, "/vnc") && status == "":
			ok = field(m, "vnc_url", "url", "vnc_url_http", "vnc_url_https") != ""
		case resp.StatusCode == 202 && status == "":
			ok = number(m, "taskid") > 0
		}
	}
	if field(m, "error") != "" || !ok {
		return nil, fmt.Errorf("魔方云拒绝 %s (HTTP %d)", path, resp.StatusCode)
	}
	if d, ok := m["data"].(object); ok {
		// Legacy can put VNC links alongside an unrelated data object.
		if !modern && strings.HasSuffix(path, "/vnc") {
			for _, key := range []string{"vnc_url_https", "vnc_url_http", "vnc_url", "url", "link"} {
				if value, ok := m[key].(string); ok && value != "" {
					d[key] = value
				}
			}
		}
		return d, nil
	}
	return m, nil
}
func (c *client) host(ctx context.Context, method string, id int64, action string, d object) (object, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid host ID")
	}
	prefix := "/clouds/"
	if c.cfg.Mode == "dcims" {
		prefix = "/server/"
		if d == nil {
			d = object{}
		}
		d["id"] = strconv.FormatInt(id, 10)
		if method != "GET" {
			d["product_id"] = id
		}
	}
	return c.request(ctx, method, prefix+strconv.FormatInt(id, 10)+action, d)
}
