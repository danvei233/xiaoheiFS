package pluginadmin

import (
	"context"
	"testing"
	"xiaoheiplay/internal/domain"
)

func TestNoExtraPaymentOrAutomationInstances(t *testing.T) {
	s := NewService(nil, nil, nil)
	for _, category := range []string{"payment", "automation", " Automation ", "Payment"} {
		if _, err := s.CreateInstance(context.Background(), category, "test", "extra"); err != domain.ErrPluginInstanceCreationDisabled {
			t.Fatalf("%s: %v", category, err)
		}
	}
	if err := s.UpdateConfigInstance(context.Background(), "automation", "test", "default", "{}"); err != domain.ErrUseGoodsConfig {
		t.Fatal(err)
	}
}
