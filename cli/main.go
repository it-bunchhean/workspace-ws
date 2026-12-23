package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"ws/cmd"
	"ws/internal/terminal"
)

func main() {
	if err := cmd.Execute(); err != nil {
		if strings.EqualFold(strings.TrimSpace(err.Error()), "Cancelled.") ||
			errors.Is(err, errors.New("cancelled")) {
			fmt.Fprintln(os.Stdout, "ws cancelled")
			return
		}

		terminal.ErrorLine(err.Error())
		os.Exit(1)
	}
}
