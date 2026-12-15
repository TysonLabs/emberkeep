package main

import (
	"os/exec"
	"syscall"
)

// quiet starts a program with no console window of its own. The server
// program is a console program, and a black window would open for it.
func quiet(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
