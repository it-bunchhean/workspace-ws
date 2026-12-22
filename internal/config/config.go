package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Service is one long-running command (backend, frontend, ...).
type Service struct {
	Name string `yaml:"name"`
	Cmd  string `yaml:"cmd"`
	Dir  string `yaml:"dir,omitempty"` // relative to the project root
}

// Project is one workspace: <config dir>/ws/<name>.yaml
type Project struct {
	Name    string    `yaml:"name"`
	Root    string    `yaml:"root"`
	Editor  string    `yaml:"editor,omitempty"`  // code, idea, subl, nvim, vim ...
	URL     string    `yaml:"url,omitempty"`     // opened in the browser
	Browser string    `yaml:"browser,omitempty"` // firefox, chrome ... (empty = system default)
	Run     []Service `yaml:"run,omitempty"`
}

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidName checks that a workspace or service name is safe to use as a file name.
func ValidName(name string) error {
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid name %q: use letters, digits, '.', '_' or '-', starting with a letter or digit", name)
	}
	return nil
}

// Dir is the ws config folder:
// ~/.config/ws on Linux, ~/Library/Application Support/ws on macOS, %AppData%\ws on Windows.
func Dir() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "ws"), nil
}

// LogDir is where service output goes when a terminal editor owns the screen.
func LogDir() (string, error) { return sub("logs") }

// RunDir holds one pid file per running workspace.
func RunDir() (string, error) { return sub("run") }

func sub(name string) (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, name), nil
}

// Expand turns a leading ~ into the user's home folder.
func Expand(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// Validate checks that the workspace can actually be started.
func (p *Project) Validate() error {
	if err := ValidName(p.Name); err != nil {
		return err
	}
	if p.Root == "" {
		return errors.New("root is not set")
	}
	info, err := os.Stat(p.Root)
	if err != nil {
		return fmt.Errorf("root folder: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("root %q is not a folder", p.Root)
	}
	for i, s := range p.Run {
		if err := ValidName(s.Name); err != nil {
			return fmt.Errorf("run[%d]: %w", i, err)
		}
		if strings.TrimSpace(s.Cmd) == "" {
			return fmt.Errorf("run[%d] (%s): cmd is empty", i, s.Name)
		}
	}
	return nil
}
