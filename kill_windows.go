//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// setupKill puts the command in its own process group and kills the whole group on cancel.
func setupKill(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error {
		return syscall.Kill(-c.Process.Pid, syscall.SIGTERM)
	}
}
