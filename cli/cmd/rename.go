package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"ws/internal/config"
	"ws/internal/runner"
	"ws/internal/terminal"
)

var renameCmd = &cobra.Command{
	Use: "rename <old> <new>", Short: "Rename a workspace",
	Args: cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		oldName := ""
		if len(args) > 0 {
			oldName = args[0]
		} else {
			var err error
			oldName, err = pickWorkspace()
			if err != nil {
				return err
			}
		}
		terminal.Header("Rename workspace", oldName)
		newName := ""
		if len(args) > 1 {
			newName = args[1]
		} else {
			if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
				return fmt.Errorf("give the new workspace name")
			}
			if err := terminal.Input("New workspace name", &newName, ""); err != nil {
				return promptError(err)
			}
		}
		if err := config.ValidName(oldName); err != nil {
			return err
		}
		if err := config.ValidName(newName); err != nil {
			return err
		}
		if _, ok := runner.Running(oldName); ok {
			return fmt.Errorf("%s is running; stop it first", oldName)
		}
		if err := config.Rename(oldName, newName); err != nil {
			return err
		}
		terminal.Successf("Renamed %s to %s.", oldName, newName)
		return nil
	},
}

func init() { rootCmd.AddCommand(renameCmd) }
