package automation

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
	"xiaoheiplay/internal/domain"
)

func TestHostNoticesAreNotDeletionProof(t *testing.T) {
	unrelated := status.Error(codes.NotFound, "gateway route not found")
	for input, want := range map[error]error{
		status.Error(codes.NotFound, "魔方云未找到该实例"):             domain.ErrCloudHostNotFound,
		status.Error(codes.FailedPrecondition, "魔方云实例已进入回收站"): domain.ErrCloudHostRecycled,
		unrelated: unrelated,
	} {
		got := cloudReadError(input)
		if got != want || got == domain.ErrUpstreamHostMissing {
			t.Fatalf("unexpected interpretation: %v", got)
		}
		if input != unrelated && mapRPCBusinessError(got) != want {
			t.Fatalf("lost typed error: %v", got)
		}
	}
}
