//go:build windows

package runner

import (
	"os"
	"os/exec"
	"strconv"
)

func killTree(pid int) error {
	return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run()
}

// setupKill kills the whole process tree when the command is cancelled.
func setupKill(c *exec.Cmd) {
	c.Cancel = func() error { return killTree(c.Process.Pid) }
}

// forceKill is the last resort for a service that did not stop.
func forceKill(c *exec.Cmd) {
	if c.Process != nil {
		killTree(c.Process.Pid)
	}
}

func setupEditorCancel(c *exec.Cmd) {
	c.Cancel = func() error { return c.Process.Kill() }
}

// terminate stops the ws process with this pid and everything it started.
func terminate(pid int) error { return killTree(pid) }

func alive(pid int) bool {
	p, err := os.FindProcess(pid) // fails on Windows when the process no longer exists
	if err != nil {
		return false
	}
	p.Release()
	return true
}
