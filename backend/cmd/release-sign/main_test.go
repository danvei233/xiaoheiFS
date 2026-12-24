package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
)

func TestKeyMatch(t *testing.T) {
	pub, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := base64.StdEncoding.EncodeToString(private.Seed())
	expected := base64.StdEncoding.EncodeToString(pub)
	for _, row := range []struct {
		seed, pub string
		ok        bool
	}{{seed, expected, true}, {"", expected, false}, {seed, "", false}, {seed, seed, false}} {
		if _, err := signingKey(row.seed, row.pub); (err == nil) != row.ok {
			t.Fatal("unexpected key check result")
		}
	}
}
func TestBadPackage(t *testing.T) {
	for _, name := range []string{"xiaoheifs-v1.0.0-windows-amd64.zip", "xiaoheifs-v1.0.0-linux-amd64.zip", "xiaoheifs-v1.0.0-windows-amd64.exe", "wrong.zip"} {
		if checkBundle(name, "v1.0.0", "test-key", []byte("not a ZIP")) == nil {
			t.Fatal("accepted invalid archive")
		}
	}
}
