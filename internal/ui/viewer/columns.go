package viewer

import (
	"slices"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

type timeStyle int

const (
	clock timeStyle = iota
	relative
	full
	timeStyles
)

// These columns are always there, whatever the log calls them.
const (
	timeColumn = iota
	levelColumn
	messageColumn
	otherColumns
)

const (
	levelWidth     = 5
	leastMessage   = 26
	widestColumn   = 22
	widestByValues = 20
)

var fixedColumns = []string{"time", "level", "message"}

// allColumns starts with the fixed ones. A column of the log can have the same name.
func (m *Model) allColumns() []string {
	return append(slices.Clone(fixedColumns), m.tabs.Open().Columns...)
}

func (m *Model) timeWidth() int { return [...]int{clock: 12, relative: 10, full: 23}[m.times] }

// label shortens http.status to status, if that is clear on its own and no other
// field ends the same way.
func (m *Model) label(name string) string {
	last := func(name string) string { return name[strings.LastIndex(name, ".")+1:] }
	short := last(name)
	if slices.Contains([]string{"id", "name", "kind", "type", "key", "message", "code"}, short) {
		return name
	}
	for _, f := range m.tabs.Summary().Fields {
		if f.Name != name && last(f.Name) == short {
			return name
		}
	}
	return short
}

func (m *Model) columnWidth(at int) int {
	switch at {
	case timeColumn:
		return m.timeWidth()
	case levelColumn:
		return levelWidth
	case messageColumn:
		return leastMessage
	}
	name := m.allColumns()[at]
	const arrow = 2
	return min(widestColumn, max(min(widestByValues, m.tabs.Longest(name)), len(m.label(name))+arrow))
}

// visible gives the columns that fit, by their place in allColumns. The time and
// level stay, the rest scrolls sideways. hidden counts the ones off to the right.
func (m *Model) visible() (columns []int, hidden int) {
	if columns, hidden = m.fitting(m.layout().TableWidth); hidden > 0 {
		columns, hidden = m.fitting(m.layout().TableWidth - components.MoreWidth)
	}
	return columns, hidden
}

func (m *Model) fitting(width int) (columns []int, hidden int) {
	first := min(messageColumn+m.place().first, len(m.allColumns())-1)
	const mark = 2
	left := width - mark - m.timeWidth() - components.ColumnGap - levelWidth - components.ColumnGap - m.columnWidth(first)
	kept := map[int]bool{}
	for _, at := range m.important() {
		if need := m.columnWidth(at) + components.ColumnGap; at > first && need <= left {
			kept[at] = true
			left -= need
		}
	}
	columns = []int{timeColumn, levelColumn, first}
	for at := first + 1; at < len(m.allColumns()); at++ {
		need := m.columnWidth(at) + components.ColumnGap
		switch {
		case kept[at]:
			columns = append(columns, at)
		case need <= left:
			left -= need
			columns = append(columns, at)
		default:
			hidden++
		}
	}
	return columns, hidden
}

// important columns always get a place: the sorted one and the filtered ones.
func (m *Model) important() []int {
	q := m.tabs.Open().Query
	var names []string
	for _, f := range q.Filters {
		names = append(names, f.Field)
	}
	var sorted, filtered []int
	for i, name := range m.tabs.Open().Columns {
		switch {
		case name == q.Sort:
			sorted = append(sorted, i+otherColumns)
		case slices.Contains(names, name):
			filtered = append(filtered, i+otherColumns)
		}
	}
	return append(sorted, filtered...)
}

// pickedColumn is its place in allColumns. That can change, and the column can go
// away.
func (m *Model) pickedColumn() int {
	at := m.place()
	if at.column == "" {
		return at.fixed
	}
	if place := slices.Index(m.tabs.Open().Columns, at.column); place >= 0 {
		return place + otherColumns
	}
	return timeColumn
}

// pickColumn scrolls sideways until the picked column is in sight.
func (m *Model) pickColumn(by int) {
	at := m.place()
	picked := max(0, min(len(m.allColumns())-1, m.pickedColumn()+by))
	if at.column, at.fixed = "", picked; picked >= otherColumns {
		at.column = m.allColumns()[picked]
	}
	if picked < messageColumn {
		return
	}
	at.first = min(at.first, picked-messageColumn)
	for at.first < picked-messageColumn {
		if columns, _ := m.visible(); slices.Contains(columns, picked) {
			return
		}
		at.first++
	}
}

func (m *Model) table() components.Table {
	tab, at := m.tabs.Open(), m.place()
	columns, hidden := m.visible()
	t := components.Table{
		Focused: m.focus == onTable, Before: at.first > 0, After: hidden,
		Columns: m.headings(columns, hidden), Empty: m.empty(), BadgeAt: 2,
	}
	if tab.Above > 0 && columns[2] == messageColumn {
		t.Badge = "↑ " + components.Thousands(tab.Above) + " new"
	}
	if tab.Below > 0 {
		t.Under = "↓ " + components.Thousands(tab.Below) + " new"
	}
	cells := m.cellsOf(columns)
	for i := at.offset; i < min(len(tab.Places), at.offset+m.page()); i++ {
		says := m.tabs.Explain(tab.Places[i])
		t.Rows = append(t.Rows, components.Row{
			Cells: cells(m.tabs.Line(tab.Places[i]), says), Tone: toneOf(says.Severity), Alert: says.Severity >= schema.Warn,
			Selected: i == tab.Selected, Glow: m.motion.glow(tab.Places[i], m.now),
		})
	}
	return t
}

func (m *Model) headings(columns []int, hidden int) []components.Column {
	q, all := m.tabs.Open().Query, m.allColumns()
	left := m.layout().TableWidth - 2 - components.ColumnGap*(len(columns)-1)
	if hidden > 0 {
		left -= components.MoreWidth
	}
	var headings []components.Column
	message, picked := -1, m.pickedColumn()
	for i, at := range columns {
		c := components.Column{Label: m.label(all[at]), Width: m.columnWidth(at), Picked: at == picked}
		if at < otherColumns {
			c.Label = fixedColumns[at]
		} else {
			c.Right = m.fieldNamed(all[at]).Type == schema.Number
		}
		c.Sorted = sortedBy(q, all[at])
		if at == levelColumn && c.Sorted != components.NotSorted {
			c.Label = "lvl" // leaves room for the arrow
		}
		if at == messageColumn {
			message = i
		} else {
			c.Width = max(0, min(left, c.Width))
			left -= c.Width
		}
		headings = append(headings, c)
	}
	if message >= 0 {
		headings[message].Width = max(0, left)
	}
	return headings
}

func sortedBy(q query.Query, name string) components.Sorted {
	switch {
	case q.Sort == "" && name == "time":
		return components.Descending
	case q.Sort != name || q.Sort == "":
		return components.NotSorted
	case q.Ascending:
		return components.Ascending
	}
	return components.Descending
}

func (m *Model) empty() string {
	tab := m.tabs.Open()
	switch {
	case len(tab.Places) > 0:
		return ""
	case m.tabs.Total() == 0 && m.ended:
		return "This log has no lines"
	case m.tabs.Total() == 0:
		return "Waiting for the first line"
	}
	pills := m.pills()
	counts := make([]int, len(pills))
	copy(counts, m.without)
	return components.WayOut{Pills: pills, Lines: counts, Selected: m.place().remove, Focused: m.focus == onTable}.View()
}

// cellsOf looks up what is the same for every line only once.
func (m *Model) cellsOf(columns []int) func(query.Line, schema.Explained) []components.Cell {
	all, find := m.allColumns(), m.wordToFind()
	types := map[string]schema.Type{}
	for _, f := range m.tabs.Summary().Fields {
		types[f.Name] = f.Type
	}
	return func(line query.Line, says schema.Explained) []components.Cell {
		var cells []components.Cell
		for _, at := range columns {
			switch at {
			case timeColumn:
				cells = append(cells, m.timeCell(says.Time))
			case levelColumn:
				cells = append(cells, levelCell(says))
			case messageColumn:
				cells = append(cells, components.Cell{Text: says.Message, Tone: messageTone(says.Severity), Lit: true, Find: find})
			default:
				cells = append(cells, valueCell(line.Record.Fields[all[at]], types[all[at]]))
			}
		}
		return cells
	}
}

func (m *Model) wordToFind() string {
	for _, f := range m.tabs.Open().Query.Filters {
		if f.Field == "" && f.Op == query.Has || f.Field == "message" && f.Op == query.Contains {
			return f.Value
		}
	}
	return ""
}

func (m *Model) timeCell(at time.Time) components.Cell {
	if at.IsZero() {
		return absent
	}
	local := at.In(m.now.Location())
	switch m.times {
	case relative:
		return components.Cell{Text: ago(m.now.Sub(at))}
	case full:
		return components.Cell{Text: local.Format("2006-01-02 15:04:05.000")}
	default:
		return components.Cell{Text: local.Format(time.TimeOnly), Weak: local.Format(".000"), Tone: components.Plain}
	}
}

var absent = components.Cell{Text: "·", Tone: components.Absent}

func levelCell(says schema.Explained) components.Cell {
	if says.Severity == schema.Unknown {
		return absent
	}
	return components.Cell{Text: says.Severity.String(), Tone: toneOf(says.Severity), Bold: says.Severity >= schema.Error}
}

func messageTone(severity schema.Severity) components.Tone {
	switch severity {
	case schema.Error, schema.Fatal:
		return components.Danger
	case schema.Info, schema.Warn:
		return components.Plain
	default:
		return components.Quiet
	}
}

func valueCell(value any, t schema.Type) components.Cell {
	if value == nil {
		return absent
	}
	cell := components.Cell{Text: query.Show(value)}
	if t == schema.Number {
		cell.Tone = components.Plain
	}
	return cell
}

func levelTone(level string) components.Tone { return toneOf(schema.ParseSeverity(level)) }
