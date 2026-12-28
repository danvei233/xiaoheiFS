package main

import (
	"testing"
	p "xiaoheiplay/plugin/v1"
)

func TestDefaultHealthWithoutProductCredentials(t *testing.T) {
	ctx := t.Context()
	s := new(server)
	check := func(want p.HealthStatus) {
		t.Helper()
		health, err := s.Health(ctx, &p.HealthCheckRequest{InstanceId: "default"})
		if err != nil || health.GetStatus() != want {
			t.Fatalf("health=%v err=%v, want %v", health, err, want)
		}
	}
	check(p.HealthStatus_HEALTH_STATUS_ERROR)
	bad, _ := s.Init(ctx, &p.InitRequest{InstanceId: "default", ConfigJson: `{"account":"missing-address"}`})
	if bad.Ok {
		t.Fatal("invalid product config accepted")
	}
	check(p.HealthStatus_HEALTH_STATUS_ERROR)
	for _, raw := range []string{"", "{}", " { } "} {
		init, err := s.Init(ctx, &p.InitRequest{InstanceId: "default", ConfigJson: raw})
		if err != nil || !init.Ok {
			t.Fatalf("default init: %v %v", init, err)
		}
		check(p.HealthStatus_HEALTH_STATUS_OK)
		if _, err := s.ListLines(ctx, &p.Empty{}); err == nil {
			t.Fatal("unconfigured instance must not access upstream")
		}
	}
	valid, _ := s.ValidateConfig(ctx, &p.ValidateConfigRequest{ConfigJson: "{}"})
	if valid.Ok {
		t.Fatal("product still requires credentials")
	}
}
