//go:build !windows

package runner

import (
	"os/exec"
	"syscall"
)

// setupKill puts the command in its own process group and, on cancel,
// asks the whole group to terminate.
func setupKill(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGTERM) }
}

// forceKill is the last resort for a service that ignored SIGTERM.
func forceKill(c *exec.Cmd) {
	if c.Process != nil {
		syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	}
}

// setupEditorCancel lets a terminal editor shut down cleanly (restoring the terminal).
func setupEditorCancel(c *exec.Cmd) {
	c.Cancel = func() error { return c.Process.Signal(syscall.SIGTERM) }
}

// terminate asks the ws process with this pid to shut down.
func terminate(pid int) error { return syscall.Kill(pid, syscall.SIGTERM) }

func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
