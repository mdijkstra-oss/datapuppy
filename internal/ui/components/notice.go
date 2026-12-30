package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

func centered(text string, width, height int) []string {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = cut(lines[i], width)
	}
	return strings.Split(lipgloss.Place(width, max(1, height), lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n")), "\n")
}

// Notice fills a screen with one short message.
func Notice(text string, width, height int) string {
	return strings.Join(centered(colored(text, tokens.Muted), width, height), "\n")
}

// WayOut says that filters match nothing, and what removing each one brings back.
type WayOut struct {
	Pills    []Pill
	Lines    []int // for each pill, how many lines come back
	Selected int
	Focused  bool
}

// At gives the pill on this line of the view, or -1.
func (w WayOut) At(line int) int {
	const above = 3 // the title, a blank line and the heading
	return within(line-above, 0, len(w.Pills))
}

func (w WayOut) View() string {
	const heading, countWidth = "Without this one", 13
	title := colored("Nothing matches these filters", tokens.Text)
	if len(w.Pills) == 0 {
		return title
	}
	wide := len(heading)
	for _, pill := range w.Pills {
		wide = max(wide, ansi.StringWidth(pill.View()))
	}
	rows := []string{"  " + colored(fit(heading, wide)+"   "+fitRight("you'd see", countWidth), tokens.Faint)}
	for i, pill := range w.Pills {
		mark, count, text := "  ", look{text: tokens.Muted}, "still nothing"
		selected := i == w.Selected && w.Focused
		if w.Lines[i] > 0 {
			text = Plural(w.Lines[i], "event", "events")
		} else if !selected {
			count.text = tokens.Faint
		}
		if selected {
			mark, count = colored(tokens.Cursor+" ", tokens.Focus), look{text: tokens.Bright, bold: true}
		}
		rows = append(rows, mark+fit(pill.View(), wide)+"   "+paint(fitRight(text, countWidth), count))
	}
	return lipgloss.JoinVertical(lipgloss.Center, title, "", strings.Join(rows, "\n"))
}

func noticePreviews() []Preview {
	return []Preview{
		{"notice/too-small", "The window is too small", func() string { return Notice("A little more room, please", narrow, 5) }},
	}
}
