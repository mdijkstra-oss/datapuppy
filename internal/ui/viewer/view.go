package viewer

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"structured-logs-tui/internal/query"
	"structured-logs-tui/internal/ui/components"
	"structured-logs-tui/internal/ui/tokens"
)

// Rows from the top: blank, header, blank, tabs, tab line, filters, chart, axis,
// blank, column names, lines, blank, keys.
const (
	margin   = 2
	tabsY    = 3
	filtersY = 5

	narrowest, lowest = 64, 18
	lowestWithChart   = 24
	appName           = "◆ structured logs"
)

func (m *Model) inner() int { return max(1, m.width-2*margin) }

func (m *Model) chartHeight() int {
	const height = 3
	if m.height < lowestWithChart {
		return 0
	}
	return height
}

func (m *Model) chartY() int {
	bar, _, _ := m.filterBar().View()
	return filtersY + strings.Count(bar, "\n") + 1
}

func (m *Model) tableY() int {
	if m.chartHeight() == 0 {
		return m.chartY()
	}
	return m.chartY() + m.chartHeight() + 2
}

// page is how many lines fit.
func (m *Model) page() int { return max(1, m.height-m.tableY()-3) }

func (m *Model) detailWidth() int {
	const enoughForBoth, widest = 100, 64
	switch {
	case !m.details || len(m.tabs.Open().Places) == 0:
		return 0
	case m.inner() < enoughForBoth:
		return m.inner()
	}
	return min(widest, m.inner()*2/5)
}

func (m *Model) tableWidth() int {
	if m.detailWidth() == 0 {
		return m.inner()
	}
	return max(0, m.inner()-m.detailWidth()-1)
}

func (m *Model) dropdownHeight() int {
	if m.focus != onFilters || m.typing.closed || m.typing.pill >= 0 {
		return 0
	}
	return m.typing.dropdown.Height()
}

func (m *Model) View() tea.View {
	v := tea.View{
		AltScreen: true, MouseMode: tea.MouseModeCellMotion, WindowTitle: m.name,
		BackgroundColor: tokens.Background, ForegroundColor: tokens.Text,
	}
	if m.width == 0 {
		return v
	}
	if m.width < narrowest || m.height < lowest {
		v.SetContent(components.Notice("A little more room, please", m.width, m.height))
		return v
	}
	bar, cursorX, cursorY := m.filterBar().View()
	screen := components.Screen{Width: m.width, Height: m.height, Margin: margin, Bottom: m.keys().View(), Middle: m.overlay()}
	screen.Parts = append(screen.Parts, "", m.header().View(), "", m.tabBar().View(), bar)
	if m.chartHeight() > 0 {
		screen.Parts = append(screen.Parts, m.chart().View(), "")
	}
	screen.Parts = append(screen.Parts, m.body())

	if m.focus == onFilters && m.typing.pill < 0 {
		x, y := margin+cursorX, filtersY+cursorY
		v.Cursor = tea.NewCursor(x, y)
		v.Cursor.Color, v.Cursor.Shape = tokens.Focus, tea.CursorBar
		const border = 3
		screen.Floating = m.typing.dropdown.View(m.motion.openLines())
		screen.FloatingX, screen.FloatingY = x-len([]rune(m.typed().Rest))-border, y+1
	}
	v.SetContent(screen.View())
	return v
}

func (m *Model) header() components.Header {
	h := components.Header{Width: m.inner(), App: appName, Log: m.name, Beat: m.motion.beat(m.now)}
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
	return h
}

func (m *Model) tabBar() components.TabBar {
	bar := components.TabBar{Width: m.inner(), Active: m.tabs.OpenAt(), Renaming: m.focus == onName}
	for i, tab := range m.tabs.All() {
		name := tab.Title()
		if i == bar.Active && bar.Renaming {
			name = m.newName
		}
		bar.Tabs = append(bar.Tabs, components.Tab{
			Name: name, Unread: tab.Unread, Alert: tab.Bad, Glow: fading(m.motion.lit[tab], m.now, tokens.Light),
		})
	}
	return bar
}

func (m *Model) filterBar() components.FilterBar {
	bar := components.FilterBar{
		Width: m.inner(), Focused: m.focus == onFilters, Pills: m.pills(), Draft: m.draft(),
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
	keys := components.Keys{Width: m.inner(), Keys: m.hints()}
	if fading(m.motion.messageAt, m.now, tokens.Message) > 0 {
		keys.Message = m.motion.message
	}
	return keys
}

func (m *Model) chart() components.Chart {
	c := components.Chart{Height: m.chartHeight(), Bars: make([]components.Bar, m.inner())}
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

func (m *Model) body() string {
	const usefulTable = 40
	height := m.page() + 1
	table := ""
	if m.tableWidth() > usefulTable {
		table = m.table(height).View()
	}
	if m.detailWidth() == 0 {
		return table
	}
	return components.Beside(table, m.detailPanel(height).View(), m.tableWidth(), height)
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
