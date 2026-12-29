package viewer

import (
	"slices"
	"strings"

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
