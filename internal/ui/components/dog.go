package components

import (
	"io"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// Dog is as long as the terminal is wide, or stays away if it does not fit.
type Dog struct{ Width int }

const (
	dogEnds     = 16 // the widest back and front together
	shortestDog = dogEnds + 4
)

func (d Dog) View() string {
	if d.Width < shortestDog {
		return ""
	}
	middle := func(part string) string { return strings.Repeat(part, d.Width-dogEnds) }
	return colored(strings.Join([]string{
		"▄     " + middle(" ") + "  ▄██▀█▄",
		"█▄    " + middle(" ") + " ▄▒▒█████▀",
		" █████" + middle("█") + "██▒▒██",
		" ██▀██" + middle("▀") + "██▀██▀",
	}, "\n"), tokens.Dog)
}

// Print writes a part outside the app, without its colours if those are not wanted.
func Print(out io.Writer, view string) error {
	_, err := lipgloss.Fprintln(out, view)
	return err
}

func dogPreviews() []Preview {
	return []Preview{
		{"dog/long", "Above the help of the command", Dog{Width: wide}.View},
		{"dog/shortest", "In the smallest terminal it fits in", Dog{Width: shortestDog}.View},
	}
}
