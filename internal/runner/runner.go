// Package runner starts and stops workspaces: it owns processes, pid files and the browser.
package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"ws/internal/config"
)

// Shell builds a command that runs line through the platform shell.
// Cancelling ctx kills the whole process tree, not just the shell.
func Shell(ctx context.Context, line string) *exec.Cmd {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/C", line)
	} else {
		c = exec.CommandContext(ctx, "sh", "-c", line)
	}
	setupKill(c)
	c.WaitDelay = 3 * time.Second
	return c
}

// OpenURL opens url in the named browser, or the system default when browser is empty.
func OpenURL(url, browser string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		if browser != "" {
			c = exec.Command("cmd", "/C", "start", "", browser, url)
		} else {
			c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		}
	case "darwin":
		if browser != "" {
			c = exec.Command("open", "-a", browser, url)
		} else {
			c = exec.Command("open", url)
		}
	default: // linux and others
		if browser != "" {
			c = exec.Command(browser, url)
		} else {
			c = exec.Command("xdg-open", url)
		}
	}
	// no output: it must not draw over a terminal editor
	c.Stdout, c.Stderr = nil, nil
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}

// --- pid files: how `ws stop` and `ws status` find a running workspace ---
//
// A pid file can outlive a ws that was killed with SIGKILL. Running() checks
// that the pid is alive, but cannot tell if the pid was reused by another program.

func pidPath(name string) (string, error) {
	dir, err := config.RunDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+".pid"), nil
}

// claim records the current process as the owner of workspace name.
func claim(name string) (release func(), err error) {
	path, err := pidPath(name)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		return nil, err
	}
	return func() { os.Remove(path) }, nil
}

// Running reports whether a ws process is currently running workspace name.
func Running(name string) (pid int, ok bool) {
	path, err := pidPath(name)
	if err != nil {
		return 0, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || n <= 0 || !alive(n) {
		return 0, false
	}
	return n, true
}

// Stop shuts down a running workspace and waits for it to exit.
func Stop(name string) error {
	pid, ok := Running(name)
	if !ok {
		return fmt.Errorf("%s is not running", name)
	}
	if err := terminate(pid); err != nil {
		return fmt.Errorf("stopping %s (pid %d): %w", name, pid, err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if !alive(pid) {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("%s (pid %d) did not exit within 10 seconds", name, pid)
}
