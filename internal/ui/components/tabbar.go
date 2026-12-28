package components

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// TabBar shows the tabs, and what is new in the ones that are not open.
type TabBar struct {
	Width    int
	Tabs     []Tab
	Active   int
	Renaming bool // the name of the active tab is being typed
}

type Tab struct {
	Name   string
	Unread int
	Alert  bool    // something that is unread is bad
	Glow   float64 // from 1, something just arrived, to 0
}

func (t TabBar) View() string {
	labels := t.labels()
	from := 0
	for _, label := range labels[:t.Active] {
		from += ansi.StringWidth(label) + tabGap
	}
	width := ansi.StringWidth(labels[t.Active])
	colors := tokens.FocusGradient(width)
	var line strings.Builder
	for x := range t.Width {
		if x >= from && x < from+width {
			line.WriteString(colored(tokens.RuleOn, colors[x-from]))
		} else {
			line.WriteString(colored(tokens.Rule, tokens.Line))
		}
	}
	return cut(strings.Join(labels, strings.Repeat(" ", tabGap)), t.Width) + "\n" + line.String()
}

// At gives the tab at this place, or -1.
func (t TabBar) At(x int) int {
	from := 0
	for i, label := range t.labels() {
		width := ansi.StringWidth(label)
		if x >= from && x < from+width {
			return i
		}
		from += width + tabGap
	}
	return -1
}

const tabGap = 2

// labels makes the names shorter until all tabs fit.
func (t TabBar) labels() []string {
	const longest, shortest = 26, 4
	for limit := longest; ; limit -= 2 {
		var labels []string
		width := -tabGap
		for i := range t.Tabs {
			label := t.label(i, limit)
			labels = append(labels, label)
			width += ansi.StringWidth(label) + tabGap
		}
		if width <= t.Width || limit <= shortest {
			return labels
		}
	}
}

func (t TabBar) label(i, limit int) string {
	tab, active := t.Tabs[i], i == t.Active
	tab.Name = OneLine(tab.Name)
	name := paint(cut(tab.Name, limit), look{text: tokens.Muted})
	switch {
	case active && t.Renaming:
		name = colored(tab.Name+tokens.Caret, tokens.Focus)
	case active:
		name = paint(cut(tab.Name, limit), look{text: tokens.Bright, bold: true})
	}
	label := " " + colored(strconv.Itoa(i+1), tokens.Faint) + " " + name
	if tab.Unread > 0 && !active {
		dot := tokens.AccentSoft
		if tab.Alert {
			dot = tokens.Danger
		}
		count := strconv.Itoa(tab.Unread)
		if tab.Unread > 99 {
			count = "99+"
		}
		label += colored(" "+tokens.Dot+" ", tokens.Mix(dot, tokens.Bright, tab.Glow)) + colored(count, dot)
	}
	return label + " "
}

func tabBarPreviews() []Preview {
	tabs := []Tab{{Name: "Everything"}, {Name: "Errors", Unread: 4, Alert: true}, {Name: "Slow checkout", Unread: 120}}
	many := append(tabs, tabs...)
	return []Preview{
		{"tabs/normal", "The open tab, and what is new in the others", TabBar{Width: wide, Tabs: tabs}.View},
		{"tabs/renaming", "Typing a new name", TabBar{Width: wide, Tabs: tabs, Renaming: true}.View},
		{"tabs/small", "Names get shorter to fit", TabBar{Width: narrow, Tabs: many, Active: 2}.View},
	}
}
