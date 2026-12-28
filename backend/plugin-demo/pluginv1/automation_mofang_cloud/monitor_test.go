package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	p "xiaoheiplay/plugin/v1"
)

func TestLegacyMonitor(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/login":
			fmt.Fprint(w, `"session"`)
		case "/v1/clouds/real_data":
			if r.Method != "POST" || r.Header.Get("access-token") != "session" || r.FormValue("id[]") == "" {
				t.Error("missing monitor parameters")
			}
			fmt.Fprint(w, `[{"id":50,"cpu_usage":"3.0","memory_usage":"-1.00","current_in_bw":"0bps","current_out_bw":"0bps"},{"id":41,"cpu_usage":"1.40","memory_usage":"16.00","current_in_bw":"137Kbps","current_out_bw":"1.2Mbps"}]`)
		default:
			t.Error("unexpected route")
		}
	}))
	defer h.Close()
	s := &server{}
	s.Init(t.Context(), &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":"legacy","account":"test","secret":"test","client_id":6}`, h.URL)})
	get := func(id int64) (object, error) {
		r, err := s.GetMonitor(t.Context(), &p.GetMonitorRequest{InstanceId: id})
		if err != nil {
			return nil, err
		}
		var row object
		err = json.Unmarshal([]byte(r.RawJson), &row)
		return row, err
	}
	v, err := get(41)
	if err != nil {
		t.Fatal(err)
	}
	net := v["NetworkStats"].(object)
	if v["CpuStats"] != 1.4 || v["MemoryStats"] != 16.0 || net["BytesReceivedPersec"] != 17125.0 || net["BytesSentPersec"] != 150000.0 || v["StorageStats"] != -1.0 {
		t.Fatal(v)
	}
	if _, err := get(42); err == nil {
		t.Fatal("other host accepted")
	}
	if m, err := get(50); err != nil || m["MemoryStats"] != -1.0 {
		t.Fatal("missing memory masked CPU data", m, err)
	}
}
