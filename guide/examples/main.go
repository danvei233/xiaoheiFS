package main

import (
	"context"
	"time"

	sdk "xiaoheiplay/pkg/pluginsdk"
	pb "xiaoheiplay/plugin/v1"
)

type demo struct {
	pb.UnimplementedCoreServiceServer
	pb.UnimplementedSmsServiceServer
}

func (*demo) GetManifest(context.Context, *pb.Empty) (*pb.Manifest, error) {
	return &pb.Manifest{PluginId: "demo_sms", Name: "Demo SMS", Version: "0.1.0",
		Sms: &pb.SmsCapability{Send: true}}, nil
}

func (*demo) GetConfigSchema(context.Context, *pb.Empty) (*pb.ConfigSchema, error) {
	return &pb.ConfigSchema{JsonSchema: `{"type":"object","properties":{}}`, UiSchema: "{}"}, nil
}

func (*demo) ValidateConfig(context.Context, *pb.ValidateConfigRequest) (*pb.ValidateConfigResponse, error) {
	return &pb.ValidateConfigResponse{Ok: true}, nil
}

func (*demo) Init(context.Context, *pb.InitRequest) (*pb.InitResponse, error) {
	return &pb.InitResponse{Ok: true}, nil
}

func (*demo) ReloadConfig(context.Context, *pb.ReloadConfigRequest) (*pb.ReloadConfigResponse, error) {
	return &pb.ReloadConfigResponse{Ok: true}, nil
}

func (*demo) Health(context.Context, *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	return &pb.HealthCheckResponse{Status: pb.HealthStatus_HEALTH_STATUS_OK,
		Message: "demo only", UnixMillis: time.Now().UnixMilli()}, nil
}

func (*demo) Send(context.Context, *pb.SendSmsRequest) (*pb.SendSmsResponse, error) {
	// 演示明确拒绝发送，避免把测试消息误记为已投递。
	return &pb.SendSmsResponse{Ok: false, ErrorCode: "DEMO_ONLY", Error: "演示插件未发送短信"}, nil
}

func main() {
	s := &demo{}
	sdk.Serve(map[string]sdk.Plugin{
		sdk.PluginKeyCore: &sdk.CoreGRPCPlugin{Impl: s},
		sdk.PluginKeySMS:  &sdk.SmsGRPCPlugin{Impl: s},
	})
}
