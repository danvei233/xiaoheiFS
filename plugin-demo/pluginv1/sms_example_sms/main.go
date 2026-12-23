// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"xiaoheiplay/pkg/pluginsdk"
	v "xiaoheiplay/plugin/v1"
)

type core struct {
	v.UnimplementedCoreServiceServer
}
type sms struct {
	v.UnimplementedSmsServiceServer
}

func (*core) GetManifest(context.Context, *v.Empty) (*v.Manifest, error) {
	return &v.Manifest{PluginId: "example_sms", Name: "Example SMS", Version: "1.0.0", Sms: &v.SmsCapability{Send: true}}, nil
}
func (*core) GetConfigSchema(context.Context, *v.Empty) (*v.ConfigSchema, error) {
	return &v.ConfigSchema{JsonSchema: `{"type":"object","properties":{"test":{"type":"boolean","title":"启用演练"}},"required":["test"]}`, UiSchema: "{}"}, nil
}
func allowed(s string) bool {
	var conf struct{ Test bool }
	return json.Unmarshal([]byte(s), &conf) == nil && conf.Test
}
func (*core) ValidateConfig(_ context.Context, r *v.ValidateConfigRequest) (*v.ValidateConfigResponse, error) {
	if !allowed(r.GetConfigJson()) {
		return &v.ValidateConfigResponse{Error: "请启用演练"}, nil
	}
	return &v.ValidateConfigResponse{Ok: true}, nil
}
func (*core) Init(_ context.Context, r *v.InitRequest) (*v.InitResponse, error) {
	return &v.InitResponse{Ok: allowed(r.GetConfigJson())}, nil
}
func (*core) ReloadConfig(_ context.Context, r *v.ReloadConfigRequest) (*v.ReloadConfigResponse, error) {
	return &v.ReloadConfigResponse{Ok: allowed(r.GetConfigJson())}, nil
}
func (*core) Health(context.Context, *v.HealthCheckRequest) (*v.HealthCheckResponse, error) {
	return &v.HealthCheckResponse{Status: v.HealthStatus_HEALTH_STATUS_OK}, nil
}
func (*sms) Send(context.Context, *v.SendSmsRequest) (*v.SendSmsResponse, error) {
	return &v.SendSmsResponse{Ok: false, Error: "示例不会发送真实短信"}, nil
}
func main() {
	pluginsdk.Serve(map[string]pluginsdk.Plugin{
		pluginsdk.PluginKeyCore: &pluginsdk.CoreGRPCPlugin{Impl: &core{}},
		pluginsdk.PluginKeySMS:  &pluginsdk.SmsGRPCPlugin{Impl: &sms{}},
	})
}
