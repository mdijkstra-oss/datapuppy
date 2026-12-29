package viewer

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/screens"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

const appName = "◆ datapuppy"

func (m *Model) layout() screens.Layout {
	hasDetails := m.details && len(m.tabs.Open().Places) > 0
	return screens.LayoutOf(m.width, m.height, m.filterBar(), hasDetails)
}

func (m *Model) hasDropdown() bool {
	return m.focus == onFilters && !m.typing.closed && m.typing.pill < 0 && !m.typing.dropdown.IsEmpty()
}

// View is asked for after every message, also when nothing changed.
func (m *Model) View() tea.View {
	if m.drawn == nil {
		v := m.draw()
		m.drawn = &v
	}
	return *m.drawn
}

func (m *Model) draw() tea.View {
	v := tea.View{
		AltScreen: true, MouseMode: tea.MouseModeCellMotion, WindowTitle: m.name,
	}
	// Only after the terminal said what its own is, or it would answer with ours.
	if m.knowsBackground {
		v.BackgroundColor, v.ForegroundColor = tokens.Background, tokens.Text
	}
	if m.width == 0 {
		return v
	}
	screen := m.screen()
	if x, y, ok := screen.Cursor(); ok {
		v.Cursor = tea.NewCursor(x, y)
		v.Cursor.Color, v.Cursor.Shape = tokens.Focus, tea.CursorBar
	}
	v.SetContent(screen.View())
	return v
}

// screen fills in what there is to show. How it looks is up to the components.
func (m *Model) screen() screens.Log {
	s := screens.Log{Width: m.width, Height: m.height}
	l := m.layout()
	if l.TooSmall {
		return s
	}
	s.Header, s.Tabs, s.Filters, s.Chart, s.Keys = m.header(), m.tabBar(), m.filterBar(), m.chart(), m.keys()
	if !l.HidesTable {
		s.Table = m.table()
	}
	if l.DetailsWidth > 0 {
		details := m.detailPanel()
		s.Details = &details
	}
	if m.hasDropdown() {
		s.Dropdown = &m.typing.dropdown
	}
	switch m.focus {
	case onHelp:
		s.Help = &components.Help{Keys: allKeys}
	case onColumns:
		s.Picker = m.columnPicker()
	default:
	}
	return s
}

func (m *Model) header() components.Header {
	h := components.Header{App: appName, Log: m.name}
	switch {
	case m.failed != nil:
		h.State, h.Note = components.Failed, m.failed.Error()
	case m.tabs.Paused():
		h.State = components.Paused
		if waiting := m.tabs.Waiting(); waiting > 0 {
			h.Note = components.Thousands(waiting) + " waiting"
		}
	case m.ended:
		h.State = components.Ended
	case m.motion.reading(m.now):
		h.State, h.Note = components.Loading, components.Plural(m.tabs.Total(), "event", "events")
	}
	if h.Note == "" && len(m.cantRead) > 0 {
		h.Note = "can't read " + m.cantRead[0]
		if more := len(m.cantRead) - 1; more > 0 {
			h.Note += fmt.Sprintf(" and %d more", more)
		}
	}
	return h
}

func (m *Model) tabBar() components.TabBar {
	bar := components.TabBar{Active: m.tabs.OpenAt(), Renaming: m.focus == onName}
	for i, tab := range m.tabs.All() {
		name := tab.Title()
		if i == bar.Active && bar.Renaming {
			name = m.newName
		}
		bar.Tabs = append(bar.Tabs, components.Tab{
			Name: name, Unread: tab.Unread, Alert: tab.Bad,
		})
	}
	return bar
}

func (m *Model) filterBar() components.FilterBar {
	bar := components.FilterBar{
		Focused: m.focus == onFilters, Pills: m.pills(), Draft: m.draft(),
		Matches: len(m.tabs.Open().Places), Total: m.tabs.Total(),
	}
	for i := range bar.Pills {
		if i == m.motion.pill {
			bar.Pills[i].Flash = fading(m.motion.pillAt, m.now, tokens.Flash)
		}
		bar.Pills[i].Selected = i == m.typing.pill && bar.Focused
	}
	return bar
}

func (m *Model) pills() []components.Pill {
	var pills []components.Pill
	for _, f := range m.tabs.Open().Query.Filters {
		pills = append(pills, pillFor(f))
	}
	return pills
}

func (m *Model) keys() components.Keys {
	keys := components.Keys{Keys: m.hints()}
	if fading(m.motion.messageAt, m.now, tokens.Message) > 0 {
		keys.Message = m.motion.message
	}
	return keys
}

func (m *Model) chart() components.Chart {
	c := components.Chart{Bars: make([]components.Bar, m.layout().Width)}
	if len(m.parts) == 0 {
		return c
	}
	layout := axisLayout(m.parts[len(m.parts)-1].To.Sub(m.parts[0].From))
	for x, part := range m.parts {
		c.Bars[x] = components.Bar{Total: part.Lines, Bad: part.Errors}
		if x%components.AxisStep == 0 {
			c.Axis = append(c.Axis, part.From.Format(layout))
		}
	}
	if m.focus == onChart {
		c.Range = m.selectedRange()
	}
	return c
}

func axisLayout(period time.Duration) string {
	const short, long = 10 * time.Minute, 24 * time.Hour
	switch {
	case period < short:
		return time.TimeOnly
	case period > long:
		return "2 Jan 15:04"
	}
	return "15:04"
}

func (m *Model) selectedRange() *components.Range {
	first, last := m.brush.ends()
	lines, errors := 0, 0
	for _, part := range m.parts[first : last+1] {
		lines, errors = lines+part.Lines, errors+part.Errors
	}
	r := components.Range{
		From: first, To: last, Note: components.Plural(lines, "event", "events"),
		Label: m.parts[first].From.Format(time.TimeOnly) + " – " + m.parts[last].To.Format(time.TimeOnly),
	}
	if errors > 0 {
		r.Bad = components.Plural(errors, "error", "errors")
	}
	return &r
}

func ago(passed time.Duration) string {
	const day = 24 * time.Hour
	switch {
	case passed < 2*time.Second:
		return "just now"
	case passed < time.Minute:
		return fmt.Sprintf("%ds ago", int(passed.Seconds()))
	case passed < time.Hour:
		return fmt.Sprintf("%dm ago", int(passed.Minutes()))
	case passed < day:
		return fmt.Sprintf("%dh %02dm ago", int(passed.Hours()), int(passed.Minutes())%60)
	}
	return fmt.Sprintf("%dd ago", passed/day)
}

func pillFor(f query.Filter) components.Pill {
	p := components.Pill{Name: f.Field + " " + f.Op.Symbol(), Value: f.Value}
	switch f.Op {
	case query.IsNot, query.Lacks, query.HasNot:
		p.Excludes = true
	default:
	}
	switch {
	case f.Field == "" && p.Excludes:
		p.Name = "not"
	case f.Field == "":
		p.Name = "has"
	case f.Field == "level":
		p.Tone = levelTone(f.Value)
	}
	return p
}
