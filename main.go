package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

// Service is one long-running command (backend, frontend, ...).
type Service struct {
	Name string `yaml:"name"`
	Cmd  string `yaml:"cmd"`
	Dir  string `yaml:"dir"` 
}

// Project is one config file: <config dir>/ws/<name>.yaml
type Project struct {
	Name    string    `yaml:"name"`
	Root    string    `yaml:"root"`
	Editor  string    `yaml:"editor"`  
	URL     string    `yaml:"url"`     
	Browser string    `yaml:"browser"` 
	Run     []Service `yaml:"run"`
}

// editors that need a terminal to run in
var terminalEditors = map[string]bool{
	"vim": true, "nvim": true, "vi": true, "nano": true,
	"hx": true, "helix": true, "micro": true, "emacs": true,
}

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	switch os.Args[1] {
	case "up":
		if len(os.Args) < 3 {
			fatal("usage: ws up <project>")
		}
		up(os.Args[2])
	case "list":
		list()
	default:
		usage()
	}
}

func usage() {
	fmt.Println("ws - start your whole project with one command\n\n  ws up <project>   start editor, services and browser\n  ws list           list configured projects")
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "error:", msg)
	os.Exit(1)
}

func configDir() string {
	d, err := os.UserConfigDir() // %AppData% on Windows, ~/Library/Application Support on macOS, ~/.config on Linux
	if err != nil {
		fatal(err.Error())
	}
	return filepath.Join(d, "ws")
}

func expand(p string) string {
	if strings.HasPrefix(p, "~") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	return p
}

func list() {
	files, _ := filepath.Glob(filepath.Join(configDir(), "*.yaml"))
	if len(files) == 0 {
		fmt.Println("no projects yet. Put a YAML file in:", configDir())
		return
	}
	for _, f := range files {
		fmt.Println(strings.TrimSuffix(filepath.Base(f), ".yaml"))
	}
}

func load(name string) Project {
	path := filepath.Join(configDir(), name+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		fatal("cannot read " + path)
	}
	var p Project
	if err := yaml.Unmarshal(data, &p); err != nil {
		fatal("bad config: " + err.Error())
	}
	p.Root = expand(p.Root)
	return p
}

func up(name string) {
	p := load(name)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	editor := strings.Fields(p.Editor)
	termEditor := len(editor) > 0 && terminalEditors[filepath.Base(editor[0])]

	// In terminal-editor mode the editor owns the screen, so services log to files.
	logDir := ""
	if termEditor {
		logDir = filepath.Join(configDir(), "logs")
		os.MkdirAll(logDir, 0o755)
		fmt.Println("[ws] services log to", logDir)
	}

	// 1. services, in parallel
	var wg sync.WaitGroup
	for _, s := range p.Run {
		wg.Add(1)
		go func(s Service) {
			defer wg.Done()
			runService(ctx, p.Root, s, logDir, p.Name)
		}(s)
	}

	// 2. browser (small delay so servers can start)
	if p.URL != "" {
		go func() {
			select {
			case <-time.After(4 * time.Second):
				openURL(p.URL, p.Browser)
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
		c := exec.Command(editor[0], args...)
		c.Dir = p.Root
		if termEditor {
			// foreground: you work in the editor; quitting it stops everything
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := c.Run(); err != nil {
				fmt.Fprintln(os.Stderr, "[ws] editor error:", err)
			}
			fmt.Println("[ws] editor closed, stopping services...")
			stop()
			wg.Wait()
			return
		}
		if err := c.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "[ws] editor failed:", err)
		}
	}

	if len(p.Run) == 0 {
		return
	}
	fmt.Println("[ws] running. Press Ctrl+C to stop everything.")
	wg.Wait()
}

func shell(ctx context.Context, command string) *exec.Cmd {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		c = exec.CommandContext(ctx, "sh", "-c", command)
	}
	setupKill(c) // kill the whole process tree, not just the shell
	c.WaitDelay = 3 * time.Second
	return c
}

func runService(ctx context.Context, root string, s Service, logDir, project string) {
	c := shell(ctx, s.Cmd)
	c.Dir = filepath.Join(root, s.Dir)

	// where output goes
	var sink io.Writer = os.Stdout
	if logDir != "" {
		f, err := os.Create(filepath.Join(logDir, project+"-"+s.Name+".log"))
		if err == nil {
			defer f.Close()
			sink = f
		}
	}
	var mu sync.Mutex
	stdout, _ := c.StdoutPipe()
	stderr, _ := c.StderrPipe()
	if err := c.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] failed to start: %v\n", s.Name, err)
		return
	}
	var wg sync.WaitGroup
	for _, r := range []io.Reader{stdout, stderr} {
		wg.Add(1)
		go func(r io.Reader) {
			defer wg.Done()
			sc := bufio.NewScanner(r)
			for sc.Scan() {
				mu.Lock()
				fmt.Fprintf(sink, "[%s] %s\n", s.Name, sc.Text())
				mu.Unlock()
			}
		}(r)
	}
	wg.Wait()
	c.Wait()
	mu.Lock()
	fmt.Fprintf(sink, "[%s] stopped\n", s.Name)
	mu.Unlock()
}

func openURL(url, browser string) {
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
	default: // linux
		if browser != "" {
			c = exec.Command(browser, url)
		} else {
			c = exec.Command("xdg-open", url)
		}
	}
	// silence browser noise so it can't draw over a terminal editor
	c.Stdout, c.Stderr = nil, nil
	c.Start()
}
