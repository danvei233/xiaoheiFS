package order

import (
	"strings"
	"testing"
)

func TestOrderNumbersSameAccount(t *testing.T) {
	seen := map[string]bool{}
	for range 5000 {
		n := newOrderNumber("ORD", 7)
		if seen[n] || !strings.HasPrefix(n, "ORD-7-") {
			t.Fatal(n)
		}
		seen[n] = true
	}
}
