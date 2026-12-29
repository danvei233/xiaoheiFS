package plugins

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"
	"xiaoheiplay/internal/domain"
	v1 "xiaoheiplay/plugin/v1"
)

type portRecorder struct {
	v1.AutomationServiceClient
	calls int
}

func (s *portRecorder) AddPortMapping(ctx context.Context, req *v1.AddPortMappingRequest, opts ...grpc.CallOption) (*v1.OperationResult, error) {
	s.calls++
	return &v1.OperationResult{Ok: true}, nil
}
func TestPortMappingProtocolGuard(t *testing.T) {
	for _, tc := range []struct {
		declared []string
		value    string
		allowed  bool
	}{
		{nil, "", true}, {nil, "udp", false}, {[]string{"tcp"}, "udp", false},
		{[]string{"udp", "tcp"}, "tcp+udp", false}, {[]string{"udp", "tcp+udp"}, "tcp+udp", true},
	} {
		r := &portRecorder{}
		cli := protocolClient{r, tc.declared}
		_, e := cli.AddPortMapping(t.Context(), &v1.AddPortMappingRequest{Protocol: tc.value})
		if tc.allowed && (e != nil || r.calls != 1) || !tc.allowed && (!errors.Is(e, domain.ErrPortProtocolUnsupported) || r.calls != 0) {
			t.Fatalf("%+v: %v, %d calls", tc, e, r.calls)
		}
	}
}
func TestPortMappingProtocolDeclaration(t *testing.T) {
	a := &v1.AutomationCapability{Features: []v1.AutomationFeature{v1.AutomationFeature_AUTOMATION_FEATURE_PORT_MAPPING}}
	for _, tc := range []struct {
		list  []string
		valid bool
	}{{nil, true}, {[]string{"tcp", "udp", "tcp+udp"}, true}, {[]string{"udp", "udp"}, false}, {[]string{"all"}, false}} {
		a.PortMappingProtocols = tc.list
		if validPortProtocols(tc.list, a) != tc.valid {
			t.Fatal(tc)
		}
	}
	a.PortMappingProtocols = []string{"tcp"}
	if validPortProtocols([]string{"udp"}, a) {
		t.Fatal("mismatched manifest")
	}
	a.Features = nil
	if validPortProtocols([]string{"tcp"}, a) {
		t.Fatal("missing port_mapping")
	}
}
