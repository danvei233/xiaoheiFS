package plugintrust

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFullCoverage(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	dir := filepath.Join(t.TempDir(), "payment", "sample")
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	write := func(n string, b []byte) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(dir, n), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("manifest.json", []byte("{}"))
	write("icon.png", []byte("icon"))
	c, e := Scan(dir)
	if e != nil {
		t.Fatal(e)
	}
	c.KeyID = Digest(pub)[:16]
	b, _ := json.Marshal(c)
	write("checksums.json", b)
	write("signature.sig", ed25519.Sign(key, b))
	if status, _ := Verify(dir, nil); status == "official" {
		t.Fatal("self-asserted official")
	}
	if status, e := Verify(dir, []ed25519.PublicKey{pub}); e != nil || status != "local" {
		t.Fatal(status, e)
	}
	write("extra.exe", nil)
	if _, e := Verify(dir, []ed25519.PublicKey{pub}); e == nil {
		t.Fatal("extra file")
	}
	os.Remove(filepath.Join(dir, "extra.exe"))
	write("icon.png", []byte("other"))
	if _, e := Verify(dir, []ed25519.PublicKey{pub}); e == nil {
		t.Fatal("tampered icon")
	}
}
