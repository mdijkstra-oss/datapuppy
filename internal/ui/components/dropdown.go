package components

import (
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

const (
	DropdownWidth   = 40
	dropdownOptions = 8
)

// Dropdown suggests how to go on with what is being typed.
type Dropdown struct {
	Options  []Option
	Selected int // -1 for none
	Typed    string
	Spread   *Spread
	Note     string
	IsError  bool // the note says what is wrong
}

type Option struct {
	Label string
	Hint  string
	Lines int
	Short bool // a symbol, with its meaning next to it
	Mark  bool // show which part was typed
	Tone  Tone // Quiet for a normal one
}

// IsEmpty is true if there is nothing to suggest or to say.
func (d Dropdown) IsEmpty() bool { return len(d.Options) == 0 && d.Spread == nil && d.Note == "" }

func (d Dropdown) View() string {
	return panel{width: DropdownWidth, focused: true, ground: tokens.Panel}.view(d.lines())
}

func (d Dropdown) lines() []string {
	const width = DropdownWidth - 2
	lines := d.top(width)
	most := 1
	for _, option := range d.Options {
		most = max(most, option.Lines)
	}
	from, to := d.inSight()
	for i := from; i < to; i++ {
		lines = append(lines, d.Options[i].view(width, i == d.Selected, d.Typed, most))
	}
	if d.Note != "" {
		if len(lines) > 0 {
			lines = append(lines, blank(width, tokens.Panel))
		}
		note := look{text: tokens.Faint, ground: tokens.Panel}
		if d.IsError {
			note.text = tokens.Danger
		}
		lines = append(lines, paint(fit("  "+d.Note, width), note))
	}
	return lines
}

// top is above the options.
func (d Dropdown) top(width int) []string {
	if d.Spread == nil {
		return nil
	}
	return []string{d.Spread.view(width), blank(width, tokens.Panel)}
}

func (d Dropdown) inSight() (from, to int) {
	from = window(d.Selected, dropdownOptions, len(d.Options))
	return from, min(len(d.Options), from+dropdownOptions)
}

// At gives the option on this line, or -1.
func (d Dropdown) At(y int) int {
	const border = 1
	from, to := d.inSight()
	return within(from+y-border-len(d.top(DropdownWidth)), from, to)
}

func (o Option) view(width int, selected bool, typed string, most int) string {
	name, hint, mark := look{text: tokens.Text, ground: tokens.Panel}, look{text: tokens.Faint, ground: tokens.Panel}, "  "
	if selected {
		name = look{text: tokens.Bright, ground: tokens.Selected, bold: true}
		hint, mark = look{text: tokens.AccentSoft, ground: tokens.Selected}, tokens.Cursor+" "
	}
	if o.Tone != Quiet {
		name.text = o.Tone.color()
	}
	const usualTail = 13
	labelWidth := width - 3 - max(usualTail, len(o.Hint)+1)
	if o.Short {
		labelWidth = 8
	}
	if !o.Mark {
		typed = ""
	}
	label := marked(fit(OneLine(o.Label), labelWidth), typed, name)

	rest := width - 2 - labelWidth - 1
	tail := paint(fitRight(o.Hint, rest), hint)
	switch {
	case o.Short:
		tail = paint(fit(o.Hint, rest), hint)
	case o.Lines > 0:
		const barWidth = 7
		bar := strings.Repeat(tokens.RuleOn, max(1, o.Lines*(barWidth-1)/most))
		tail = paint(fit(bar, barWidth), look{text: tokens.Accent, ground: name.ground}) + paint(fitRight(Thousands(o.Lines), rest-barWidth), hint)
	}
	return paint(mark, look{text: tokens.Focus, ground: name.ground}) + label + tail + blank(1, name.ground)
}

func dropdownPreviews() []Preview {
	dropdown := func(name, shows string, d Dropdown) Preview {
		return Preview{"dropdown/" + name, shows, d.View}
	}
	return []Preview{
		dropdown("fields", "Picking a field, with what was typed marked", Dropdown{Typed: "a", Options: []Option{
			{Label: "active", Hint: "yes/no", Mark: true}, {Label: "age", Hint: "number", Mark: true}, {Label: "message", Hint: "text", Mark: true}}}),
		dropdown("comparisons", "Picking a comparison", Dropdown{Options: []Option{
			{Label: "=", Hint: "equals", Short: true}, {Label: "≠", Hint: "is not", Short: true}, {Label: "≥", Hint: "at least", Short: true}}}),
		dropdown("values", "Picking a value, with how often it occurs", Dropdown{Note: "378 matches", Options: []Option{
			{Label: "checkout", Lines: 503}, {Label: "search", Lines: 683}}}),
		dropdown("levels", "Picking a level", Dropdown{Selected: 1, Note: "506 matches", Options: []Option{
			{Label: "error", Lines: 374, Tone: Danger}, {Label: "warn", Lines: 132, Tone: Warning}, {Label: "info", Lines: 1900, Tone: Info}}}),
		dropdown("number", "Picking a number, with how the values are spread", Dropdown{Selected: -1, Spread: sampleSpread(), Note: "type a number",
			Options: []Option{{Label: "37", Hint: "upper half"}, {Label: "56", Hint: "highest tenth"}}}),
		dropdown("error", "What is wrong with what was typed", Dropdown{Selected: -1, Spread: sampleSpread(), IsError: true, Note: "age needs a number, such as 30"}),
	}
}
