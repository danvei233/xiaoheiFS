package release

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	su "github.com/creativeprojects/go-selfupdate"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPublic(t *testing.T) {
	if os.Getenv("XH_TEST_PUBLIC") == "" {
		t.Skip()
	}
	for _, p := range Providers("auto") {
		list, err := p.ListReleases(t.Context(), su.ParseSlug("a/b"))
		if err != nil {
			t.Fatal(p.Name, err)
		}
		t.Log(p.Name, len(list))
	}
}

func TestChannels(t *testing.T) {
	for tag, allowed := range map[string]bool{"v1.0.1": true, "v1.1.0-beta.2": true, "v1.1.0-alpha": false, "v1.1.0-rc.1": false, "v1.1.0-beta2": false, "v1.0.01": false, "v1.0.0-beta.01": false, "junk": false} {
		if Allowed(tag, "beta") != allowed || Allowed(tag, "release") != (tag == "v1.0.1") {
			t.Fatal(tag)
		}
	}
}
func bundle(t *testing.T, path string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, e := w.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	f.Write([]byte("new executable"))
	w.Close()
	return buf.Bytes()
}
func TestAuto(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	cmd := "server"
	if runtime.GOOS == "windows" {
		cmd += ".exe"
	}
	b := bundle(t, cmd)
	name := Package("v2.0.0-beta.2", runtime.GOOS, runtime.GOARCH)
	sum := Checksum(name, b)
	sig := ed25519.Sign(priv, SignedMessage(sum))
	makeSource := func(kind string, corrupt bool) Provider {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/list" {
				rows := []item{{Tag: "v2.0.0-beta.2", Published: time.Now(), Files: []asset{{Name: name, Size: len(b)}, {Name: name + ".sha256"}, {Name: name + ".sig"}}}, {Tag: "v1.1.0"}, {Tag: "v9.0.0-rc.1"}, {Tag: "v8.0.0", Draft: true}}
				if kind == "github" {
					rows = append(rows, item{Tag: "v1.2.0"})
				}
				json.NewEncoder(w).Encode(rows)
				return
			}
			switch {
			case strings.HasSuffix(r.URL.Path, ".sha256"):
				w.Write(sum)
			case strings.HasSuffix(r.URL.Path, ".sig"):
				w.Write(sig)
			case corrupt:
				w.Write(make([]byte, len(b)))
			default:
				w.Write(b)
			}
		}))
		t.Cleanup(srv.Close)
		return Provider{kind, srv.URL + "/list", srv.URL, srv.Client()}
	}
	ps := []Provider{makeSource("cnb", true), makeSource("github", false)}
	vs, _ := Discover(context.Background(), ps, "beta")
	if len(vs) != 3 || vs[0].Tag != "v2.0.0-beta.2" || len(vs[0].Sources) != 2 {
		t.Fatal(vs)
	}
	var used string
	got, e := vs[0].Download(t.Context(), pub, func(_, s string, _, _ int64) { used = s })
	if e != nil || string(got) != "new executable" || used != "github" {
		t.Fatal(used, e)
	}
	vs, _ = Discover(t.Context(), ps, "release")
	if len(vs) != 2 || vs[0].Tag != "v1.2.0" {
		t.Fatal(vs)
	}
	for _, bad := range []string{"../server", "/server", "a/server", "..\\server"} {
		if _, e := Extract(bundle(t, bad), name); e == nil {
			t.Fatal(bad)
		}
	}
	sig[0] ^= 1
	if Verify(pub, name, b, sum, sig) == nil {
		t.Fatal("accepted invalid signature")
	}
	ps[0].Listing = "http://127.0.0.1:0"
	vs, status := Discover(t.Context(), ps, "beta")
	if status[0].OK || !status[1].OK || fmt.Sprint(vs[0].Sources) != "[github]" {
		t.Fatal(status)
	}
}
