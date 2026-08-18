package main

import "testing"

func TestDefaultPublicDirEnvironmentOverride(t *testing.T) {
	t.Setenv("PB_PUBLIC_DIR", "/tmp/custom-public")
	if got := defaultPublicDir(); got != "/tmp/custom-public" {
		t.Fatalf("defaultPublicDir() = %q, want environment override", got)
	}
}
