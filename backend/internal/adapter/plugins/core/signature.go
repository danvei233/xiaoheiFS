package plugins

import (
	"crypto/ed25519"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/plugintrust"
)

func VerifySignature(dir string, keys []ed25519.PublicKey) (domain.PluginSignatureStatus, error) {
	s, e := plugintrust.Verify(dir, keys)
	return domain.PluginSignatureStatus(s), e
}
