package main

import "testing"

func TestConfig(t *testing.T) {
	if allowed("{}") || allowed("bad") || !allowed(`{"test":true}`) {
		t.Fatal("invalid config policy")
	}
}
