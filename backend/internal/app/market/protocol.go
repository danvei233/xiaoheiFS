package market

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"github.com/Masterminds/semver/v3"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	trust "xiaoheiplay/internal/pkg/plugintrust"
)

type Source struct {
	ID       string `json:"source_id"`
	URL      string `json:"url"`
	Priority int    `json:"priority"`
	Enabled  bool   `json:"enabled"`
}
type Asset struct {
	Filename string
	Size     int64
	SHA256   string
	KeyID    string `json:"key_id"`
	Sources  []Source
}
type Version struct {
	Version, Tag, Commit, Published, Readme, Notes string
	Tree                                           map[string]string
	Capabilities                                   json.RawMessage
	Platforms                                      map[string]Asset
}
type Plugin struct {
	ID, Category, Title, Summary, Publisher, Author, Repo, Icon, Host, License, Pricing, Source string
	RepoID                                                                                      int64  `json:"repo_id"`
	PluginID                                                                                    string `json:"plugin_id"`
	AuthorKey                                                                                   string `json:"author_key"`
	External                                                                                    string `json:"external_cost"`
	Config                                                                                      int    `json:"config_version"`
	Protocol                                                                                    int
	Withdrawn                                                                                   bool
	Keywords, Permissions                                                                       []string
	Versions                                                                                    []Version
	Discussion                                                                                  int
}
type Rule struct {
	Publisher, ID, Range, SHA256, Reason, Advice string
	KeyID                                        string `json:"key_id"`
	RepoID                                       int64  `json:"repo_id"`
	Time                                         int64
}
type Snapshot struct {
	Schema                    int
	Sequence, Issued, Expires int64
	MinSecurity               int64 `json:"min_security"`
	Plugins                   []Plugin
	Rules                     []Rule
}
type envelope struct{ Payload, Signature []byte }
type Preference struct {
	Mode, Source, Skip string
	Locked             bool
}
type Config struct {
	Channel, Index string
	Preference
	Preferences map[string]Preference
	Mirrors     []Source
	AllowLocal  bool
	Keep        int
}

const (
	cnb    = "https://cnb.cool/XiaoheiCloud/Registry/-/git/raw/main/v1/"
	github = "https://raw.githubusercontent.com/XiaoheiCloud/xiaoheiFS-Registry/main/v1/"
	maxZIP = 64 << 20
)

var safe = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

func parse(s string) *semver.Version {
	v, e := semver.StrictNewVersion(strings.TrimPrefix(strings.TrimPrefix(s, "v"), "V"))
	if e != nil {
		return nil
	}
	return v
}

var beta = regexp.MustCompile(`^beta\.[0-9]+$`)

func allowed(s, channel string) bool {
	v := parse(s)
	return v != nil && (v.Prerelease() == "" || channel == "beta" && beta.MatchString(v.Prerelease()))
}
func compatible(p Plugin, host, platform, channel string, v Version) bool {
	h := parse(host)
	constraint, e := semver.NewConstraint(p.Host)
	a, ok := v.Platforms[platform]
	return e == nil && h != nil && constraint.Check(h) && ok && a.Size > 0 && p.Config == 1 && p.Protocol == 1 && allowed(v.Version, channel)
}
func decode(raw []byte, root string, security bool) (Snapshot, error) {
	var s Snapshot
	var b envelope
	pub := trust.Public(root)
	if json.Unmarshal(raw, &b) != nil || len(pub) != 32 || !ed25519.Verify(pub, b.Payload, b.Signature) || json.Unmarshal(b.Payload, &s) != nil || s.Schema != 1 || s.Issued > time.Now().Unix()+300 || s.Sequence < 1 || s.Expires <= s.Issued || s.Expires-s.Issued > 32*86400 {
		return Snapshot{}, fmt.Errorf("市场签名或有效期校验失败")
	}
	if security {
		if s.Rules == nil {
			return Snapshot{}, fmt.Errorf("缺少撤销清单")
		}
		for _, r := range s.Rules {
			if r.Range != "" {
				if _, e := semver.NewConstraint(r.Range); e != nil {
					return Snapshot{}, e
				}
			}
		}
		return s, nil
	}
	if len(s.Plugins) == 0 || s.MinSecurity < 1 {
		return Snapshot{}, fmt.Errorf("索引不完整")
	}
	seen := map[string]bool{}
	for _, p := range s.Plugins {
		if !safe.MatchString(p.PluginID) || !safe.MatchString(p.Publisher) || !safe.MatchString(p.Category) || p.ID != p.Publisher+"."+p.PluginID || seen[p.ID] || seen[p.Category+"/"+p.PluginID] || p.Pricing != "free" || p.Source != "open" || len(p.Versions) == 0 || len(trust.Public(p.AuthorKey)) != 32 || p.Publisher == "xiaohei" && !trust.Author(p.AuthorKey) || p.Publisher != "xiaohei" && trust.Author(p.AuthorKey) {
			return Snapshot{}, fmt.Errorf("插件身份不合法")
		}
		seen[p.ID] = true
		seen[p.Category+"/"+p.PluginID] = true
		for _, v := range p.Versions {
			if parse(v.Version) == nil || len(v.Platforms) == 0 {
				return Snapshot{}, fmt.Errorf("版本不合法")
			}
			for target, a := range v.Platforms {
				if !safe.MatchString(target) || a.Size < 1 || a.Size > maxZIP || len(a.SHA256) != 64 || len(v.Tree[target]) != 64 || a.KeyID != trust.Digest(trust.Public(p.AuthorKey))[:16] || a.Filename != p.PluginID+"-v"+v.Version+"-"+target+".zip" || len(a.Sources) == 0 {
					return Snapshot{}, fmt.Errorf("平台包不完整")
				}
			}
		}
	}
	return s, nil
}
func newer(next, old Snapshot, raw, previous []byte) bool {
	return next.Expires > time.Now().Unix() && (next.Sequence > old.Sequence || next.Sequence == old.Sequence && bytes.Equal(raw, previous))
}
func revoked(rules []Rule, p Plugin, v Version, platform string) string {
	a := v.Platforms[platform]
	for _, r := range rules {
		if r.ID != "" && r.ID != p.ID || r.Publisher != "" && r.Publisher != p.Publisher || r.RepoID != 0 && r.RepoID != p.RepoID || r.KeyID != "" && r.KeyID != a.KeyID || r.SHA256 != "" && r.SHA256 != a.SHA256 && r.SHA256 != v.Tree[platform] {
			continue
		}
		if r.Range != "" {
			c, e := semver.NewConstraint(r.Range)
			if e == nil && parse(v.Version) != nil && !c.Check(parse(v.Version)) {
				continue
			}
		}
		return "已撤销 " + r.Reason + " " + r.Advice
	}
	return ""
}
func choose(a Asset, c Config, pref Preference, once Preference) ([]Source, error) {
	pick := c.Preference
	if pref.Mode != "" {
		pick = pref
	}
	if once.Mode != "" {
		pick = once
	}
	var out []Source
	for i, s := range append(append([]Source{}, a.Sources...), c.Mirrors...) {
		if !s.Enabled {
			continue
		}
		if i >= len(a.Sources) {
			s.URL = strings.TrimSuffix(s.URL, "/") + "/" + a.Filename
		}
		if pick.Mode != "only" || pick.Source == s.ID {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if pick.Mode == "prefer" && (out[i].ID == pick.Source) != (out[j].ID == pick.Source) {
			return out[i].ID == pick.Source
		}
		return out[i].Priority < out[j].Priority
	})
	if len(out) == 0 {
		return nil, fmt.Errorf("该版本没有匹配的下载源")
	}
	return out, nil
}
func secureURL(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == "" && (u.Port() == "" || u.Port() == "443") && net.ParseIP(u.Hostname()) == nil
}
func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, s := range []string{"100.64.0.0/10", "0.0.0.0/8", "198.18.0.0/15", "192.0.0.0/24", "192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001:db8::/32", "2002::/16", "64:ff9b::/96", "::/96"} {
		if netip.MustParsePrefix(s).Contains(ip) {
			return false
		}
	}
	return true
}

// Tencent Cloud VPC DNS can return link-local aliases for CNB. Never connect
// to the aliases. Resolve only the two fixed CNB hosts via Tencent Public DNS
// and apply the same destination checks to every address in the new answer.
func cnbPublicLookup(ctx context.Context, host string) ([]netip.Addr, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	resolver := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, "119.29.29.29:53")
	}}
	return resolver.LookupNetIP(ctx, "ip4", host+".")
}

func publicDestinations(ctx context.Context, host string, ips []netip.Addr, lookup func(context.Context, string) ([]netip.Addr, error)) ([]netip.Addr, error) {
	aliases := len(ips) > 0 && (host == "cnb.cool" || host == "asset.cnb.cool")
	for _, ip := range ips {
		aliases = aliases && ip.Unmap().Is4() && ip.Unmap().IsLinkLocalUnicast()
	}
	if aliases {
		var err error
		ips, err = lookup(ctx, host)
		if err != nil {
			return nil, fmt.Errorf("CNB 公网解析失败: %w", err)
		}
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("DNS 未返回地址")
	}
	for _, ip := range ips {
		if !public(ip) {
			return nil, fmt.Errorf("不能访问内部网络")
		}
	}
	return ips, nil
}

func network(ctx context.Context, address string, max int64, tick func(int64)) ([]byte, error) {
	if !secureURL(address) {
		return nil, fmt.Errorf("仅支持公开 HTTPS 地址")
	}
	tr := &http.Transport{DisableCompression: true, DialContext: func(ctx context.Context, nt, addr string) (net.Conn, error) {
		host, port, e := net.SplitHostPort(addr)
		if e != nil {
			return nil, e
		}
		ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if e != nil {
			return nil, fmt.Errorf("DNS 解析失败")
		}
		ips, e = publicDestinations(ctx, host, ips, cnbPublicLookup)
		if e != nil {
			return nil, e
		}
		for _, ip := range ips {
			d := net.Dialer{Timeout: 6 * time.Second}
			if conn, e := d.DialContext(ctx, nt, net.JoinHostPort(ip.String(), port)); e == nil {
				return conn, nil
			}
		}
		return nil, fmt.Errorf("连接失败")
	}}
	// An explicitly configured outbound proxy is only used for fixed public origins.
	u, _ := url.Parse(address)
	switch u.Hostname() {
	case "cnb.cool", "raw.githubusercontent.com", "github.com":
		tr.Proxy = http.ProxyFromEnvironment
		if proxy, _ := http.ProxyFromEnvironment(&http.Request{URL: u}); proxy != nil {
			tr.DialContext = nil
		}
	}
	defer tr.CloseIdleConnections()
	client := http.Client{Transport: tr, Timeout: 150 * time.Second, CheckRedirect: func(r *http.Request, history []*http.Request) error {
		host := r.URL.Hostname()
		if len(history) > 4 || !secureURL(r.URL.String()) || host != history[0].URL.Hostname() && !(history[0].URL.Hostname() == "github.com" && host == "release-assets.githubusercontent.com" || history[0].URL.Hostname() == "cnb.cool" && strings.HasSuffix(host, ".cnb.cool")) {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	req, e := http.NewRequestWithContext(ctx, "GET", address, nil)
	if e != nil {
		return nil, fmt.Errorf("下载地址无效")
	}
	res, e := client.Do(req)
	if e != nil {
		return nil, fmt.Errorf("连接失败或请求超时")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.ContentLength > max {
		return nil, fmt.Errorf("HTTP %d 或文件过大", res.StatusCode)
	}
	var out bytes.Buffer
	buf := make([]byte, 64<<10)
	for {
		n, err := res.Body.Read(buf)
		if int64(out.Len()+n) > max {
			return nil, fmt.Errorf("文件过大")
		}
		out.Write(buf[:n])
		if tick != nil {
			tick(int64(out.Len()))
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("传输中断")
		}
	}
	return out.Bytes(), nil
}
func atomic(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".save-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
