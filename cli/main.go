package main

import (
	"fmt"
	"os"
	"strings"
	"ws/cmd"
	"ws/internal/terminal"
)

func main() {
	if err := cmd.Execute(); err != nil {
		if strings.TrimSpace(err.Error()) == "Cancelled." {
			fmt.Fprintln(os.Stderr, "Cancelled.")
		} else {
			terminal.ErrorLine(strings.TrimSpace(err.Error()))
		}
		os.Exit(1)
	}
}
