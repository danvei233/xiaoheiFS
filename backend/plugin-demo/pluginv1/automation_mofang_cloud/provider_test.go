package main

import (
	"testing"
	p "xiaoheiplay/plugin/v1"
)

func TestProviderCreate(t *testing.T) {
	c := config{Mode: "legacy", Network: "nat"}
	r := &p.CreateInstanceRequest{DiskGb: 70, BandwidthMbps: 10, PortNum: 30, ProviderValuesJson: `{"system_disk_size":30,"port_count":0,"inbound_mbps":100,"outbound_mbps":20,"snapshot_count":2,"backup_count":3}`}
	d := object{}
	if e := c.applyPlan(d, r); e != nil {
		t.Fatal(e)
	}
	for k, want := range map[string]int64{"system_disk_size": 30, "data_disk_size": 40, "in_bw": 100, "out_bw": 20, "nat_acl_limit": 0, "snap_num": 2, "backup_num": 3} {
		if _, ok := d[k]; !ok || number(d, k) != want {
			t.Fatal(k, d)
		}
	}
	r.ProviderValuesJson = `{"system_disk_size":80}`
	if c.applyPlan(object{}, r) == nil {
		t.Fatal("over budget")
	}
	r.ProviderValuesJson = ""
	d = object{}
	if e := c.applyPlan(d, r); e != nil || d["data_disk_size"] != nil || number(d, "system_disk_size") != 70 || number(d, "in_bw") != 10 {
		t.Fatal(d, e)
	}
}
