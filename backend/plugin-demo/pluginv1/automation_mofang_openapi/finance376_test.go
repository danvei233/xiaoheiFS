package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"xiaoheiplay/internal/app/shared"
)

// Minimal public 3.7.6 product response. Choice IDs, resource quantities
// and the cloud controller's template ID belong to different namespaces.
const product376 = `{"status":200,"data":{"products":{"id":35,"gid":9,"type":"dcimcloud","name":"2H4G","description":"&lt;p&gt;系统盘：30G&lt;/p&gt;"},"product_pricings":[{"currency":1,"monthly":"58.00"}],"config_groups":[{"options":[
 {"id":544,"option_name":"area|区域","option_type":12,"sub":[{"id":1541,"option_name":"4|CN^二区"}]},
 {"id":545,"option_name":"os|操作系统","option_type":5,"sub":[{"id":1542,"option_name":"79|Ubuntu^Ubuntu-24.04.1-x64"}]},
 {"id":546,"option_name":"cpu|CPU","option_type":6,"sub":[{"id":1554,"option_name":"2|2核"}]},
 {"id":547,"option_name":"memory|内存","option_type":8,"sub":[{"id":1555,"option_name":"4096|4G"}]},
 {"id":548,"option_name":"bw|带宽","option_type":11,"qty_minimum":30,"qty_maximum":30,"qty_stage":1,"sub":[{"id":1556,"option_name":"带宽"}]},
 {"id":549,"option_name":"ip_num|IP数量","option_type":4,"qty_minimum":0,"qty_maximum":0,"qty_stage":1,"sub":[]},
 {"id":550,"option_name":"data_disk_size|数据盘","option_type":14,"qty_minimum":50,"qty_maximum":50,"qty_stage":1,"sub":[{"id":1558,"option_name":"数据盘"}]}
]}]}}`

func request376() shared.AutomationCreateHostRequest {
	return shared.AutomationCreateHostRequest{LineID: 35, PackageID: 35, CPU: 2, MemoryGB: 4, DiskGB: 30, Bandwidth: 30, ImageID: 1542, ExpireTime: time.Now().AddDate(0, 1, 0)}
}

func TestFinance376Product(t *testing.T) {
	adds := 0
	a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cart/get_product_config":
			fmt.Fprint(w, product376)
		case "/cart/clear":
			fmt.Fprint(w, `{"status":200}`)
		case "/cart/add_to_shop":
			adds++
			for k, v := range map[string]string{"pid": "35", "qty": "1", "billingcycle": "monthly", "configoption[544]": "1541", "configoption[545]": "1542", "configoption[546]": "1554", "configoption[547]": "1555", "configoption[548]": "30", "configoption[549]": "0", "configoption[550]": "50", "os[id]": "1542"} {
				if got := r.PostFormValue(k); got != v {
					t.Errorf("%s got %q want %q", k, got, v)
				}
			}
			fmt.Fprint(w, `{"status":400}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	})
	a.core.cfg.Profile = "module_v1"
	c, _ := a.core.newClient()
	c.enableCatalog = true
	c.enableCreateHost = true
	rows, e := c.ListProducts(t.Context(), 35)
	if e != nil || len(rows) != 1 || rows[0].Price != 5800 || rows[0].CPU != 2 || rows[0].MemoryGB != 4 || rows[0].DiskGB != 30 || rows[0].Bandwidth != 30 {
		t.Errorf("specs %+v %v", rows, e)
	}
	imgs, e := c.ListImages(t.Context(), 35)
	if e != nil || len(imgs) != 1 || imgs[0].Name != "Ubuntu-24.04.1-x64" || imgs[0].ImageID != 1542 {
		t.Errorf("images %+v %v", imgs, e)
	}
	_, _ = c.CreateHost(t.Context(), request376())
	if adds != 1 {
		t.Fatalf("submitted %d times", adds)
	}
	for _, change := range []func(*shared.AutomationCreateHostRequest){
		func(r *shared.AutomationCreateHostRequest) { r.ImageID = 79 },
		func(r *shared.AutomationCreateHostRequest) { r.CPU = 4 },
		func(r *shared.AutomationCreateHostRequest) { r.Bandwidth = 31 },
		func(r *shared.AutomationCreateHostRequest) { r.MemoryGB = 2 },
		func(r *shared.AutomationCreateHostRequest) { c.configOptionTmpl = fields{"549": "1"} },
		func(r *shared.AutomationCreateHostRequest) { c.configOptionTmpl = fields{"550": "30"} },
		func(r *shared.AutomationCreateHostRequest) { c.configOptionTmpl = fields{"546": "1555"} },
	} {
		req := request376()
		change(&req)
		if _, e := c.CreateHost(t.Context(), req); e == nil || adds != 1 {
			t.Fatalf("invalid configuration sent, %d", adds)
		}
	}
}

func TestFinance376CatalogHierarchy(t *testing.T) {
	for _, mode := range []string{"full", "different pid", "missing"} {
		t.Run(mode, func(t *testing.T) {
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" {
					t.Error("catalog must be read only")
				}
				switch r.URL.Path {
				case "/cart/all":
					fmt.Fprint(w, `{"status":200,"data":{"products":[{"id":9,"name":"cn|枣庄","products":[{"id":35,"name":"2H4G"}]}]}}`)
				case "/cart/prolist":
					if mode == "missing" {
						http.NotFound(w, r)
						return
					}
					pid := 35
					if mode == "different pid" {
						pid = 41
					}
					fmt.Fprintf(w, `{"status":200,"data":{"fgs":[{"id":1,"name":"游戏云","group":[{"id":9,"name":"cn|枣庄","products":[{"id":%d,"name":"2H4G"},{"id":42,"name":"其他"}]}]}]}}`, pid)
				default:
					t.Errorf("unexpected %s", r.URL.Path)
				}
			})
			a.core.cfg.Profile = "module_v1"
			c, _ := a.core.newClient()
			groups, lines, e := c.financeCatalog(t.Context())
			name := "cn|枣庄"
			if mode == "full" {
				name = "游戏云 / cn|枣庄"
			}
			if e != nil || len(groups) != 1 || groups[0].ID != 9 || groups[0].Name != name || len(lines) != 1 || lines[0].ID != 35 || lines[0].AreaID != 9 {
				t.Fatal(groups, lines, e)
			}
		})
	}
}

func TestFinance376NATDetails(t *testing.T) {
	a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/host/header":
			fmt.Fprint(w, `{"status":200,"data":{"host_data":{"id":91,"domain":"vm","orderid":101,"domainstatus":"Active","productid":35,"type":"dcimcloud","port":22},"dcimcloud":{"nat_acl":"203.0.113.1:31001","nat_web":""},"config_options":[{"name_k":"cpu","sub_name":"2核"},{"name_k":"memory","sub_name":"4G"},{"name_k":"bw","sub_name":"30"},{"name_k":"data_disk_size","sub_name":"50"}]}}`)
		case "/host/list":
			if r.URL.Query().Get("search") != "vm" {
				t.Error("unscoped list")
			}
			fmt.Fprint(w, `{"status":200,"data":{"list":[{"id":92,"pid":35,"domain":"vm","orderid":101,"system_disk_size":"90G"},{"id":91,"pid":35,"domain":"vm","orderid":101,"system_disk_size":"Lin30G,Win30G"}],"sum":2}}`)
		case "/provision/default":
			fmt.Fprint(w, `{"status":200,"data":{"status":"on"}}`)
		default:
			t.Error("unexpected", r.URL.Path)
		}
	})
	c, _ := a.core.newClient()
	h, e := c.GetHostInfo(t.Context(), 91)
	if e != nil || h.RemoteIP != "203.0.113.1:31001" || h.CPU != 2 || h.MemoryGB != 4 || h.Bandwidth != 30 || h.DiskGB != 30 {
		t.Errorf("wrong instance: %+v (%v)", h, e)
	}
}

func TestSystemDiskGB(t *testing.T) {
	for label, want := range map[string]int{"30GB": 30, "Lin30G,Win30G": 30, "Lin30G,Win60G": 0, "50": 0, "30GB,": 0, "30G+50G": 0, "": 0} {
		if got := systemDiskGB(label); got != want {
			t.Errorf("%s: got %d, want %d", label, got, want)
		}
	}
}
