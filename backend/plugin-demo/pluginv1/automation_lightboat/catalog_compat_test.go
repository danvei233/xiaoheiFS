package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestLegacyCatalogFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php/api/cloud/line":
			w.Write([]byte(`{"code":1,"data":[{"area_id":"17","line_id":"42","state":"1"}]}`))
		case "/index.php/api/cloud/product":
			w.Write([]byte(`{"code":1,"data":{"123":{"product_name":"PHP","price":"19.80","host_cpu":"2","host_ram":"4","nat_port_num":"12"}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c := NewClient(server.URL, "test", time.Second)
	areas, e := c.ListAreas(t.Context())
	if e != nil || len(areas) != 1 || areas[0].Name != "Area 17" {
		t.Fatal(areas, e)
	}
	rows, e := c.ListProducts(t.Context(), 42)
	if e != nil || len(rows) != 1 || rows[0].ID != 123 || rows[0].Price != 1980 || rows[0].PortNum != 12 || rows[0].CPU != 2 {
		t.Fatal(rows, e)
	}
}

func TestOpenQZCatalogProvision(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php/api/cloud/product":
			if r.URL.Query().Get("line_id") != "68" {
				t.Error("missing line")
			}
			w.Write([]byte(`{"code":1,"data":{"55":{"id":55,"product_name":"A","price":"19.90","snapshot_num":0,"backup_num":2,"nat_port_num":0,"traffic":250,"ipnum":1,"nat_domain_num":5,"is_nat":0}}}`))
		case "/index.php/api/cloud/create_host":
			q := r.URL.Query()
			if q.Get("snapshot") != "0" || q.Get("backups") != "2" || q.Get("port_num") != "0" || q.Has("ipnum") || q.Has("traffic") {
				t.Error("unexpected provisioning limits")
			}
			w.Write([]byte(`{"code":1,"data":{"host_id":123}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	a := automationServer{core: &coreServer{cfg: config{BaseURL: server.URL, APIKey: "test", TimeoutSec: 2}}}
	r, e := a.ListPackages(t.Context(), &pluginv1.ListPackagesRequest{LineId: 68})
	if e != nil || len(r.Items) != 1 {
		t.Fatal(r, e)
	}
	p := r.Items[0]
	if p.MonthlyPrice != 1990 || p.Quotas == nil || !p.Quotas.PortSpecified || p.Quotas.GetTrafficGb() != 250 || p.Quotas.GetIpCount() != 1 || p.Quotas.GetDomainCount() != 5 || p.Quotas.IsNat == nil || p.Quotas.GetIsNat() != 0 {
		t.Fatal(p)
	}
	_, e = a.CreateInstance(t.Context(), &pluginv1.CreateInstanceRequest{LineId: 68, Snapshot: p.Quotas.Snapshot, Backups: p.Quotas.Backups, PortSpecified: p.Quotas.PortSpecified})
	if e != nil {
		t.Fatal(e)
	}
}
