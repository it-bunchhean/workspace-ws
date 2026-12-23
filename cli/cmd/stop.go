package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"ws/internal/config"
	"ws/internal/runner"
	"ws/internal/terminal"
)

var stopAll bool

var stopCmd = &cobra.Command{
	Use:               "stop [project]",
	Short:             "Stop a running workspace and everything it started",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeProjects,
	RunE: func(cmd *cobra.Command, args []string) error {
		var names []string
		switch {
		case stopAll && len(args) > 0:
			return errors.New("use either a project name or --all, not both")
		case stopAll:
			all, err := config.List()
			if err != nil {
				return err
			}
			for _, n := range all {
				if _, ok := runner.Running(n); ok {
					names = append(names, n)
				}
			}
			if len(names) == 0 {
				terminal.Section("Nothing to stop")
				terminal.Hintf("No workspace is running.")
				return nil
			}
		case len(args) == 1:
			names = args
		default:
			name, err := pickWorkspace()
			if err != nil {
				return err
			}
			names = []string{name}
		}

		var errs []error
		for _, n := range names {
			if err := config.ValidName(n); err != nil {
				errs = append(errs, err)
				continue
			}
			if err := runner.Stop(n); err != nil {
				errs = append(errs, err)
				continue
			}
			terminal.Successf("Workspace %s stopped.", n)
		}
		return errors.Join(errs...)
	},
}

func init() {
	stopCmd.Flags().BoolVar(&stopAll, "all", false, "stop every running workspace")
	rootCmd.AddCommand(stopCmd)
}
