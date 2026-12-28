// Package screens has whole screens. They put components in their place and decide
// how much room each gets. Like components, they get plain data.
package screens

import (
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

// Log shows a log. It decides where its parts go and how large they
// are, so their sizes don't have to be filled in.
type Log struct {
	Width, Height int

	Header  components.Header
	Tabs    components.TabBar
	Filters components.FilterBar
	Chart   components.Chart
	Table   components.Table
	Details *components.Details // nil if nothing is open
	Keys    components.Keys

	Dropdown      *components.Dropdown // below what is being typed
	DropdownLines int                  // how far it has grown open

	// At most one of these is in front of everything.
	Picker *components.Picker
	Help   *components.Help
}

// From the top: blank, header, blank, tabs, tab line, filters, chart, axis, blank,
// column names, rows, blank, keys.
const (
	screenMargin = 2
	tabsY        = 3
	filtersY     = 5

	narrowestScreen, lowestScreen = 64, 18
	lowestWithChart               = 24
	narrowestTable                = 40
)

// Layout is how much room the parts of a Log get.
type Layout struct {
	TooSmall     bool // there is only room for a short message
	Width        int
	ChartHeight  int // 0 if there is no room for a chart
	TableWidth   int
	Rows         int // of the table
	DetailsWidth int
	HidesTable   bool // the details take all the room

	chartY, tableY int
}

// LayoutOf needs the filters, because they can take several lines.
func LayoutOf(width, height int, filters components.FilterBar, hasDetails bool) Layout {
	const chartHeight, enoughForBoth, widestDetails = 3, 100, 64
	l := Layout{TooSmall: width < narrowestScreen || height < lowestScreen, Width: max(1, width-2*screenMargin)}
	filters.Width = l.Width
	bar, _, _ := filters.View()
	l.chartY = filtersY + strings.Count(bar, "\n") + 1
	l.tableY = l.chartY
	if height >= lowestWithChart {
		l.ChartHeight = chartHeight
		l.tableY += chartHeight + 2
	}
	l.Rows = max(1, height-l.tableY-3)

	l.TableWidth = l.Width
	switch {
	case !hasDetails:
	case l.Width < enoughForBoth:
		l.DetailsWidth, l.TableWidth = l.Width, 0
	default:
		l.DetailsWidth = min(widestDetails, l.Width*2/5)
		l.TableWidth = l.Width - l.DetailsWidth - 1
	}
	l.HidesTable = l.TableWidth <= narrowestTable
	return l
}

// sized gives every part the room that it gets.
func (s Log) sized() (Log, Layout) {
	l := LayoutOf(s.Width, s.Height, s.Filters, s.Details != nil)
	s.Header.Width, s.Tabs.Width, s.Filters.Width, s.Keys.Width = l.Width, l.Width, l.Width, l.Width
	s.Chart.Height = l.ChartHeight
	s.Table.Width, s.Table.Height = l.TableWidth, l.Rows+1
	if s.Details != nil {
		details := *s.Details
		details.Width, details.Height = l.DetailsWidth, l.Rows+1
		s.Details = &details
	}
	return s, l
}

func (s Log) View() string {
	s, l := s.sized()
	if l.TooSmall {
		return components.Notice("A little more room, please", s.Width, s.Height)
	}
	bar, _, _ := s.Filters.View()
	parts := []string{"", s.Header.View(), "", s.Tabs.View(), bar}
	if l.ChartHeight > 0 {
		parts = append(parts, s.Chart.View(), "")
	}
	parts = append(parts, s.body(l))

	lines := strings.Split(strings.Join(parts, "\n"), "\n")
	for len(lines) < s.Height-2 {
		lines = append(lines, "")
	}
	foot := ""
	if !l.HidesTable {
		foot = s.Table.Foot()
	}
	lines = append(lines[:s.Height-2], foot, s.Keys.View())
	for i := range lines {
		lines[i] = strings.Repeat(" ", screenMargin) + lines[i]
	}
	layers := append([]components.Layer{{View: strings.Join(lines, "\n")}}, s.inFront(l)...)
	return components.Layers(layers...)
}

func (s Log) body(l Layout) string {
	table := ""
	if !l.HidesTable {
		table = s.Table.View()
	}
	if s.Details == nil {
		return table
	}
	return components.Beside(table, s.Details.View(), l.TableWidth, l.Rows+1)
}

func (s Log) inFront(l Layout) []components.Layer {
	var layers []components.Layer
	if x, y, ok := s.Cursor(); ok && s.Dropdown != nil && s.DropdownLines > 0 {
		const border = 3
		x -= components.Width(s.Filters.Draft.Text) + border
		x = max(screenMargin, min(x, s.Width-screenMargin-components.DropdownWidth))
		layers = append(layers, components.Layer{View: s.Dropdown.View(s.DropdownLines), X: x, Y: y + 1})
	}
	middle := ""
	switch {
	case s.Help != nil:
		help := *s.Help
		help.Width = min(62, l.Width)
		middle = help.View()
	case s.Picker != nil:
		const widest, highest, around = 66, 16, 10
		picker := *s.Picker
		picker.Width, picker.Height = min(widest, l.Width), max(3, min(highest, s.Height-around))
		middle = picker.View()
	}
	if middle != "" {
		layers = append(layers, components.InMiddle(middle, s.Width, s.Height))
	}
	return layers
}

// Cursor is where the next letter goes, and false if nothing is being typed.
func (s Log) Cursor() (x, y int, ok bool) {
	s, l := s.sized()
	if l.TooSmall || s.Filters.Draft == nil {
		return 0, 0, false
	}
	_, x, y = s.Filters.View()
	return screenMargin + x, filtersY + y, true
}

// Spot is a place on the screen that can be clicked.
type Spot int

const (
	Nowhere Spot = iota
	OnTab
	OnFilters
	OnRow
)

// At also gives which tab, or which of the visible rows.
func (s Log) At(x, y int) (spot Spot, index int) {
	s, l := s.sized()
	x -= screenMargin
	firstRow := l.tableY + 1
	switch {
	case l.TooSmall:
	case y == tabsY:
		if tab := s.Tabs.At(x); tab >= 0 {
			return OnTab, tab
		}
	case y >= filtersY && y < l.chartY:
		return OnFilters, 0
	case y >= firstRow && y < firstRow+len(s.Table.Rows) && x < l.TableWidth && !l.HidesTable:
		return OnRow, y - firstRow
	}
	return Nowhere, 0
}

// sampleLog has as many bars and as wide columns as fit in the window.
func sampleLog(width int, details *components.Details) Log {
	l := LayoutOf(width, lowestWithChart, components.FilterBar{}, details != nil)
	bars := make([]components.Bar, l.Width)
	for i := range bars {
		bars[i] = components.Bar{Total: 2 + i*7%5}
		if i > 40 && i < 50 {
			bars[i] = components.Bar{Total: 14 + i%5, Bad: 6 + i%4}
		}
	}
	columns := components.SampleColumns()
	const message = 2
	others := 2
	for i, column := range columns {
		if i != message {
			others += column.Width + components.ColumnGap
		}
	}
	columns[message].Width = max(0, l.TableWidth-others)
	return Log{
		Width: width, Height: 28, Details: details,
		Header:  components.Header{App: "◆ datapuppy", Log: "api-server.jsonl"},
		Tabs:    components.TabBar{Tabs: []components.Tab{{Name: "Everything"}, {Name: "Errors", Unread: 4, Alert: true}}},
		Filters: components.FilterBar{Matches: 2948, Total: 2948},
		Chart:   components.Chart{Bars: bars, Axis: []string{"14:00", "14:30", "15:00", "15:30", "16:00", "16:30"}},
		Table:   components.Table{Focused: true, Columns: columns, Rows: components.SampleRows()},
		Keys:    components.Keys{Keys: components.SampleKeys},
	}
}

func logPreviews() []components.Preview {
	const large, wide, small, narrow = 150, 110, 80, 60
	screen := func(name, shows string, s Log, change func(*Log)) components.Preview {
		change(&s)
		return components.Preview{Name: "screen/" + name, Shows: shows, Draw: s.View}
	}
	details := &components.Details{Title: "event", Focused: true, Text: "slow query", Kind: "warn", Tone: components.Warning, Note: "Sun 27 Dec 16:59:43.974",
		Fields: []components.Detail{{Name: "service", Value: "search", On: true}, {Name: "status", Value: "200", On: true}}}
	return []components.Preview{
		screen("list", "Following a log", sampleLog(wide, nil), func(*Log) {}),
		screen("new-above", "Lines arrived above the ones in sight", sampleLog(wide, nil), func(s *Log) { s.Table.Badge, s.Table.BadgeAt = "↑ 4 new", 2 }),
		screen("new-below", "With the oldest first, lines arrive below", sampleLog(wide, nil), func(s *Log) {
			s.Table.Under, s.Table.BadgeAt, s.Table.Columns[0].Sorted = "↓ 4 new", 2, components.Ascending
		}),
		screen("typing", "A dropdown below the filter that is being typed", sampleLog(wide, nil), func(s *Log) {
			s.Table.Focused, s.Filters.Focused = false, true
			s.Filters.Pills = components.SamplePills()[:1]
			s.Filters.Draft = &components.Draft{At: 1, Name: "service =", Text: "ch", Ghost: "eckout"}
			s.Dropdown = &components.Dropdown{Typed: "ch", Note: "378 matches", Options: []components.Option{{Label: "checkout", Lines: 503}, {Label: "search", Lines: 683}}}
			s.DropdownLines = s.Dropdown.Height()
		}),
		screen("event", "An open event next to the table", sampleLog(large, details), func(s *Log) { s.Table.Focused = false }),
		screen("small-event", "An open event takes all the room in a small window", sampleLog(small, details), func(*Log) {}),
		screen("small-pills", "Filters over two lines leave less room for the table", sampleLog(small, nil), func(s *Log) { s.Filters.Pills = components.SamplePills() }),
		screen("low", "A low window has no chart", sampleLog(wide, nil), func(s *Log) { s.Height = 20 }),
		screen("columns", "Choosing columns, in front of the rest", sampleLog(wide, nil), func(s *Log) {
			s.Picker = &components.Picker{Title: "columns", Hint: "type to find a field", Items: []components.Item{{Name: "service", Example: "search", Kind: "text", On: true}, {Name: "region", Example: "eu-west", Kind: "text"}}}
		}),
		screen("keys", "All keys, in front of the rest", sampleLog(wide, nil), func(s *Log) { s.Help = &components.Help{Keys: components.SampleKeys} }),
		screen("too-small", "A window without enough room", sampleLog(narrow, nil), func(s *Log) { s.Height = 12 }),
	}
}

// Previews gives the previews of all screens.
func Previews() []components.Preview { return logPreviews() }
