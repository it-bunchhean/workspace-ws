package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"ws/internal/config"
	"ws/internal/runner"
	"ws/internal/terminal"
)

var statusCmd = &cobra.Command{
	Use:               "status [project]",
	Aliases:           []string{"list", "ls"},
	Short:             "Show all workspaces, or the details of one",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeProjects,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 1 {
			return showOne(args[0])
		}
		return showAll()
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func state(name string) string {
	if pid, ok := runner.Running(name); ok {
		return terminal.Green(fmt.Sprintf("running (pid %d)", pid))
	}
	return terminal.Dim("stopped")
}

func showAll() error {
	names, err := config.List()
	if err != nil {
		return err
	}
	terminal.Header("Workspaces", "Your configured development environments.")
	if len(names) == 0 {
		terminal.Section("No workspaces yet")
		terminal.Hintf("Run ws init inside a project folder to create one.")
		return nil
	}
	terminal.Section("Workspace status")
	for _, n := range names {
		root := "(invalid config)"
		if p, err := config.Load(n); err == nil {
			root = p.Root
		}
		terminal.Hintf("%s  %s", terminal.Accent(n), state(n))
		terminal.Dimf("    %s", root)
	}
	return nil
}

func showOne(name string) error {
	p, err := config.Load(name)
	if err != nil {
		return err
	}
	terminal.Header(p.Name, "Workspace details")
	terminal.Section("Overview")
	terminal.Hintf("State: %s", state(p.Name))
	terminal.Hintf("Root: %s", p.Root)
	if p.Editor != "" {
		terminal.Hintf("Editor: %s", p.Editor)
	}
	if p.URL != "" {
		terminal.Hintf("URL: %s", p.URL)
	}
	if p.Browser != "" {
		terminal.Hintf("Browser: %s", p.Browser)
	}
	if len(p.Run) > 0 {
		terminal.Section("Services")
		for _, s := range p.Run {
			dir := s.Dir
			if dir == "" {
				dir = "."
			}
			terminal.Hintf("%-12s %s (in %s)", s.Name, s.Cmd, dir)
		}
		if logs, err := config.LogDir(); err == nil {
			terminal.Hintf("Logs: %s (used with terminal editors)", filepath.Join(logs, p.Name+"-<service>.log"))
		}
	}
	return nil
}
