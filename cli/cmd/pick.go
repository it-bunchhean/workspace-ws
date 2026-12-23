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
	terminal.Header("Choose a workspace", "Select a project to continue.")
	options := make([]huh.Option[string], 0, len(names))
	for _, name := range names {
		state := "(stopped)"
		if _, ok := runner.Running(name); ok {
			state = "(running)"
		}
		options = append(options, huh.NewOption(name+"  "+state, name))
	}
	var selected string
	if err := terminal.Select("Choose a workspace", &selected, options...); err != nil {
		return "", promptError(err)
	}
	return selected, nil
}
