package main

import (
	"fmt"
	"testing"
	"xiaoheiplay/plugin-demo/compat"
	p "xiaoheiplay/plugin/v1"
)

func TestTuraCloudRequests(t *testing.T) {
	for _, mode := range []string{"dcims", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			url := compat.Replay(t, mode, signature)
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
			check(s.Destroy(ctx, &p.DestroyRequest{InstanceId: 42}))
			if _, err := s.Shutdown(ctx, &p.ShutdownRequest{InstanceId: 99}); err == nil {
				t.Error("accepted a rejected operation")
			}
		})
	}
}
