//go:build !js

package demofonts

import "testing"

func TestRegister(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatalf("Register() failed: %v", err)
	}
	if DisplayFamily == "" {
		t.Fatalf("expected non-empty DisplayFamily")
	}
}
