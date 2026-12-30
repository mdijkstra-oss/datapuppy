package components

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// Details shows one thing in full: a text, and a list of fields with values.
type Details struct {
	Width, Height int
	Title         string
	Focused       bool
	Text          string
	Kind          string // a word above the fields, such as the level
	Tone          Tone
	Note          string
	Fields        []Detail
	Selected      int
	Nothing       string // when there are no fields
}

type Detail struct {
	Name, Value string
	Tone        Tone
	On          bool // it has a column
	Picked      bool // it is filtered on, and looks like that pill
}

func (d Details) View() string {
	p := panel{width: d.Width, title: d.Title, focused: d.Focused}
	if d.isTooSmall() {
		return p.view(make([]string, max(0, d.Height-2)))
	}
	lines := d.top()
	rows, from, to := d.rows()
	first, last := d.inSight(len(lines), len(rows), from, to)
	lines = append(lines, rows[first:last]...)
	for len(lines) < d.Height-2 {
		lines = append(lines, "")
	}
	return p.view(lines[:d.Height-2])
}

func (d Details) isTooSmall() bool { return d.Width < 12 || d.Height < 6 }

// inSight gives which rows to show, so that the selected field is one of them.
func (d Details) inSight(top, rows, from, to int) (first, last int) {
	room := max(1, d.Height-2-top)
	first = min(from, max(0, min((from+to)/2-room/2, rows-room)))
	return first, min(rows, first+room)
}

// At gives the field on this line, or -1.
func (d Details) At(y int) int {
	const border = 1
	if d.isTooSmall() {
		return -1
	}
	top := len(d.top())
	rows, from, to := d.rows()
	first, last := d.inSight(top, len(rows), from, to)
	row := within(first+y-border-top, first, last)
	switch {
	case row < from || from == to:
		return row
	case row < to:
		return d.Selected
	}
	return row - (to - from) + 1
}

// IsTick is where a field shows whether it has a column, up to its name.
func (d Details) IsTick(x int) bool {
	const beforeName = 4 // the border, the cursor, and the tick with a space
	return x >= 0 && x < beforeName
}

func wrap(text string, width int) []string {
	return strings.Split(ansi.Wrap(ansi.Strip(text), max(4, width), ""), "\n")
}

func (d Details) top() []string {
	const mostFields = 10
	text := wrap(d.Text, d.Width-4)
	if most := max(2, d.Height-6-min(len(d.Fields), mostFields)); len(text) > most {
		text = append(text[:most-1:most-1], fmt.Sprintf("%s %d more lines, y copies all", tokens.Ellipsis, len(text)-most+1))
	}
	lines := []string{""}
	for i, line := range text {
		l := look{text: tokens.Bright, bold: true}
		if i > 0 && strings.Contains(d.Text, "\n") {
			l = look{text: tokens.Text}
		}
		lines = append(lines, " "+paint(line, l))
	}
	kind := colored(tokens.Dot+" "+d.Kind, d.Tone.color())
	if d.Kind == "" {
		kind = colored(tokens.EmptyDot+" no level", tokens.Faint)
	}
	lines = append(lines, " "+kind+colored("  "+d.Note, tokens.Muted), "")
	if len(d.Fields) == 0 {
		lines = append(lines, " "+colored(d.Nothing, tokens.Faint))
	}
	return lines
}

// rows also gives where the selected field starts and ends, as it is shown in full.
func (d Details) rows() (rows []string, from, to int) {
	nameWidth := 0
	for _, field := range d.Fields {
		nameWidth = max(nameWidth, ansi.StringWidth(field.Name))
	}
	nameWidth = min(nameWidth, (d.Width-4)/2)
	valueWidth := d.Width - 2 - 3 - nameWidth - 2
	for i, field := range d.Fields {
		selected := i == d.Selected && d.Focused
		value := []string{OneLine(field.Value)}
		if selected {
			value = wrap(field.Value, valueWidth-1)
			from, to = len(rows), len(rows)+len(value)
		}
		for j, line := range value {
			rows = append(rows, field.view(line, j == 0, selected, nameWidth, valueWidth))
		}
	}
	return rows, from, to
}

func (f Detail) view(line string, first, selected bool, nameWidth, valueWidth int) string {
	var ground color.Color
	name, mark := look{text: tokens.Muted}, " "
	if selected {
		ground, mark = tokens.Selected, tokens.Cursor
		name = look{text: tokens.Bright, ground: ground}
	}
	value := look{text: f.Tone.color(), ground: ground}
	if f.Picked {
		value = look{text: tokens.OnAccent, ground: tokens.Accent, bold: true}
	}
	label, tick := "", "  "
	if first {
		label = f.Name
		if f.On {
			tick = tokens.Tick + " "
		}
	}
	line = cut(line, valueWidth)
	return paint(mark, look{text: tokens.Focus, ground: ground}) + paint(tick, look{text: tokens.Success, ground: ground}) +
		paint(fit(label, nameWidth+2), name) + paint(line, value) + blank(valueWidth-ansi.StringWidth(line), ground)
}

func detailsPreviews() []Preview {
	details := func(name, shows string, change func(*Details)) Preview {
		d := Details{Width: narrow, Height: 14, Title: "event", Focused: true, Selected: 1,
			Text: "upstream timeout after 3000ms", Kind: "error", Tone: Danger, Note: "Sun 27 Dec 16:38:00.617  22m ago",
			Fields: []Detail{
				{Name: "duration_ms", Value: "3000", Tone: Plain, On: true}, {Name: "region", Value: "eu-west", Tone: Plain},
				{Name: "service", Value: "gateway", Picked: true}, {Name: "active", Value: "true", Tone: Plain}}}
		change(&d)
		return Preview{"details/" + name, shows, d.View}
	}
	return []Preview{
		details("normal", "A line in full: a field selected, one with a column, one filtered on", func(*Details) {}),
		details("unfocused", "The focus is on the table", func(d *Details) { d.Focused = false }),
		details("long", "A message of many lines and a long value", func(d *Details) {
			d.Text = "panic: no stock\n" + strings.Repeat("at main.reserve(order.go:31)\n", 9)
			d.Fields[1].Value = strings.Repeat("eu-west ", 12)
		}),
		details("no-fields", "A line with only a message", func(d *Details) { d.Fields, d.Kind, d.Nothing = nil, "", "This line has no other fields" }),
	}
}
