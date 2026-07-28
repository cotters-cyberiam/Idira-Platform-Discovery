package main

import "os/exec"

func isFzfAvailable() bool {
	_, err := exec.LookPath("fzf")
	return err == nil
}
