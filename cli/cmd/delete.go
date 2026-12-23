package cmd

import (
	"charm.land/huh/v2"
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"ws/internal/config"
	"ws/internal/runner"
	"ws/internal/terminal"
)

var deleteYes bool

var deleteCmd = &cobra.Command{
	Use: "delete [project]", Aliases: []string{"rm"}, Short: "Delete a workspace config",
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := ""
		if len(args) == 1 {
			name = args[0]
		} else {
			var err error
			name, err = pickWorkspace()
			if err != nil {
				return err
			}
		}
		if err := config.ValidName(name); err != nil {
			return err
		}
		if _, ok := runner.Running(name); ok {
			terminal.Line("next", "accent", "Stop it with: ws stop "+name, 7)
			return fmt.Errorf("%s is running; cannot delete it", name)
		}
		if !deleteYes {
			if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
				return fmt.Errorf("pass --yes to delete %s without a terminal", name)
			}
			terminal.QuestionKind("delete", "danger", fmt.Sprintf("Delete workspace %q?", name), "This removes only ws's config for it. Your project files are not touched.", 7)
			choice := "No"
			if err := terminal.Select("", &choice, huh.NewOption("No", "No"), huh.NewOption("Yes, delete it", "Yes")); err != nil {
				return promptError(err)
			}
			if choice != "Yes" {
				return nil
			}
		}
		if err := config.Delete(name); err != nil {
			return err
		}
		terminal.Line("done", "done", "Deleted "+name, 7)
		return nil
	},
}

func init() {
	deleteCmd.Flags().BoolVarP(&deleteYes, "yes", "y", false, "delete without asking")
	rootCmd.AddCommand(deleteCmd)
}
