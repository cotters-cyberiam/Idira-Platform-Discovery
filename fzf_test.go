package main

import (
	"os/exec"
	"testing"
)

func TestIsFzfAvailable(t *testing.T) {
	result := isFzfAvailable()
	_, err := exec.LookPath("fzf")
	expected := err == nil
	if result != expected {
		t.Fatalf("isFzfAvailable() = %v, expected %v", result, expected)
	}
}
