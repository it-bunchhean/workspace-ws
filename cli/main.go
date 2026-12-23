package main

import (
	"errors"
	"os"

	"ws/cmd"
	"ws/internal/terminal"
)

func main() {
	if err := cmd.Execute(); err != nil {
		if errors.Is(err, cmd.ErrCancelled) {
			terminal.Cancelled()
			return
		}
		terminal.ErrorLine(err.Error())
		os.Exit(1)
	}
}
