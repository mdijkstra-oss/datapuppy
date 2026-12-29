package viewer

import (
	"slices"
	"strconv"
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

// typing is the filter that is being typed.
type typing struct {
	text        string
	at          int           // the place it gets
	editing     *query.Filter // what it was before, when changing one
	pill        int           // the selected filter, or -1
	option      int           // the highlighted suggestion, or -1
	closed      bool          // the dropdown stays closed until the next key
	err         string
	suggestions []query.Suggestion
	dropdown    components.Dropdown
}

func (m *Model) startTyping() {
	m.goTo(onFilters)
	m.restart()
	m.typing.closed = false
	m.suggest()
}

func (m *Model) restart() {
	m.typing = typing{pill: -1, option: -1, at: len(m.tabs.Open().Query.Filters), closed: true}
	m.suggest()
}

func (m *Model) typingKey(name, text string) {
	if m.typing.pill >= 0 {
		if act, ok := pillKeys[name]; ok {
			act(m)
			return
		}
		if text == "" {
			return
		}
		m.typing.pill = -1
	}
	m.typing.err = ""
	if act, ok := typingKeys[name]; ok {
		act(m)
		m.fillDropdown()
		return
	}
	m.typeText(text)
}

var typingKeys = map[string]func(*Model){
	"esc": func(m *Model) {
		if m.typing.text == "" && m.typing.editing == nil {
			m.back()
			return
		}
		m.cancel()
	},
	"ctrl+u": (*Model).cancel,
	"enter": func(m *Model) {
		if m.typing.text == "" && m.typing.option < 0 {
			m.focus = onTable
			return
		}
		m.accept()
	},
	"tab": func(m *Model) {
		if m.typing.text != "" || m.typing.option >= 0 {
			m.accept()
		}
	},
	"down": func(m *Model) {
		if m.typing.closed {
			m.typing.closed = false
			return
		}
		m.typing.option = min(len(m.typing.suggestions)-1, m.typing.option+1)
	},
	"up": func(m *Model) { m.typing.option = max(-1, m.typing.option-1) },
	"left": func(m *Model) {
		if m.typing.text == "" {
			m.typing.pill = len(m.tabs.Open().Query.Filters) - 1
		}
	},
	"right":     func(*Model) {},
	"backspace": (*Model).erase,
}

var pillKeys = map[string]func(*Model){
	"left": func(m *Model) { m.typing.pill = max(0, m.typing.pill-1) },
	"right": func(m *Model) {
		if m.typing.pill++; m.typing.pill >= len(m.tabs.Open().Query.Filters) {
			m.typing.pill = -1
		}
	},
	"backspace": (*Model).removePill,
	"delete":    (*Model).removePill,
	"-":         func(m *Model) { m.tabs.Flip(m.typing.pill); m.changed() },
	"enter":     (*Model).editPill,
	"esc":       func(m *Model) { m.typing.pill = -1 },
}

func (m *Model) removePill() {
	m.tabs.RemoveFilter(m.typing.pill)
	left := len(m.tabs.Open().Query.Filters)
	m.typing.pill, m.typing.at = min(m.typing.pill, left-1), left
	m.changed()
}

func (m *Model) editPill() {
	at := m.typing.pill
	filter := m.tabs.Open().Query.Filters[at]
	text := filter.Text()
	if filter.Field == "" {
		text = strings.ReplaceAll(text, `"`, "")
	}
	m.typing = typing{pill: -1, at: at, editing: &filter, text: text}
	m.tabs.RemoveFilter(at)
	m.changed()
	m.suggest()
}

func (m *Model) cancel() {
	if before := m.typing.editing; before != nil {
		m.tabs.Filter(*before, m.typing.at)
		m.changed()
	}
	m.restart()
}

// erase goes back one letter, or one part when there are no more letters.
func (m *Model) erase() {
	t, typed := &m.typing, m.typed()
	minus := ""
	if typed.Excluded {
		minus = "-"
	}
	switch {
	case typed.Rest != "" || t.text != "" && typed.Field.Name == "":
		t.text = withoutLast(t.text)
	case typed.Op != "":
		t.text = minus + typed.Field.Name + " "
	case typed.Field.Name != "":
		t.text = minus + typed.Field.Name
	case t.editing != nil:
		m.restart()
		return
	default:
		t.pill = len(m.tabs.Open().Query.Filters) - 1
	}
	t.closed = false
	m.suggest()
}

func (m *Model) typeText(text string) {
	for _, letter := range text {
		if letter >= ' ' {
			m.typeLetter(string(letter))
		}
	}
}

func (m *Model) typeLetter(letter string) {
	t, typed := &m.typing, m.typed()
	if letter == ":" && typed.Op == "" {
		letter = string(query.Equals)
	}
	// A comparison after half a name means the suggested field.
	isWhole := query.SoFar(t.text+" ", m.tabs.Summary()).Field.Name != ""
	if strings.Contains("=<>!~", letter) && !isWhole && typed.Rest != "" && t.option >= 0 && t.option < len(t.suggestions) {
		if field := t.suggestions[t.option].Text; strings.HasSuffix(field, " ") {
			t.text = field
		}
	}
	if letter != " " || t.text != "" {
		t.text += letter
	}
	t.closed = false
	m.suggest()
}

func (m *Model) typed() query.Typed { return query.SoFar(m.typing.text, m.tabs.Summary()) }

func (m *Model) suggest() {
	m.findSuggestions()
	m.fillDropdown()
}

// findSuggestions highlights the one for which enter does the least surprising thing.
func (m *Model) findSuggestions() {
	t, typed := &m.typing, m.typed()
	t.suggestions = query.Suggest(t.text, m.tabs.Summary(), m.now)
	isOpen := typed.Field.Type == schema.Number || typed.Field.Type == schema.Time
	t.option = 0
	switch {
	case t.text == "", len(t.suggestions) == 0:
		t.option = -1
	case typed.Op != "":
		if isOpen || !slices.Contains([]query.Op{query.Equals, query.IsNot, query.AtLeast, query.Has, query.HasNot}, typed.Op) {
			t.option = -1
		}
	case typed.Field.Name != "":
		if !strings.HasSuffix(t.suggestions[0].Text, " ") && isOpen {
			t.option = -1
		}
	}
	// What is typed in full is meant, also if something longer is more common.
	exact := slices.IndexFunc(t.suggestions, func(s query.Suggestion) bool { return strings.EqualFold(s.Label, typed.Rest) })
	if typed.Rest != "" && exact >= 0 {
		t.option = exact
	}
}

// suggestAgain is for when lines came in, and keeps what is highlighted.
func (m *Model) suggestAgain() {
	t := &m.typing
	before := ""
	if t.option >= 0 && t.option < len(t.suggestions) {
		before = t.suggestions[t.option].Text
	}
	m.findSuggestions()
	t.option = slices.IndexFunc(t.suggestions, func(s query.Suggestion) bool { return s.Text == before })
	m.fillDropdown()
}

// wanted is the text that enter would accept.
func (m *Model) wanted() string {
	if t := m.typing; t.option >= 0 && t.option < len(t.suggestions) {
		return t.suggestions[t.option].Text
	}
	return m.typing.text
}

func (m *Model) accept() {
	t, text := &m.typing, m.wanted()
	if t.option >= 0 && strings.HasSuffix(text, " ") {
		t.text = text
		m.suggest()
		return
	}
	filter, err := query.Read(text, m.tabs.Summary(), m.now)
	if err != nil {
		t.err = err.Error()
		return
	}
	at := m.tabs.Filter(filter, t.at)
	m.place().remove = at
	m.flash(at)
	m.changed()
	m.restart()
}

func (m *Model) fillDropdown() {
	t, typed := &m.typing, m.typed()
	d := components.Dropdown{Selected: t.option, Typed: typed.Rest}
	for _, s := range t.suggestions {
		d.Options = append(d.Options, optionFor(s, typed))
	}
	if spread := typed.Field.Spread; spread != nil && typed.Op != "" {
		number := func(part float64) string { return strconv.FormatFloat(spread.At(part), 'f', -1, 64) }
		d.Spread = &components.Spread{Low: number(0), High: number(1), Bars: spread.Bars}
	}
	d.Note, d.IsError = t.err, t.err != ""
	if t.err == "" {
		d.Note = m.note(typed)
	}
	t.dropdown = d
}

func optionFor(s query.Suggestion, typed query.Typed) components.Option {
	option := components.Option{Label: s.Label, Hint: s.Hint, Lines: s.Lines}
	switch {
	case typed.Field.Name == "":
		option.Mark = strings.HasSuffix(s.Text, " ")
	case strings.HasSuffix(s.Text, " "):
		option.Label, option.Short = query.Op(s.Label).Symbol(), true
	case typed.Field.Type == schema.Level:
		option.Tone = toneOf(schema.ParseSeverity(s.Label))
	}
	return option
}

// note says how many lines enter would find, or what is still missing.
func (m *Model) note(typed query.Typed) string {
	filter, missing, ok := m.toAccept(typed)
	if !ok {
		m.counting.want(nil, m.now)
		return missing
	}
	m.counting.want(append(slices.Clone(m.tabs.Open().Query.Filters), filter), m.now)
	return m.counting.note()
}

// toAccept is the filter that enter would add, or else what is missing for that.
func (m *Model) toAccept(typed query.Typed) (filter query.Filter, missing string, ok bool) {
	text := m.wanted()
	isHalf := strings.HasSuffix(text, " ") && m.typing.option >= 0
	switch {
	case text == "" || isHalf:
		return filter, "", false
	case typed.Op != "" && typed.Rest == "" && m.typing.option < 0:
		if typed.Field.Type == schema.Number {
			return filter, "type a number", false
		}
		return filter, "or type your own", false
	}
	filter, err := query.Read(text, m.tabs.Summary(), m.now)
	if err != nil {
		return filter, err.Error(), false
	}
	return filter, "", true
}

func (m *Model) draft() *components.Draft {
	if m.focus != onFilters || m.typing.pill >= 0 {
		return nil
	}
	typed := m.typed()
	d := &components.Draft{At: m.typing.at, Not: typed.Excluded, Text: typed.Rest, Ghost: m.ghost(typed)}
	if typed.Field.Name != "" {
		d.Name = strings.TrimSpace(typed.Field.Name + " " + typed.Op.Symbol())
	}
	if typed.Rest != "" && strings.HasSuffix(m.typing.text, " ") {
		d.Text = strings.TrimRight(typed.Rest, " ") + " "
	}
	return d
}

func (m *Model) ghost(typed query.Typed) string {
	t := m.typing
	if t.text == "" && len(m.tabs.Open().Query.Filters) == 0 {
		return "Filter by a field like age, or type any word to search"
	}
	if t.closed || typed.Rest == "" || t.option < 0 || t.option >= len(t.suggestions) {
		return ""
	}
	rest, _ := strings.CutPrefix(t.suggestions[t.option].Label, typed.Rest)
	if len(rest) == len(t.suggestions[t.option].Label) {
		return ""
	}
	return rest
}

func (m *Model) typingHints() []components.Key {
	switch {
	case m.typing.pill >= 0:
		return []components.Key{{Key: "enter", Does: "edit"}, {Key: "-", Does: "exclude or include"}, {Key: "backspace", Does: "remove"}, {Key: "←→", Does: "move"}, {Key: "esc", Does: "back"}}
	case m.typing.text == "":
		return []components.Key{{Key: "↑↓", Does: "field"}, {Key: "←", Does: "edit filters"}, {Key: "-", Does: "exclude"}, {Key: "enter", Does: "done"}}
	}
	return []components.Key{{Key: "↑↓", Does: "pick"}, {Key: "enter", Does: "accept"}, {Key: "backspace", Does: "step back"}, {Key: "esc", Does: "cancel"}}
}
