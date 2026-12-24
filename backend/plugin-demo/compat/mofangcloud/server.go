// Package mofangcloud provides a single-machine, in-memory contract fixture.
// No outbound network, credentials, payments, or actual VM operations.
package mofangcloud

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

const Secret = "sample+&~"
const Link = "https://console.example.invalid/vnc"

type State struct {
	Created, Installs, Resets, Terminated int
	Power                                 string
	Suspended                             bool
	In, Out, CPU, Memory                  int
}
type Server struct {
	mu       sync.Mutex
	modern   bool
	state    State
	requests []string
}

func New(mode string) *Server {
	if mode != "dcims" && mode != "legacy" {
		panic("invalid simulator mode")
	}
	return &Server{modern: mode == "dcims"}
}
func (s *Server) Snapshot() (State, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state, append([]string(nil), s.requests...)
}

type data = map[string]any

func signed(r *http.Request, raw []byte) bool {
	nonce, ts := r.Header.Get("Dcims-X-Nonce"), r.Header.Get("Dcims-X-Timestamp")
	if len(nonce) != 16 || ts == "" || r.Header.Get("Dcims-X-Appid") != "agent" {
		return false
	}
	if r.Method == "GET" {
		if len(raw) != 0 {
			return false
		}
		query := map[string]string{}
		for k, v := range r.URL.Query() {
			query[k] = v[0]
		}
		raw, _ = json.Marshal(query)
	}
	mac := hmac.New(sha256.New, []byte(Secret))
	mac.Write(raw)
	msg := fmt.Sprintf("data=%x&nonce=%s&secret=sample%%2B%%26%%7E&timestamp=%s", mac.Sum(nil), nonce, ts)
	mac.Reset()
	mac.Write([]byte(msg))
	actual, err := hex.DecodeString(r.Header.Get("Dcims-X-Sign"))
	return err == nil && hmac.Equal(actual, mac.Sum(nil))
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		w.WriteHeader(413)
		return
	}
	args := data{}
	path := r.URL.Path
	login := !s.modern && r.Method == "POST" && (path == "/v1/login" && r.URL.Query().Get("a") == "a" || path == "/index.php" && r.URL.Query().Get("path") == "token")
	if s.modern {
		if !strings.HasPrefix(path, "/api/v1/") || !signed(r, raw) {
			w.WriteHeader(401)
			return
		}
		if len(raw) > 0 && (json.Unmarshal(raw, &args) != nil || args == nil) {
			w.WriteHeader(400)
			return
		}
	} else {
		fields, e := url.ParseQuery(string(raw))
		if e != nil {
			w.WriteHeader(400)
			return
		}
		for k, v := range fields {
			if len(v) != 1 {
				w.WriteHeader(400)
				return
			}
			args[k] = v[0]
		}
		if login {
			if args["username"] != "agent" || args["password"] != Secret {
				w.WriteHeader(401)
				return
			}
		} else if !strings.HasPrefix(path, "/v1/") || r.Header.Get("access-token") != "fixture" {
			w.WriteHeader(401)
			return
		}
	}
	// Retain a canonical comparison trace, never the submitted secrets.
	for _, k := range []string{"os_password", "password", "rootpass", "new_password"} {
		if _, ok := args[k]; ok {
			args[k] = "<redacted>"
		}
	}
	body, _ := json.Marshal(args)
	s.requests = append(s.requests, fmt.Sprintf("%s %s?%s %s", r.Method, path, r.URL.Query().Encode(), body))
	var res data
	if login {
		res = data{"token": "fixture"}
	} else {
		res = s.apply(r, args)
	}
	if res == nil {
		res = data{"status": 400, "msg": "rejected"}
	}
	_ = json.NewEncoder(w).Encode(res)
}
func (s *Server) apply(r *http.Request, d data) data {
	n := func(k string) int { v, _ := strconv.Atoi(fmt.Sprint(d[k])); return v }
	ok := func(v data) data {
		if s.modern {
			return data{"status": 200, "data": v}
		}
		if r.Method == "GET" {
			return v
		}
		return data{"status": "success", "data": v}
	}
	h := &s.state
	switch r.Method + " " + r.URL.Path {
	case "GET /v1/areas":
		return data{"data": []data{{"id": 8, "name": "Test"}}}
	case "GET /v1/image":
		return data{"data": []data{{"id": 13, "status": 0, "name": "Retired"}, {"id": 14, "status": 1, "name": "Debian"}}}
	case "GET /api/v1/mirror_os/enable":
		return ok(data{"group": []data{{"id": 4, "name": "Linux"}}, "os": []data{{"mirror_os_id": 14, "os_name": "Debian", "group_id": 4}}})
	case "POST /api/v1/server/auto_assign", "POST /v1/clouds":
		if h.Created > 0 {
			return nil
		}
		cpu, mem := 2, 2048
		if s.modern {
			if n("server_group_id") != 8 || n("mirror_os_id") != 14 {
				return nil
			}
		} else {
			if n("client") != 31 || n("area") != 8 || n("os") != 14 || n("memory") < 1024 || n("cpu") < 1 || n("system_disk_size") < 1 || d["rootpass"] == nil {
				return nil
			}
			cpu, mem = n("cpu"), n("memory")
		}
		*h = State{Created: 1, Power: "on", In: n("in_bw"), Out: n("out_bw"), CPU: cpu, Memory: mem}
		if !s.modern {
			h.Installs++
		}
		return ok(data{"id": 42})
	}
	prefix := "/v1/clouds/42"
	if s.modern {
		prefix = "/api/v1/server/42"
		if r.Method == "GET" {
			if r.URL.Query().Get("id") != "42" {
				return nil
			}
		} else if d["id"] != "42" || n("product_id") != 42 {
			return nil
		}
	}
	if h.Created == 0 || h.Terminated != 0 || !strings.HasPrefix(r.URL.Path, prefix) {
		return nil
	}
	action := r.Method + " " + strings.TrimPrefix(r.URL.Path, prefix)
	switch action {
	case "GET ", "GET /power_status", "GET /status":
		state := h.Power
		if h.Suspended {
			state = "suspended"
		}
		info := data{"id": 42, "hostname": "fixture", "memory": h.Memory, "cpu": h.CPU, "system_disk_size": 40, "in_bw": h.In, "out_bw": h.Out}
		if s.modern {
			info["primary_ip"] = "192.0.2.42"
			info["power_status"] = state
			info["task_name"] = "idle"
		} else {
			info["mainip"] = "192.0.2.42"
			info["status"] = state
		}
		return ok(info)
	case "POST /power_on", "POST /on", "POST /power_reboot", "POST /reboot":
		h.Power = "on"
	case "POST /power_off", "POST /off":
		h.Power = "off"
	case "POST /suspend":
		h.Suspended = true
	case "POST /unsuspend":
		h.Suspended = false
	case "POST /reinstall", "PUT /reinstall":
		if s.modern && (n("mirror_os_id") != 14 || d["os_password"] == nil) || !s.modern && n("os") != 14 {
			return nil
		}
		h.Installs++
	case "PUT /password", "POST /password_reset":
		if d["password"] == nil && d["new_password"] == nil {
			return nil
		}
		h.Resets++
	case "POST /vnc":
		if !s.modern {
			return data{"status": "success", "vnc_url_https": Link}
		}
		return ok(data{"vnc_link_url": Link})
	case "PUT /in_bandwidth":
		h.In = n("in_bw")
	case "PUT /out_bandwidth":
		h.Out = n("out_bw")
	case "PUT /bw":
		if _, ok := d["in_bw"]; ok {
			h.In = n("in_bw")
		}
		if _, ok := d["out_bw"]; ok {
			h.Out = n("out_bw")
		}
	case "PUT ":
		if n("cpu") > 0 {
			h.CPU = n("cpu")
		}
		if n("memory") > 0 {
			h.Memory = n("memory")
		}
	case "POST /terminate", "DELETE ":
		h.Terminated++
	default:
		return nil
	}
	return ok(data{"id": 42})
}
