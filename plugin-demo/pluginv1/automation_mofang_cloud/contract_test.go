//go:build host_integration

package main

import (
	"flag"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"xiaoheiplay/plugin-demo/compat"
	"xiaoheiplay/plugin-demo/compat/mofangcloud"
	p "xiaoheiplay/plugin/v1"
)

func TestTuraCloudRequests(t *testing.T) {
	for _, mode := range []string{"dcims", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			exerciseCloud(t, mode, compat.Replay(t, mode, signature), false)
		})
	}
}

var turaCloud = flag.String("tura-cloud", "", "trusted pinned TuraIDC checkout, optional PHP comparison")

func TestCloudSimulator(t *testing.T) {
	for _, mode := range []string{"dcims", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			sim := mofangcloud.New(mode)
			h := httptest.NewServer(sim)
			defer h.Close()
			exerciseCloud(t, mode, h.URL, true)
			got, requests := sim.Snapshot()
			if got.Created != 1 || got.Installs != 2 || got.Resets != 1 || got.Suspended || got.Power != "on" || got.In != 20 || got.Out != 20 || got.Terminated != 1 {
				t.Fatalf("state %+v", got)
			}
			if mode == "legacy" && (got.CPU != 3 || got.Memory != 4096) {
				t.Fatal("CPU-only or RAM change lost", got)
			}
			if len(requests) != len(cleanInventory(requests))+2 {
				t.Fatal("expected two availability checks")
			}
			if *turaCloud == "" {
				return
			}
			reference := mofangcloud.New(mode)
			r := httptest.NewServer(reference)
			defer r.Close()
			u, _ := url.Parse(r.URL)
			cmd := exec.CommandContext(t.Context(), "php", "-n", "../../compat/capture.php", *turaCloud, "--local-cloud", u.Port(), mode)
			if data, e := cmd.CombinedOutput(); e != nil {
				t.Fatalf("reference: %v %s", e, data)
			}
			expected, calls := reference.Snapshot()
			if got != expected {
				t.Fatalf("Go %+v vs reference %+v", got, expected)
			}
			// The plugin revalidates availability before each destructive operation.
			clean := cleanInventory(requests)
			if !slices.Equal(calls, clean) {
				for i, c := range calls {
					if i >= len(clean) || clean[i] != c {
						t.Fatalf("request %d differs: expected %s", i+1, c)
					}
				}
				t.Fatal("request count", len(calls), len(clean))
			}
			t.Logf("PHP/Go agree on %d calls, %d additional availability checks, final state %+v", len(calls), len(requests)-len(calls), got)
		})
	}
}

func exerciseCloud(t *testing.T, mode, url string, extended bool) {
	t.Helper()
	ctx := t.Context()
	s := &server{}
	init, err := s.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":%q,"account":"agent","secret":%q,"server_group_id":8,"client_id":31}`, url, mode, compat.Secret)})
	if err != nil || !init.Ok {
		t.Fatal(init, err)
	}
	if mode == "legacy" {
		areas, e := s.ListAreas(ctx, &p.Empty{})
		if e != nil || len(areas.Items) != 1 || areas.Items[0].Id != 8 {
			t.Fatal(areas, e)
		}
	}
	images, e := s.ListImages(ctx, &p.ListImagesRequest{LineId: 8})
	if e != nil || len(images.Items) != 1 || images.Items[0].Id != 14 {
		t.Error("only enabled image 14 should be available", images, e)
	}
	created, err := s.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: 8, ImageId: 14, Name: "fixture", Password: compat.Password, Cpu: 2, MemoryGb: 2, DiskGb: 40, BandwidthMbps: 10})
	if err != nil || created.InstanceId != 42 {
		t.Fatal(created, err)
	}
	check := func(r *p.OperationResult, e error) {
		t.Helper()
		if e != nil || !r.Ok {
			t.Fatal(r, e)
		}
	}
	check(s.Start(ctx, &p.StartRequest{InstanceId: 42}))
	check(s.Shutdown(ctx, &p.ShutdownRequest{InstanceId: 42}))
	check(s.Reboot(ctx, &p.RebootRequest{InstanceId: 42}))
	check(s.ResetPassword(ctx, &p.ResetPasswordRequest{InstanceId: 42, Password: compat.Password}))
	check(s.Rebuild(ctx, &p.RebuildRequest{InstanceId: 42, ImageId: 14, Password: compat.Password}))
	link, err := s.GetVNCURL(ctx, &p.GetVNCURLRequest{InstanceId: 42})
	if err != nil || link.Url != "https://console.example.invalid/vnc" {
		t.Fatal(link, err)
	}
	check(s.Lock(ctx, &p.LockRequest{InstanceId: 42}))
	check(s.Unlock(ctx, &p.UnlockRequest{InstanceId: 42}))
	bw := int32(20)
	check(s.ElasticUpdate(ctx, &p.ElasticUpdateRequest{InstanceId: 42, BandwidthMbps: &bw}))
	if extended && mode == "legacy" {
		cpu, ram := int32(3), int32(4)
		check(s.ElasticUpdate(ctx, &p.ElasticUpdateRequest{InstanceId: 42, Cpu: &cpu, MemoryGb: &ram}))
	}
	check(s.Destroy(ctx, &p.DestroyRequest{InstanceId: 42}))
	if _, err := s.Shutdown(ctx, &p.ShutdownRequest{InstanceId: 99}); err == nil {
		t.Error("accepted a rejected operation")
	}
}

func TestUnavailableImageNeverSubmitted(t *testing.T) {
	for _, mode := range []string{"dcims", "legacy"} {
		sim := mofangcloud.New(mode)
		h := httptest.NewServer(sim)
		defer h.Close()
		s := &server{}
		ctx := t.Context()
		s.Init(ctx, &p.InitRequest{ConfigJson: fmt.Sprintf(`{"base_url":%q,"api_mode":%q,"account":"agent","secret":%q,"server_group_id":8,"client_id":31}`, h.URL, mode, compat.Secret)})
		if _, e := s.CreateInstance(ctx, &p.CreateInstanceRequest{LineId: 8, ImageId: 13, Password: compat.Password}); e == nil {
			t.Fatal("retired image allowed")
		}
		if _, e := s.Rebuild(ctx, &p.RebuildRequest{InstanceId: 42, ImageId: 13, Password: compat.Password}); e == nil {
			t.Fatal("retired reinstall allowed")
		}
		_, calls := sim.Snapshot()
		for _, c := range calls {
			if strings.Contains(c, "/auto_assign") || strings.Contains(c, "/reinstall") || strings.HasPrefix(c, "POST /v1/clouds?") {
				t.Errorf("%s submitted stale image", mode)
			}
		}
	}
}

func cleanInventory(requests []string) []string {
	clean := []string{}
	for _, v := range requests {
		if len(clean) > 0 && (strings.HasPrefix(v, "GET /api/v1/mirror_os/enable?") || strings.HasPrefix(v, "GET /v1/image?")) && slices.Contains(clean, v) {
			continue
		}
		clean = append(clean, v)
	}
	return clean
}
