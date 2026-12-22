package cmd

import (
	"github.com/spf13/cobra"

	"ws/internal/config"
	"ws/internal/runner"
)

var startCmd = &cobra.Command{
	Use:               "start <project>",
	Aliases:           []string{"up"},
	Short:             "Start the editor, services and browser for a workspace",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeProjects,
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := config.Load(args[0])
		if err != nil {
			return err
		}
		if err := p.Validate(); err != nil {
			return err
		}
		return runner.Start(p)
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
