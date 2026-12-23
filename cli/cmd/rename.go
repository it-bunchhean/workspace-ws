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
		newName := ""
		if len(args) > 1 {
			newName = args[1]
		} else {
			if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
				return fmt.Errorf("give the new workspace name")
			}
			terminal.Question("rename", "What should the new name be?", "", 7)
			if err := terminal.Input("", &newName, ""); err != nil {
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
		terminal.Line("done", "done", fmt.Sprintf("Renamed %s to %s", oldName, newName), 7)
		return nil
	},
}

func init() { rootCmd.AddCommand(renameCmd) }
