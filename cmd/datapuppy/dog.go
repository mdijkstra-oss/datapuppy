package main

import (
	"io"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// dog is a bit shorter than the lines of the help.
const dog = `
▄                                                            ▄██▀█▄
█▄                                                          ▄▒▒█████▀
 ████████████████████████████████████████████████████████████▒▒██
 ██▀██▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀██▀██▀
`

const dogWidth = 69

// addDog puts the dog below the help, but only in a terminal, so that scripts and
// agents don't have to read it.
func addDog(cmd *cobra.Command) {
	printHelp := cmd.HelpFunc()
	cmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		printHelp(cmd, args)
		if out := cmd.OutOrStdout(); widthOf(out) >= dogWidth {
			_, _ = io.WriteString(out, dog)
		}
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
