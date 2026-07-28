package main

import (
	"os"
	"path/filepath"
)

func isFzfAvailable() bool {
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return false
	}
	for _, dir := range filepath.SplitList(pathEnv) {
		fullPath := filepath.Join(dir, "fzf.exe")
		if _, err := os.Stat(fullPath); err == nil {
			return true
		}
	}
	return false
}
