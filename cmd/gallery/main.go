// Shows every part of the UI in each of its states.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/gallery"
)

func main() {
	folder := flag.String("out", "", "save each state as a file in this folder")
	list := flag.Bool("list", false, "only list the names")
	light := flag.Bool("light", false, "use the colours for a light terminal")
	flag.Parse()
	gallery.UseLight(*light)
	states := gallery.Matching(flag.Arg(0))
	if len(states) == 0 {
		fail(fmt.Errorf("no state called %q, use -list to see them all", flag.Arg(0)))
	}
	for _, state := range states {
		if err := show(state, *folder, *list); err != nil {
			fail(err)
		}
	}
}

func show(state components.Preview, folder string, list bool) error {
	switch {
	case list:
		fmt.Printf("%-28s %s\n", state.Name, state.Shows)
	case folder == "":
		fmt.Printf("%s: %s\n\n%s\n\n", state.Name, state.Shows, state.Draw())
	default:
		if err := os.MkdirAll(folder, 0o750); err != nil {
			return err
		}
		path := filepath.Join(folder, strings.ReplaceAll(state.Name, "/", "-")+".ansi")
		return os.WriteFile(path, []byte(state.Draw()+"\n"), 0o600)
	}
	return nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
