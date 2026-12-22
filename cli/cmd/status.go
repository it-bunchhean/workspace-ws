package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"ws/internal/config"
	"ws/internal/runner"
	"ws/internal/terminal"
)

var statusCmd = &cobra.Command{
	Use:               "status [project]",
	Aliases:           []string{"list", "ls"},
	Short:             "Show all workspaces, or the details of one",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeProjects,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 1 {
			return showOne(args[0])
		}
		return showAll()
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func state(name string) string {
	if pid, ok := runner.Running(name); ok {
		return terminal.Green(fmt.Sprintf("running (pid %d)", pid))
	}
	return terminal.Dim("stopped")
}

func showAll() error {
	names, err := config.List()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		terminal.Infof("no workspaces yet. Run `ws init` inside a project folder.")
		return nil
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tROOT\tSTATE")
	for _, n := range names {
		root := "(invalid config)"
		if p, err := config.Load(n); err == nil {
			root = p.Root
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", n, root, state(n))
	}
	return tw.Flush()
}

func showOne(name string) error {
	p, err := config.Load(name)
	if err != nil {
		return err
	}
	fmt.Printf("name:    %s\n", p.Name)
	fmt.Printf("state:   %s\n", state(p.Name))
	fmt.Printf("root:    %s\n", p.Root)
	if p.Editor != "" {
		fmt.Printf("editor:  %s\n", p.Editor)
	}
	if p.URL != "" {
		fmt.Printf("url:     %s\n", p.URL)
	}
	if p.Browser != "" {
		fmt.Printf("browser: %s\n", p.Browser)
	}
	if len(p.Run) > 0 {
		fmt.Println("services:")
		for _, s := range p.Run {
			dir := s.Dir
			if dir == "" {
				dir = "."
			}
			fmt.Printf("  %-12s %s   (in %s)\n", s.Name, s.Cmd, dir)
		}
		if logs, err := config.LogDir(); err == nil {
			fmt.Printf("logs:    %s  (written when a terminal editor is used)\n", filepath.Join(logs, p.Name+"-<service>.log"))
		}
	}
	return nil
}
