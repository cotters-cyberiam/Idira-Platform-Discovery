package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsFzfAvailable(t *testing.T) {
	result := isFzfAvailable()

	found := false
	pathEnv := os.Getenv("PATH")
	if pathEnv != "" {
		for _, dir := range filepath.SplitList(pathEnv) {
			fullPath := filepath.Join(dir, "fzf.exe")
			if _, err := os.Stat(fullPath); err == nil {
				found = true
				break
			}
		}
	}

	if result != found {
		t.Fatalf("isFzfAvailable() = %v, expected %v", result, found)
	}
}
