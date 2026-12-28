package marketnet

import (
	"context"
	"net/netip"
	"testing"
)

func TestCNBPublicResolution(t *testing.T) {
	for _, tc := range []struct {
		host, initial, alternate string
		fallback, ok             bool
	}{
		{"cnb.cool", "169.254.1.44", "114.117.137.126", true, true},
		{"asset.cnb.cool", "169.254.1.49", "134.175.158.15", true, true},
		{"cnb.cool", "114.117.137.126", "", false, true},
		{"cnb.cool", "169.254.1.44", "169.254.169.254", true, false},
		{"cnb.cool", "169.254.1.44", "127.0.0.1", true, false},
		{"cnb.cool", "10.0.0.1", "", false, false},
		{"other.cnb.cool", "169.254.1.49", "", false, false},
		{"cnb.cool.example.org", "169.254.1.44", "", false, false},
		{"mirror.example.org", "169.254.1.44", "", false, false},
	} {
		called := false
		ips, err := publicDestinations(context.Background(), tc.host, []netip.Addr{netip.MustParseAddr(tc.initial)}, func(_ context.Context, host string) ([]netip.Addr, error) {
			called = true
			if !tc.fallback || host != tc.host {
				t.Fatalf("unexpected fallback: %s", host)
			}
			return []netip.Addr{netip.MustParseAddr(tc.alternate)}, nil
		})
		if (err == nil) != tc.ok || called != tc.fallback || (err == nil && (len(ips) != 1 || !public(ips[0]))) {
			t.Errorf("%+v: result %v %v", tc, ips, err)
		}
	}
	for _, ips := range [][]netip.Addr{nil, {netip.MustParseAddr("169.254.1.44"), netip.MustParseAddr("127.0.0.1")}, {netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("10.0.0.1")}} {
		if _, err := publicDestinations(context.Background(), "cnb.cool", ips, nil); err == nil {
			t.Fatal("unsafe or empty answer allowed")
		}
	}
}

func TestPublicURLs(t *testing.T) {
	for _, v := range []string{"127.0.0.1", "169.254.169.254", "::1", "10.0.0.1", "::ffff:192.168.1.1", "100.70.1.2"} {
		if public(netip.MustParseAddr(v)) {
			t.Fatal(v)
		}
	}
	if SecureURL("http://example.org") || SecureURL("https://usr:pw@example.org") {
		t.Fatal("url")
	}
}
