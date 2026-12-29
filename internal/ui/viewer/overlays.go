package viewer

import (
	"slices"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

// picker is the list of columns to choose from.
type picker struct {
	order    []string // the shown ones first, as they were when it opened
	typed    string
	selected int
}

func (m *Model) openPicker() {
	m.goTo(onColumns)
	m.picker = picker{order: slices.Clone(m.tabs.Open().Columns)}
	for _, f := range m.tabs.Summary().Fields {
		if !query.AlwaysShown(m.tabs.Summary(), f.Name) && !slices.Contains(m.picker.order, f.Name) {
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
	if by, ok := steps(name, len(names)); ok {
		p.selected = max(0, min(len(names)-1, p.selected+by))
		return
	}
	switch name {
	case "enter":
		if p.selected < len(names) {
			m.startTyping()
			m.typing.text = names[p.selected] + " "
			m.suggest()
		}
	case "esc":
		if p.typed == "" {
			m.back()
		}
		p.typed, p.selected = "", 0
	case "ctrl+u":
		p.typed, p.selected = "", 0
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

// steps is how far a key moves in a list of fields.
func steps(key string, all int) (by int, ok bool) {
	const page = 10
	by, ok = map[string]int{"up": -1, "down": 1, "pgup": -page, "pgdown": page, "home": -all, "end": all}[key]
	return by, ok
}

// columnHint is what space does.
func (m *Model) columnHint() string {
	name, _ := m.pickedField()
	if m.focus == onColumns {
		names := m.picker.names()
		if m.picker.selected >= len(names) {
			return "show column"
		}
		name = names[m.picker.selected]
	}
	if slices.Contains(m.tabs.Open().Columns, name) {
		return "hide column"
	}
	return "show column"
}

func (m *Model) toggleColumn(name string) {
	m.keepingPlace(func() { m.tabs.ToggleColumn(name) })
	m.place().first = 0
}

func (m *Model) columnPicker() *components.Picker {
	var items []components.Item
	for _, name := range m.picker.names() {
		f := m.fieldNamed(name)
		item := components.Item{Name: name, Kind: string(f.Type), On: slices.Contains(m.tabs.Open().Columns, name)}
		if len(f.Top) > 0 {
			item.Example = f.Top[0].Text
		}
		items = append(items, item)
	}
	return &components.Picker{
		Title: "columns", Hint: "type to find a field", Typed: m.picker.typed,
		Items: items, Selected: m.picker.selected, Nothing: "no field like that",
	}
}

// brush is the time range that is being selected on the chart.
type brush struct {
	from, to int
	anchored bool
	held     held
}

// held is an arrow that is held down. Most terminals don't say that it is, but then the
// same key comes in very quickly.
type held struct {
	key         string
	since, last time.Time
}

// steps is how far this press goes: one step at first, and more the longer it is held.
func (h *held) steps(key string, now time.Time) int {
	const (
		quickly = 150 * time.Millisecond // faster than someone can press it again and again
		slow    = 500 * time.Millisecond // one step at a time, to be precise
		faster  = 250 * time.Millisecond // until it goes one step further
		most    = 6
	)
	if key != h.key || now.Sub(h.last) > quickly {
		h.key, h.since = key, now
	}
	h.last = now
	if now.Sub(h.since) < slow {
		return 1
	}
	return min(most, 2+int((now.Sub(h.since)-slow)/faster))
}

func (m *Model) startBrush() {
	if len(m.parts) == 0 || m.layout().ChartHeight == 0 {
		return
	}
	last := len(m.parts) - 1
	m.goTo(onChart)
	m.brush = brush{from: last, to: last}
}

func (m *Model) chartKey(name string) {
	const far = 10
	near := m.brush.held.steps(name, m.now)
	steps := map[string]int{
		"left": -near, "right": near, "shift+left": -near, "shift+right": near,
		"ctrl+left": -far, "alt+left": -far, "pgup": -far, "ctrl+right": far, "alt+right": far, "pgdown": far,
		"home": -len(m.parts), "end": len(m.parts),
	}
	switch name {
	case "space":
		m.brush.anchored = !m.brush.anchored
		m.brush.from = m.brush.to
	case "enter":
		m.focus = onTable
		if len(m.parts) > 0 {
			first, last := m.brush.ends()
			m.flash(m.tabs.Zoom(m.parts[first].From, m.parts[last].To))
		}
		m.changed()
	case "esc", "h":
		m.back()
		m.look()
	default:
		m.brush.anchored = m.brush.anchored || strings.HasPrefix(name, "shift+")
		m.brush.to = max(0, min(len(m.parts)-1, m.brush.to+steps[name]))
		if !m.brush.anchored {
			m.brush.from = m.brush.to
		}
	}
}

func (b brush) ends() (first, last int) { return min(b.from, b.to), max(b.from, b.to) }
