package viewer

import (
	"slices"
	"strings"

	"structured-logs-tui/internal/ui/components"
)

// picker is the list of columns to choose from.
type picker struct {
	order    []string // the shown ones first, as they were when it opened
	typed    string
	selected int
}

func (m *Model) openPicker() {
	m.focus = onColumns
	m.picker = picker{order: slices.Clone(m.tabs.Open().Columns)}
	names := m.tabs.Summary().Names
	for _, f := range m.tabs.Summary().Fields {
		isRole := f.Name == names.Time || f.Name == names.Level || f.Name == names.Message
		if !isRole && !slices.Contains(m.picker.order, f.Name) {
			m.picker.order = append(m.picker.order, f.Name)
		}
	}
}

func (p picker) names() []string {
	var names []string
	for _, name := range p.order {
		if strings.Contains(strings.ToLower(name), strings.ToLower(p.typed)) {
			names = append(names, name)
		}
	}
	return names
}

func (m *Model) pickerKey(name, text string) {
	p := &m.picker
	names := p.names()
	switch name {
	case "enter":
		m.focus = onTable
	case "esc":
		if p.typed == "" {
			m.focus = onTable
		}
		p.typed, p.selected = "", 0
	case "up":
		p.selected = max(0, p.selected-1)
	case "down":
		p.selected = max(0, min(len(names)-1, p.selected+1))
	case "space":
		if p.selected < len(names) {
			m.toggleColumn(names[p.selected])
		}
	case "backspace":
		p.typed, p.selected = withoutLast(p.typed), 0
	default:
		p.typed, p.selected = p.typed+text, 0
	}
}

func (m *Model) toggleColumn(name string) {
	m.keepingPlace(func() { m.tabs.ToggleColumn(name) })
	m.place().first = 0
	m.place().column = min(m.place().column, len(m.allColumns())-1)
}

func (m *Model) overlay() string {
	switch m.focus {
	case onHelp:
		return components.Help{Width: 62, Keys: allKeys}.View()
	case onColumns:
		const widest, most, around = 66, 16, 10
		var items []components.Item
		for _, name := range m.picker.names() {
			f := m.fieldNamed(name)
			item := components.Item{Name: name, Kind: string(f.Type), On: slices.Contains(m.tabs.Open().Columns, name)}
			if len(f.Top) > 0 {
				item.Example = f.Top[0].Text
			}
			items = append(items, item)
		}
		return components.Picker{
			Width: min(widest, m.inner()), Height: max(3, min(most, m.height-around)), Title: "columns", Hint: "type to find a field",
			Typed: m.picker.typed, Items: items, Selected: m.picker.selected, Nothing: "no field like that",
		}.View()
	default:
		return ""
	}
}

// brush is the time range that is being selected on the chart.
type brush struct {
	from, to int
	anchored bool
}

func (m *Model) startBrush() {
	if len(m.parts) == 0 || m.chartHeight() == 0 {
		return
	}
	last := len(m.parts) - 1
	m.focus, m.brush = onChart, brush{from: last, to: last}
}

func (m *Model) chartKey(name string) {
	const far = 10
	steps := map[string]int{
		"left": -1, "right": 1, "shift+left": -1, "shift+right": 1,
		"ctrl+left": -far, "alt+left": -far, "pgup": -far, "ctrl+right": far, "alt+right": far, "pgdown": far,
		"home": -len(m.parts), "end": len(m.parts),
	}
	switch name {
	case "space":
		m.brush.anchored = !m.brush.anchored
		m.brush.from = m.brush.to
	case "enter":
		if len(m.parts) > 0 {
			first, last := m.brush.ends()
			m.flash(m.tabs.Zoom(m.parts[first].From, m.parts[last].To))
			m.changed()
		}
		m.focus = onTable
	case "esc", "h", "q":
		m.focus = onTable
	default:
		m.brush.anchored = m.brush.anchored || strings.HasPrefix(name, "shift+")
		m.brush.to = max(0, min(len(m.parts)-1, m.brush.to+steps[name]))
		if !m.brush.anchored {
			m.brush.from = m.brush.to
		}
	}
}

func (b brush) ends() (first, last int) { return min(b.from, b.to), max(b.from, b.to) }
