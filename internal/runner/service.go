package runner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"ws/internal/config"
	"ws/internal/terminal"
)

const (
	browserDelay = 4 * time.Second // let the servers boot before opening the browser
	killGrace    = 5 * time.Second // how long a service gets to exit before SIGKILL
)

// editors that need a terminal to run in
var terminalEditors = map[string]bool{
	"vim": true, "nvim": true, "vi": true, "nano": true,
	"hx": true, "helix": true, "micro": true, "emacs": true,
}

func isTerminalEditor(cmd string) bool {
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(cmd), ".exe"))
	return terminalEditors[base]
}

// Start brings the whole workspace up: services, browser and editor.
// It blocks until the workspace is stopped (Ctrl+C, `ws stop`, or quitting a terminal editor).
func Start(p *config.Project) error {
	if pid, ok := Running(p.Name); ok {
		return fmt.Errorf("%s is already running (pid %d); stop it first with: ws stop %s", p.Name, pid, p.Name)
	}

	editor := strings.Fields(p.Editor)
	if len(editor) > 0 {
		if _, err := exec.LookPath(editor[0]); err != nil {
			return fmt.Errorf("editor %q not found in PATH", editor[0])
		}
	}
	inTerm := len(editor) > 0 && isTerminalEditor(editor[0])

	release, err := claim(p.Name)
	if err != nil {
		return err
	}
	defer release()

	// cancel() also stops the services, so it is how we shut everything down
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// A terminal editor owns the screen, so services log to files instead.
	logDir := ""
	if inTerm {
		dir, err := config.LogDir()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		logDir = dir
		if len(p.Run) > 0 {
			terminal.Infof("service logs are in %s", logDir)
		}
	}

	// 1. services, in parallel
	var wg sync.WaitGroup
	for i, s := range p.Run {
		wg.Add(1)
		go func(i int, s config.Service) {
			defer wg.Done()
			runService(ctx, p, s, i, logDir)
		}(i, s)
	}

	// 2. browser
	if p.URL != "" {
		go func() {
			select {
			case <-time.After(browserDelay):
				if err := OpenURL(p.URL, p.Browser); err != nil && !inTerm {
					terminal.Warnf("cannot open browser: %v", err)
				}
			case <-ctx.Done():
			}
		}()
	}

	// 3. editor
	if len(editor) > 0 {
		args := editor[1:]
		if len(args) == 0 {
			args = []string{"."}
		}
		if inTerm {
			// foreground: you work in the editor; quitting it stops everything
			c := exec.CommandContext(ctx, editor[0], args...)
			setupEditorCancel(c)
			c.Dir = p.Root
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := c.Run(); err != nil && ctx.Err() == nil {
				terminal.Warnf("editor: %v", err)
			}
			terminal.Infof("editor closed, stopping services...")
			cancel()
			wg.Wait()
			return nil
		}
		c := exec.Command(editor[0], args...)
		c.Dir = p.Root
		if err := c.Start(); err != nil {
			terminal.Warnf("editor failed: %v", err)
		} else {
			go c.Wait()
		}
	}

	if len(p.Run) == 0 {
		return nil
	}
	terminal.Infof("running %d service(s). Press Ctrl+C to stop everything.", len(p.Run))
	wg.Wait()
	return nil
}

// runService runs one service and streams its output with a [name] prefix.
func runService(ctx context.Context, p *config.Project, s config.Service, index int, logDir string) {
	c := Shell(ctx, s.Cmd)
	c.Dir = filepath.Join(p.Root, s.Dir)

	var out io.Writer = os.Stdout
	label := terminal.Label(s.Name, index)
	if logDir != "" {
		label = "[" + s.Name + "]"
		f, err := os.Create(filepath.Join(logDir, p.Name+"-"+s.Name+".log"))
		if err != nil {
			terminal.Warnf("%s: cannot create log file: %v", s.Name, err)
			out = io.Discard // never fall back to the screen the editor is using
		} else {
			defer f.Close()
			out = f
		}
	}

	stdout, err := c.StdoutPipe()
	if err != nil {
		terminal.Errorf("%s: %v", s.Name, err)
		return
	}
	stderr, err := c.StderrPipe()
	if err != nil {
		terminal.Errorf("%s: %v", s.Name, err)
		return
	}
	if err := c.Start(); err != nil {
		terminal.Errorf("%s: failed to start: %v", s.Name, err)
		return
	}

	// If the service ignores the polite shutdown, kill it after a grace period.
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			select {
			case <-time.After(killGrace):
				forceKill(c)
			case <-done:
			}
		case <-done:
		}
	}()

	var wg sync.WaitGroup
	for _, r := range []io.Reader{stdout, stderr} {
		wg.Add(1)
		go func(r io.Reader) {
			defer wg.Done()
			sc := bufio.NewScanner(r)
			sc.Buffer(make([]byte, 64*1024), 1024*1024)
			for sc.Scan() {
				fmt.Fprintf(out, "%s %s\n", label, sc.Text())
			}
			io.Copy(io.Discard, r) // keep draining if a line was too long, or the service would block
		}(r)
	}
	wg.Wait()
	c.Wait()
	fmt.Fprintf(out, "%s stopped\n", label)
}
