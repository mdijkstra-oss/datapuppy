package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"structured-logs-tui/internal/query"
	"structured-logs-tui/internal/source"
	"structured-logs-tui/internal/tabs"
	"structured-logs-tui/internal/ui/viewer"
)

var errNoLog = errors.New(`no log given, name a file or a folder, or pipe one in:

  structured-logs-tui app.log
  structured-logs-tui logs/
  my-app | structured-logs-tui`)

func main() {
	if newCommand(term.IsTerminal(int(os.Stdin.Fd()))).Execute() != nil {
		os.Exit(1)
	}
}

// newCommand reads the log from a pipe if no path is given, unless the input is
// a terminal, because then nothing is piped in.
func newCommand(inputIsTerminal bool) *cobra.Command {
	return &cobra.Command{
		Use:          "structured-logs-tui [file or folder]",
		Short:        "Read structured logs from a file, a folder or a pipe",
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			stream, err := open(cmd, args, inputIsTerminal)
			if err != nil {
				return err
			}
			return viewer.Run(cmd.Context(), nameOf(args), func() (tabs.Arrival, bool, error) {
				update, more := <-stream.Updates()
				if !more {
					return tabs.Arrival{}, false, stream.Err()
				}
				return arrivalOf(update), true, nil
			})
		},
	}
}

func open(cmd *cobra.Command, args []string, inputIsTerminal bool) (*source.Stream, error) {
	if len(args) == 1 {
		return source.Follow(cmd.Context(), args[0])
	}
	if inputIsTerminal {
		return nil, errNoLog
	}
	return source.Read(cmd.Context(), cmd.InOrStdin()), nil
}

func nameOf(args []string) string {
	if len(args) == 0 {
		return "piped in"
	}
	return filepath.Base(args[0])
}

func arrivalOf(update source.Update) tabs.Arrival {
	a := tabs.Arrival{Texts: update.Texts, Summary: update.Summary, Layout: update.Layout, Old: update.Old}
	for _, line := range update.Lines {
		a.Lines = append(a.Lines, query.Line{File: line.File, Record: line.Record})
	}
	return a
}
