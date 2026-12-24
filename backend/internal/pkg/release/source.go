// Package release adapts public release endpoints to go-selfupdate.
// No access tokens or URLs from release metadata enter the downloader.
package release

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	su "github.com/creativeprojects/go-selfupdate"
	"xiaoheiplay/internal/domain"
)

const github = "https://github.com/danvei233/xiaoheiFS/releases"
const cnb = "https://cnb.cool/XiaoheiCloud/XiaoheiFS/-/releases"

type Provider struct {
	Name, Listing, Base string
	Client              *http.Client
}

func Providers(mode string) []Provider {
	list := []Provider{{"cnb", cnb, cnb, client()}, {"github", "https://api.github.com/repos/danvei233/xiaoheiFS/releases", github, client()}}
	switch mode {
	case "auto":
		return list
	case "cnb":
		return list[:1]
	case "github":
		return list[1:]
	}
	return nil
}
func client() *http.Client {
	return &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || r.URL.Scheme != "https" || r.URL.User != nil {
			return domain.ErrUpdateSource
		}
		switch r.URL.Host {
		case "github.com", "api.github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "cnb.cool", "asset.cnb.cool":
			return nil
		}
		return domain.ErrUpdateSource
	}}
}

type asset struct {
	ID   int64  `json:"-"`
	Name string `json:"name"`
	Size int    `json:"size"`
	URL  string `json:"-"`
}

func (a asset) GetID() int64                  { return a.ID }
func (a asset) GetName() string               { return a.Name }
func (a asset) GetSize() int                  { return a.Size }
func (a asset) GetBrowserDownloadURL() string { return a.URL }

type item struct {
	ID        int64     `json:"-"`
	Tag       string    `json:"tag_name"`
	Title     string    `json:"name"`
	Notes     string    `json:"body"`
	Draft     bool      `json:"draft"`
	Published time.Time `json:"published_at"`
	Files     []asset   `json:"assets"`
}

func (r item) GetID() int64              { return r.ID }
func (r item) GetTagName() string        { return r.Tag }
func (r item) GetName() string           { return r.Title }
func (r item) GetReleaseNotes() string   { return r.Notes }
func (r item) GetPublishedAt() time.Time { return r.Published }
func (r item) GetDraft() bool            { return r.Draft }
func (r item) GetPrerelease() bool       { v := Parse(r.Tag); return v != nil && v.Prerelease() != "" }
func (r item) GetURL() string            { return "" }
func (r item) GetAssets() []su.SourceAsset {
	a := make([]su.SourceAsset, 0, len(r.Files))
	for _, f := range r.Files {
		a = append(a, f)
	}
	return a
}

func Parse(tag string) *semver.Version {
	if !strings.HasPrefix(tag, "v") || len(tag) > 110 {
		return nil
	}
	v, e := semver.StrictNewVersion(tag[1:])
	if e != nil {
		return nil
	}
	return v
}
func Allowed(tag, channel string) bool {
	v := Parse(tag)
	if v == nil || channel != "release" && channel != "beta" {
		return false
	}
	pre := v.Prerelease()
	return pre == "" || channel == "beta" && (pre == "beta" || strings.HasPrefix(pre, "beta."))
}

func (p Provider) get(ctx context.Context, u, accept string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, domain.ErrUpdateSource
	}
	req.Header.Set("Accept", accept)
	resp, err := p.Client.Do(req)
	if err != nil {
		return nil, domain.ErrUpdateSource
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("%w (HTTP %d)", domain.ErrUpdateSource, resp.StatusCode)
	}
	return resp.Body, nil
}
func (p Provider) ListReleases(ctx context.Context, _ su.Repository) ([]su.SourceRelease, error) {
	var all []su.SourceRelease
	seen := map[string]bool{}
	for page := 1; page <= 10; page++ {
		q := "?page=%d&per_page=50"
		if p.Name == "cnb" {
			q = "?page=%d&page_size=50"
		}
		body, e := p.get(ctx, p.Listing+fmt.Sprintf(q, page), "application/json")
		if e != nil {
			return nil, e
		}
		var rows []item
		e = json.NewDecoder(io.LimitReader(body, 8<<20)).Decode(&rows)
		body.Close()
		if e != nil {
			return nil, domain.ErrUpdateSource
		}
		n := len(all)
		for _, r := range rows {
			if seen[r.Tag] || Parse(r.Tag) == nil {
				continue
			}
			seen[r.Tag] = true
			r.ID = int64(len(all) + 1)
			for i := range r.Files {
				f := &r.Files[i]
				f.ID = int64(i + 1)
				f.URL = p.Base + "/download/" + url.PathEscape(r.Tag) + "/" + url.PathEscape(f.Name)
			}
			all = append(all, r)
		}
		if len(rows) < 50 || n == len(all) {
			break
		}
	}
	return all, nil
}
func (p Provider) DownloadReleaseAsset(ctx context.Context, r *su.Release, _ int64) (io.ReadCloser, error) {
	if !strings.HasPrefix(r.AssetURL, p.Base+"/download/") {
		return nil, domain.ErrUpdateSource
	}
	return p.get(ctx, r.AssetURL, "application/octet-stream")
}

// ChannelSource filters tags before library architecture selection, irrespective of UI labels.
type ChannelSource struct {
	su.Source
	Channel string
}

func (s ChannelSource) ListReleases(ctx context.Context, repo su.Repository) ([]su.SourceRelease, error) {
	all, e := s.Source.ListReleases(ctx, repo)
	if e != nil {
		return nil, e
	}
	var out []su.SourceRelease
	for _, r := range all {
		if !r.GetDraft() && Allowed(r.GetTagName(), s.Channel) {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return Parse(out[i].GetTagName()).GreaterThan(Parse(out[j].GetTagName())) })
	return out, nil
}

type Status struct {
	Name   string
	OK     bool
	Millis int64
	Error  string
}
type Version struct {
	Tag, Notes string
	Published  time.Time
	Size       int
	Sources    []string
	candidates []candidate
}
type candidate struct {
	source su.Source
	name   string
	file   *su.Release
}
type fixed struct {
	su.Source
	rows []su.SourceRelease
}

func (f fixed) ListReleases(context.Context, su.Repository) ([]su.SourceRelease, error) {
	return f.rows, nil
}
func Package(tag, os, arch string) string { return "xiaoheifs-" + tag + "-" + os + "-" + arch + ".zip" }

func Discover(ctx context.Context, providers []Provider, channel string) ([]Version, []Status) {
	type listing struct {
		status Status
		rows   []su.SourceRelease
	}
	lists := make([]listing, len(providers))
	done := make(chan int, len(lists))
	repo := su.ParseSlug("danvei233/xiaoheiFS")
	for i, p := range providers {
		go func() {
			start := time.Now()
			timeout, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			rows, err := (ChannelSource{p, channel}).ListReleases(timeout, repo)
			status := Status{Name: p.Name, OK: err == nil, Millis: time.Since(start).Milliseconds()}
			if err != nil {
				status.Error = err.Error()
			}
			lists[i] = listing{status, rows}
			done <- i
		}()
	}
	for range lists {
		<-done
	}
	var versions []Version
	var statuses []Status
	byTag := map[string]int{}
	for i, l := range lists {
		statuses = append(statuses, l.status)
		for _, r := range l.rows {
			tag := r.GetTagName()
			ix, ok := byTag[tag]
			if !ok {
				ix = len(versions)
				byTag[tag] = ix
				versions = append(versions, Version{Tag: tag, Notes: r.GetReleaseNotes(), Published: r.GetPublishedAt(), Sources: []string{}})
			}
			v := &versions[ix]
			name := Package(tag, runtime.GOOS, runtime.GOARCH)
			keys := map[string]bool{}
			for _, a := range r.GetAssets() {
				keys[a.GetName()] = true
			}
			if !keys[name] || !keys[name+".sha256"] || !keys[name+".sig"] {
				continue
			}
			// Only our signed bundle is eligible; let go-selfupdate match OS/CPU suffixes.
			release := r.(item)
			release.Files = nil
			for _, file := range r.(item).Files {
				if file.Name == name {
					release.Files = append(release.Files, file)
				}
			}
			updater, e := su.NewUpdater(su.Config{Source: fixed{providers[i], []su.SourceRelease{release}}, Prerelease: true})
			if e != nil {
				continue
			}
			match, found, e := updater.DetectLatest(ctx, repo)
			if e != nil || !found || match.AssetName != name || match.AssetByteSize <= 0 || match.AssetByteSize > maxPackage {
				continue
			}
			if v.Size == 0 {
				v.Size = match.AssetByteSize
			}
			v.Sources = append(v.Sources, providers[i].Name)
			v.candidates = append(v.candidates, candidate{providers[i], providers[i].Name, match})
		}
	}
	sort.SliceStable(versions, func(i, j int) bool { return Parse(versions[i].Tag).GreaterThan(Parse(versions[j].Tag)) })
	return versions, statuses
}
