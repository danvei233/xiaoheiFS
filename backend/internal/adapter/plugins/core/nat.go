package plugins

import (
	"context"
	"slices"

	"google.golang.org/grpc"
	"xiaoheiplay/internal/domain"
	v1 "xiaoheiplay/plugin/v1"
)

func validPortProtocols(declared []string, running *v1.AutomationCapability) bool {
	if !slices.Equal(declared, running.GetPortMappingProtocols()) {
		return false
	}
	if len(declared) > 0 && !slices.Contains(running.GetFeatures(), v1.AutomationFeature_AUTOMATION_FEATURE_PORT_MAPPING) {
		return false
	}
	for i, p := range declared {
		if (p != "tcp" && p != "udp" && p != "tcp+udp") || slices.Contains(declared[:i], p) {
			return false
		}
	}
	return true
}

// Bind the check to the actual process. An old plugin would silently ignore
// the new protobuf field if it took over between discovery and submission.
type protocolClient struct {
	v1.AutomationServiceClient
	protocols []string
}

func (c *protocolClient) AddPortMapping(ctx context.Context, req *v1.AddPortMappingRequest, opts ...grpc.CallOption) (*v1.OperationResult, error) {
	if req.GetProtocol() != "" && !slices.Contains(c.protocols, req.Protocol) {
		return nil, domain.ErrPortProtocolUnsupported
	}
	return c.AutomationServiceClient.AddPortMapping(ctx, req, opts...)
}
