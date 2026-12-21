// Package compat replays offline reference traffic against the real Go HTTP clients.
// It is imported only by plugin tests.
package compat

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"
)

//go:embed trace.json
var fixture []byte

type request struct {
	Method, Path, Query, Auth, Signature string
	Body                                 map[string]any
	Reply                                json.RawMessage
}

type Sign func(body []byte, secret, nonce, ts string) string

const Password = "Test+/&~汉字"
const Secret = "sample+&~"

func Replay(t *testing.T, mode string, sign Sign) string {
	t.Helper()
	var groups map[string][]request
	if err := json.Unmarshal(fixture, &groups); err != nil {
		t.Fatal(err)
	}
	calls := groups[mode]
	// Two extra inventory reads protect create and reinstall against stale IDs.
	// Keep the original PHP trace unchanged and check those reads byte-for-byte.
	if mode == "dcims" || mode == "legacy" {
		var expanded []request
		var inventory request
		for _, call := range calls {
			switch call.Path {
			case "/api/v1/mirror_os/enable", "/v1/image":
				inventory = call
			case "/api/v1/server/auto_assign", "/v1/clouds", "/v1/clouds/42/reinstall":
				expanded = append(expanded, inventory)
			case "/api/v1/server/42/reinstall":
				if len(expanded) > 0 && expanded[len(expanded)-1].Path != "/api/v1/server/auto_assign" {
					expanded = append(expanded, inventory)
				}
			}
			expanded = append(expanded, call)
		}
		calls = expanded
	}
	if len(calls) == 0 {
		t.Fatal("missing reference cases", mode)
	}
	var mu sync.Mutex
	i := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		i++
		if i > len(calls) {
			t.Errorf("unexpected request #%d %s %s", i, r.Method, r.URL.Path)
			w.WriteHeader(500)
			return
		}
		want := calls[i-1]
		q, err := url.ParseQuery(want.Query)
		if err != nil || r.Method != want.Method || r.URL.Path != want.Path || !reflect.DeepEqual(q, r.URL.Query()) {
			t.Errorf("#%d got %s %s, want %s %s?%s", i, r.Method, r.URL.RequestURI(), want.Method, want.Path, want.Query)
		}
		auth := r.Header.Get("Authorization")
		if mode == "legacy" {
			auth = r.Header.Get("access-token")
		}
		if auth != want.Auth {
			t.Errorf("#%d incorrect authentication header", i)
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		args := map[string]any{}
		if want.Signature != "" {
			if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Dcims-X-Appid") != "agent" {
				t.Errorf("#%d missing DCIMS headers", i)
			}
			if r.Method == "GET" {
				if len(raw) > 0 {
					t.Errorf("#%d unexpected GET body", i)
				}
				for k, v := range r.URL.Query() {
					args[k] = v[0]
				}
				raw, _ = json.Marshal(args)
				args = map[string]any{}
			} else if err := json.Unmarshal(raw, &args); err != nil {
				t.Error(err)
			}
			nonce, ts := r.Header.Get("Dcims-X-Nonce"), r.Header.Get("Dcims-X-Timestamp")
			if len(nonce) != 16 || ts == "" || sign(raw, Secret, nonce, ts) != r.Header.Get("Dcims-X-Sign") || sign(raw, Secret, "1111111111111111", "1735689600") != want.Signature {
				t.Errorf("#%d signature differs from PHP or sent bytes", i)
			}
		} else {
			if len(raw) > 0 && r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
				t.Errorf("#%d content type mismatch", i)
			}
			v, e := url.ParseQuery(string(raw))
			if e != nil {
				t.Error(e)
			}
			for k, values := range v {
				if len(values) != 1 {
					t.Errorf("#%d duplicate field %s", i, k)
				}
				args[k] = values[0]
			}
		}
		if !reflect.DeepEqual(args, want.Body) {
			// Test inputs are synthetic. Never log request values or tokens.
			for k, v := range args {
				if !reflect.DeepEqual(v, want.Body[k]) {
					t.Errorf("#%d %s extra or changed field %s", i, want.Path, k)
				}
			}
			for k := range want.Body {
				if _, ok := args[k]; !ok {
					t.Errorf("#%d %s missing field %s", i, want.Path, k)
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.Copy(w, bytes.NewReader(want.Reply))
	}))
	t.Cleanup(func() {
		srv.Close()
		mu.Lock()
		defer mu.Unlock()
		if i != len(calls) {
			t.Errorf("%s sent %d calls, expected %d", mode, i, len(calls))
		}
	})
	return srv.URL
}
