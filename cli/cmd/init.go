package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a workspace configuration.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Initializing workspace...")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
