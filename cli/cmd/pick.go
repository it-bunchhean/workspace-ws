package cmd

import (
	"fmt"
	"os"

	"charm.land/huh/v2"
	"ws/internal/config"
	"ws/internal/runner"
	"ws/internal/terminal"
)

func pickWorkspace() (string, error) {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return "", fmt.Errorf("give a project name")
	}
	names, err := config.List()
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		terminal.Hintf("Run ws init inside a project folder to create a workspace.")
		return "", fmt.Errorf("no workspaces found")
	}
	options := make([]huh.Option[string], 0, len(names))
	for _, name := range names {
		hint := terminal.Dim("(stopped)")
		if _, ok := runner.Running(name); ok {
			hint = terminal.Green("(running)")
		}
		options = append(options, huh.NewOption(name+"  "+hint, name))
	}
	var selected string
	terminal.Question("pick", "Which workspace?", "", 4)
	if err := terminal.Select("", &selected, options...); err != nil {
		return "", promptError(err)
	}
	return selected, nil
}
