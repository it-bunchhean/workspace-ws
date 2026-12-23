// Package cmd holds the ws command line: one file per command.
package cmd

import (
	"charm.land/huh/v2"
	"github.com/spf13/cobra"
	"os"

	"ws/internal/terminal"

	"ws/internal/config"
)

var rootCmd = &cobra.Command{
	Use:   "ws",
	Short: "Start your whole project workspace with one command",
	Long: `ws starts everything a project needs (editor, dev servers, browser) with one command.

  ws init              create a workspace for the current folder
  ws start <project>   start the editor, services and browser
  ws stop <project>    stop a running workspace
  ws status            show all workspaces and what is running
  ws edit/delete/rename manage workspace configs`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runRootMenu,
}

func runRootMenu(cmd *cobra.Command, args []string) error {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return cmd.Help()
	}
	terminal.Header("Workspace manager", "Choose an action.")
	choices := []struct{ label, command string }{
		{"Start a workspace", "start"}, {"Stop a workspace", "stop"}, {"Show status", "status"},
		{"Create a workspace", "init"}, {"Edit a workspace", "edit"}, {"Rename a workspace", "rename"}, {"Delete a workspace", "delete"},
	}
	options := make([]huh.Option[string], 0, len(choices))
	for _, c := range choices {
		options = append(options, huh.NewOption(c.label, c.command))
	}
	var action string
	if err := terminal.Select("Choose an action", &action, options...); err != nil {
		return promptError(err)
	}
	root := cmd.Root()
	root.SetArgs([]string{action})
	return root.Execute()
}

// Execute runs the ws command line.
func Execute() error {
	return rootCmd.Execute()
}

// completeProjects offers workspace names for shell tab-completion.
func completeProjects(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	names, _ := config.List()
	return names, cobra.ShellCompDirectiveNoFileComp
}
