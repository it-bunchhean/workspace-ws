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
				terminal.Infof("nothing is running")
				return nil
			}
		case len(args) == 1:
			names = args
		default:
			return errors.New("give a project name, or use --all")
		}

		var errs []error
		for _, n := range names {
			if err := runner.Stop(n); err != nil {
				errs = append(errs, err)
				continue
			}
			terminal.Successf("stopped %s", n)
		}
		return errors.Join(errs...)
	},
}

func init() {
	stopCmd.Flags().BoolVar(&stopAll, "all", false, "stop every running workspace")
	rootCmd.AddCommand(stopCmd)
}
