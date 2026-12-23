package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"ws/internal/config"
	"ws/internal/terminal"
)

var editCmd = &cobra.Command{
	Use: "edit [project]", Short: "Edit a workspace config",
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
		p, err := config.Load(name)
		if err != nil {
			return err
		}
		path, err := config.Path(name)
		if err != nil {
			return err
		}
		editor := os.Getenv("VISUAL")
		if editor == "" {
			editor = os.Getenv("EDITOR")
		}
		if editor == "" {
			editor = p.Editor
		}
		if editor == "" {
			if runtime.GOOS == "windows" {
				editor = "notepad"
			} else if _, err := exec.LookPath("nano"); err == nil {
				editor = "nano"
			} else {
				editor = "vi"
			}
		}
		parts := strings.Fields(editor)
		if len(parts) == 0 {
			return fmt.Errorf("editor command is empty")
		}
		c := exec.Command(parts[0], append(parts[1:], path)...)
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("editor: %w", err)
		}
		p, err = config.Load(name)
		if err != nil {
			return fmt.Errorf("edited config is invalid: %w", err)
		}
		if err := p.Validate(); err != nil {
			return fmt.Errorf("edited config is invalid: %w", err)
		}
		terminal.Line("done", "done", "Updated "+name, 7)
		return nil
	},
}

func init() { rootCmd.AddCommand(editCmd) }
