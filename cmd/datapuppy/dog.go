package main

import (
	"io"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

// addDog puts the dog above the help, but only in a terminal, so that scripts and
// agents don't have to read it.
func addDog(cmd *cobra.Command) {
	printHelp := cmd.HelpFunc()
	cmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		if dog := (components.Dog{Width: widthOf(out)}).View(); dog != "" {
			_ = components.Print(out, dog+"\n")
		}
		printHelp(cmd, args)
	})
}

// widthOf is 0 if the output is not a terminal.
func widthOf(out io.Writer) int {
	file, isFile := out.(*os.File)
	if !isFile {
		return 0
	}
	width, _, err := term.GetSize(int(file.Fd()))
	if err != nil {
		return 0
	}
	return width
}
