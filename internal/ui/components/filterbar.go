package components

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// FilterBar shows the filters, the one being typed, and how many lines match.
type FilterBar struct {
	Width   int
	Focused bool
	Pills   []Pill
	Draft   *Draft // nil if nothing is being typed
	Matches int
	Total   int
}

// Draft is a filter that is being typed.
type Draft struct {
	At    int // the place it gets between the pills
	Not   bool
	Name  string // what is settled, such as "age ≥"
	Text  string
	Ghost string // what the highlighted suggestion adds
}

// View wraps the pills over as many lines as they need. The cursor is where the
// next letter goes, counted from the corner of the bar.
func (f FilterBar) View() (view string, cursorX, cursorY int) {
	w := f.wrapped()
	for i := range w.lines {
		w.lines[i] = cut(w.lines[i], w.room)
	}
	w.lines[0] = apart(w.lines[0], f.counts(), f.Width-2)
	return panel{width: f.Width, focused: f.Focused}.view(w.lines), min(w.cursorX, w.room) + 1, w.cursorY + 1
}

// At gives the pill at this place, or -1.
func (f FilterBar) At(x, y int) int {
	const border = 1
	return slices.IndexFunc(f.wrapped().pills, func(p span) bool {
		return y-border == p.line && x-border >= p.from && x-border < p.to
	})
}

func (f FilterBar) counts() string {
	return colored(Thousands(f.Matches), tokens.Bright) + colored(" of "+Thousands(f.Total)+" ", tokens.Muted)
}

func (f FilterBar) wrapped() wrapper {
	w := wrapper{room: f.Width - 2 - ansi.StringWidth(f.counts()) - 2}
	prompt := tokens.Faint
	if f.Focused {
		prompt = tokens.Focus
	}
	w.lines = []string{" " + colored(tokens.Prompt, prompt) + " "}

	for i, pill := range f.Pills {
		if f.Draft != nil && f.Draft.At == i {
			w.putDraft(*f.Draft)
		}
		w.putPill(pill.View())
		w.add(" ")
	}
	switch {
	case f.Draft != nil && f.Draft.At >= len(f.Pills):
		w.putDraft(*f.Draft)
	case f.Draft == nil && !f.Focused && len(f.Pills) == 0:
		w.put(colored("Press ", tokens.Faint) + colored("/", tokens.Text) + colored(" to filter", tokens.Faint))
	}
	return w
}

type wrapper struct {
	room             int
	lines            []string
	pills            []span
	cursorX, cursorY int
}

func (w *wrapper) add(text string) { w.lines[len(w.lines)-1] += text }

func (w *wrapper) put(text string) {
	const indent = 3
	used := ansi.StringWidth(w.lines[len(w.lines)-1])
	if used > indent && used+ansi.StringWidth(text) > w.room {
		w.lines = append(w.lines, strings.Repeat(" ", indent))
	}
	w.add(text)
}

// span is where something is on a line, up to but not including to.
type span struct{ line, from, to int }

func (w *wrapper) putPill(pill string) {
	w.put(pill)
	line := len(w.lines) - 1
	to := ansi.StringWidth(w.lines[line])
	w.pills = append(w.pills, span{line, to - ansi.StringWidth(pill), min(to, w.room)})
}

func (w *wrapper) putDraft(d Draft) {
	var text string
	if d.Not {
		text += paint(" not ", look{text: tokens.Danger, ground: tokens.Tag})
	}
	if d.Name != "" {
		text += paint(" "+d.Name+" ", look{text: tokens.Text, ground: tokens.Tag}) + " "
	}
	w.put(text + colored(strings.ReplaceAll(d.Text, "\n", tokens.NewLine), tokens.Bright))
	w.cursorY = len(w.lines) - 1
	w.cursorX = ansi.StringWidth(w.lines[w.cursorY])
	w.add(colored(cut(OneLine(d.Ghost), w.room-w.cursorX), tokens.Faint) + " ")
}

func filterBarPreviews() []Preview {
	bar := func(name, shows string, f FilterBar) Preview {
		f.Total = 2948
		return Preview{"filter-bar/" + name, shows, func() string { view, _, _ := f.View(); return view }}
	}
	selected := SamplePills()
	selected[2].Selected = true
	return []Preview{
		bar("empty", "No filters", FilterBar{Width: wide, Matches: 2948}),
		bar("ready", "Focused, nothing typed yet", FilterBar{Width: wide, Focused: true, Matches: 2948,
			Draft: &Draft{Ghost: "Filter by a field like age, or type any word to search"}}),
		bar("typing", "Half a filter, and what the suggestion adds", FilterBar{Width: wide, Focused: true, Matches: 1749,
			Pills: SamplePills()[:1], Draft: &Draft{At: 1, Name: "service =", Text: "ch", Ghost: "eckout"}}),
		bar("excluding", "Typing a filter that leaves lines out", FilterBar{Width: wide, Focused: true, Matches: 2948,
			Draft: &Draft{Not: true, Name: "region =", Text: "eu"}}),
		bar("filled", "Several filters", FilterBar{Width: wide, Matches: 76, Pills: SamplePills()}),
		bar("pill-selected", "Stepping into the filters", FilterBar{Width: wide, Focused: true, Matches: 76, Pills: selected}),
		bar("small", "Filters wrap in a small window", FilterBar{Width: narrow, Matches: 76, Pills: SamplePills()}),
	}
}
