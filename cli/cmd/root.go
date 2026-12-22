// Package cmd holds the ws command line: one file per command.
package cmd

import (
	"github.com/spf13/cobra"

	"ws/internal/config"
)

var rootCmd = &cobra.Command{
	Use:   "ws",
	Short: "Start your whole project workspace with one command",
	Long: `ws starts everything a project needs (editor, dev servers, browser) with one command.

  ws init              create a workspace for the current folder
  ws start <project>   start the editor, services and browser
  ws stop <project>    stop a running workspace
  ws status            show all workspaces and what is running`,
	SilenceUsage: true,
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
