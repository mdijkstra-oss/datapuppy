package viewer

import (
	"slices"
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

// fieldsOf gives the plain fields first, and then the nested ones by group.
func (m *Model) fieldsOf(line query.Line) []string {
	summary := m.tabs.Summary()
	names := summary.NamesIn(line.File)
	var plain, nested []string
	for _, f := range summary.Fields {
		if line.Record.Value(f.Name) == nil || f.Name == names.Message || f.Name == names.Time {
			continue
		}
		if strings.Contains(f.Name, ".") {
			nested = append(nested, f.Name)
		} else {
			plain = append(plain, f.Name)
		}
	}
	slices.Sort(nested)
	return append(plain, nested...)
}

func (m *Model) detailPanel() components.Details {
	line, says, _ := m.selected()
	d := components.Details{
		Title: "event", Focused: m.focus == onDetails, Text: says.Message,
		Tone: toneOf(says.Severity), Selected: m.field, Nothing: "This line has no other fields", Note: "no time",
	}
	if says.Severity != schema.Unknown {
		d.Kind = says.Severity.String()
	}
	if !says.Time.IsZero() {
		d.Note = says.Time.In(m.now.Location()).Format("Mon 2 Jan 15:04:05.000") + "  " + ago(m.now.Sub(says.Time))
	}
	tab, level := m.tabs.Open(), m.tabs.Summary().NamesIn(line.File).Level
	for _, name := range m.fieldsOf(line) {
		field := components.Detail{Name: name, Value: query.Show(line.Record.Value(name)), Tone: components.Plain}
		field.On = name == level || slices.Contains(tab.Columns, name)
		if name == level {
			field.Tone = d.Tone
		}
		same, ok := query.SameAs(line, name, m.tabs.Summary())
		field.Picked = ok && slices.Contains(tab.Query.Filters, same)
		d.Fields = append(d.Fields, field)
	}
	return d
}

var detailKeys = map[string]func(*Model){
	"[":     func(m *Model) { m.move(-1) },
	"]":     func(m *Model) { m.move(1) },
	"enter": (*Model).onlyThis,
	"-":     (*Model).notThis,
	"s":     (*Model).sortByField,
	"c":     (*Model).toggleField,
	"space": (*Model).toggleField,
	"left":  func(m *Model) { m.focus = onTable },
	"right": func(*Model) {},
	"esc":   func(m *Model) { m.focus, m.details = onTable, false },
}

// toggleField shows or hides the column of the field.
func (m *Model) toggleField() {
	if name, ok := m.pickedField(); ok && !m.isLevel(name) {
		m.toggleColumn(name)
	} else if ok {
		m.say(name + " is always shown")
	}
}

func (m *Model) isLevel(name string) bool {
	line, _, _ := m.selected()
	return m.tabs.Summary().NamesIn(line.File).Level == name
}

// moveField is for the keys that move through events in the table.
func (m *Model) moveField(key string) bool {
	same := map[string]string{"k": "up", "j": "down", "ctrl+u": "pgup", "ctrl+d": "pgdown", "g": "home", "G": "end"}
	if other, ok := same[key]; ok {
		key = other
	}
	line, _, _ := m.selected()
	last := len(m.fieldsOf(line)) - 1
	by, ok := steps(key, last)
	if ok {
		m.field = max(0, min(last, m.field+by))
	}
	return ok
}

func (m *Model) sortByField() {
	name, ok := m.pickedField()
	if !ok {
		return
	}
	if m.isLevel(name) {
		name = fixedColumns[levelColumn]
	}
	m.stayingHere(func() { m.tabs.SortBy(name) })
}

// stayingHere keeps the same line and field selected.
func (m *Model) stayingHere(change func()) {
	line, _ := m.tabs.SelectedPlace()
	field := m.field
	change()
	m.tabs.Select(slices.Index(m.tabs.Open().Places, line))
	m.changed()
	m.field = field
}

// keepField is for when another event has fewer fields.
func (m *Model) keepField() {
	if line, _, ok := m.selected(); ok && m.details {
		m.field = max(0, min(m.field, len(m.fieldsOf(line))-1))
	}
}

func (m *Model) pickedField() (string, bool) {
	line, _, ok := m.selected()
	fields := m.fieldsOf(line)
	if !ok || len(fields) == 0 {
		return "", false
	}
	return fields[min(m.field, len(fields)-1)], true
}

func (m *Model) sameAsPicked() (query.Filter, bool) {
	name, ok := m.pickedField()
	if !ok {
		return query.Filter{}, false
	}
	line, _, _ := m.selected()
	filter, ok := query.SameAs(line, name, m.tabs.Summary())
	if !ok {
		m.say("Can't filter on this value")
	}
	return filter, ok
}

// onlyThis stays on the same line and field, so that the same key undoes it.
func (m *Model) onlyThis() {
	filter, ok := m.sameAsPicked()
	if !ok {
		return
	}
	m.stayingHere(func() {
		filters := m.tabs.Open().Query.Filters
		if at := slices.Index(filters, filter); at >= 0 {
			m.tabs.RemoveFilter(at)
		} else {
			m.flash(m.tabs.Filter(filter, len(filters)))
		}
	})
}

func (m *Model) notThis() {
	filter, ok := m.sameAsPicked()
	if !ok {
		return
	}
	opposite, ok := filter.Opposite(m.tabs.Summary())
	if !ok {
		return
	}
	m.flash(m.tabs.Filter(opposite, len(m.tabs.Open().Query.Filters)))
	m.changed()
	if len(m.tabs.Open().Places) == 0 {
		m.focus, m.details = onTable, false
	}
}

func (m *Model) detailHints() []components.Key {
	last := []components.Key{{Key: "[ ]", Does: "prev/next event"}, {Key: "esc", Does: "back"}}
	name, ok := m.pickedField()
	if !ok {
		return last
	}
	only := "only this"
	line, _, _ := m.selected()
	if same, ok := query.SameAs(line, name, m.tabs.Summary()); ok && slices.Contains(m.tabs.Open().Query.Filters, same) {
		only = "remove filter"
	}
	return append([]components.Key{{Key: "↑↓", Does: "field"}, {Key: "enter", Does: only}, {Key: "-", Does: "exclude"}, {Key: "c", Does: m.columnHint()}}, last...)
}
