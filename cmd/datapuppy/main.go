package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/report"
	"github.com/mdijkstra-oss/datapuppy/internal/source"
	"github.com/mdijkstra-oss/datapuppy/internal/tabs"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/viewer"
)

var errNoLog = errors.New(`no log given, name a file or a folder, or pipe one in:

  datapuppy app.log
  datapuppy logs/
  my-app | datapuppy`)

func main() {
	if newCommand(term.IsTerminal(int(os.Stdin.Fd()))).Execute() != nil {
		os.Exit(1)
	}
}

// newCommand reads the log from a pipe if no path is given, unless the input is
// a terminal, because then nothing is piped in.
func newCommand(inputIsTerminal bool) *cobra.Command {
	var ask report.Question
	cmd := &cobra.Command{
		Use:          "datapuppy [file or folder]",
		Short:        "Follow or query JSON logs from a file, a folder or a pipe",
		Long:         help,
		Example:      examples,
		Version:      version(),
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			withScreen := cmd.Flags().NFlag() == 0 && term.IsTerminal(int(os.Stdout.Fd()))
			stream, err := open(cmd, args, inputIsTerminal, withScreen)
			if err != nil {
				return err
			}
			if !withScreen {
				return printAnswer(cmd, stream, ask)
			}
			return viewer.Run(cmd.Context(), nameOf(cmd.Context(), args), func() (tabs.Arrival, bool, error) {
				update, more := <-stream.Updates()
				if !more {
					return tabs.Arrival{}, false, stream.Err()
				}
				return arrivalOf(update), true, nil
			})
		},
	}
	addOptions(cmd, &ask)
	addDog(cmd)
	return cmd
}

func open(cmd *cobra.Command, args []string, inputIsTerminal, follow bool) (*source.Stream, error) {
	if len(args) == 1 && !follow {
		return source.ReadAll(cmd.Context(), args[0])
	}
	if len(args) == 1 {
		return source.Follow(cmd.Context(), args[0])
	}
	if inputIsTerminal {
		return nil, errNoLog
	}
	return source.Read(cmd.Context(), cmd.InOrStdin()), nil
}

func nameOf(ctx context.Context, args []string) string {
	if len(args) == 0 {
		return nameOfPipe(ctx)
	}
	return filepath.Base(args[0])
}

func arrivalOf(update source.Update) tabs.Arrival {
	a := tabs.Arrival{Summary: update.Summary, Layout: update.Layout, Old: update.Old, CantRead: update.CantRead}
	for _, line := range update.Lines {
		a.Lines = append(a.Lines, query.Line{File: line.File, Record: line.Record})
	}
	return a
}
