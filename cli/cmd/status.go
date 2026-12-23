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
	fmt.Fprintln(tw, terminal.Dim("NAME")+"\t"+terminal.Dim("ROOT")+"\t"+terminal.Dim("STATE"))
	for _, n := range names {
		root := "(invalid config)"
		if p, err := config.Load(n); err == nil {
			root = p.Root
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", terminal.Accent(n), root, state(n))
	}
	return tw.Flush()
}

func showOne(name string) error {
	p, err := config.Load(name)
	if err != nil {
		return err
	}
	fmt.Printf("%s  %s\n", terminal.Dim("name"), terminal.Accent(p.Name))
	fmt.Printf("%s  %s\n", terminal.Dim("state"), state(p.Name))
	fmt.Printf("%s  %s\n", terminal.Dim("root"), p.Root)
	if p.Editor != "" {
		fmt.Printf("%s  %s\n", terminal.Dim("editor"), p.Editor)
	}
	if p.URL != "" {
		fmt.Printf("%s  %s\n", terminal.Dim("url"), p.URL)
	}
	if p.Browser != "" {
		fmt.Printf("%s  %s\n", terminal.Dim("browser"), p.Browser)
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
