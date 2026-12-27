package main

import (
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func main() {
	if newCommand(term.IsTerminal(int(os.Stdin.Fd()))).Execute() != nil {
		os.Exit(1)
	}
}

// newCommand reads the log from a pipe if no file is given, unless the input is
// a terminal, because then nothing is piped in.
func newCommand(inputIsTerminal bool) *cobra.Command {
	return &cobra.Command{
		Use:  "structured-logs-tui [file]",
		RunE: func(cmd *cobra.Command, args []string) error { return nil },
	}
}
