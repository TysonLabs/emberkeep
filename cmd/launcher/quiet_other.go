//go:build !windows

package main

import "os/exec"

// quiet does nothing here: only Windows opens a window for a program.
func quiet(cmd *exec.Cmd) {}
