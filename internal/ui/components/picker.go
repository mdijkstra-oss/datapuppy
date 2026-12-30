package components

import (
	"image/color"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// Picker is a list in which things can be switched on and off, and found by typing.
type Picker struct {
	Width    int
	Height   int // of the list
	Title    string
	Hint     string // what typing does
	Typed    string
	Items    []Item
	Selected int
	Nothing  string // when nothing fits what was typed
}

type Item struct {
	Name, Example, Kind string
	On                  bool
}

func (p Picker) View() string {
	const nameWidth, kindWidth = 22, 8
	inside := p.Width - 2
	at := func(c color.Color, ground color.Color) look { return look{text: c, ground: ground} }

	find := paint("  "+tokens.Prompt+" ", at(tokens.Focus, tokens.Panel)) + paint(p.Typed, at(tokens.Bright, tokens.Panel)) + paint(tokens.Caret, at(tokens.Focus, tokens.Panel))
	if p.Typed == "" {
		find += paint(p.Hint, at(tokens.Faint, tokens.Panel))
	}
	count := paint(Plural(len(p.Items), "field", "fields")+"  ", at(tokens.Faint, tokens.Panel))
	gap := inside - ansi.StringWidth(find) - ansi.StringWidth(count)
	lines := []string{find + blank(max(1, gap), tokens.Panel) + count, ""}
	from, to := p.inSight()
	for i := from; i < to; i++ {
		item, ground, mark := p.Items[i], color.Color(tokens.Panel), "  "
		if i == p.Selected {
			ground, mark = tokens.Selected, tokens.Cursor+" "
		}
		name, tick := at(tokens.Muted, ground), "  "
		if item.On {
			name.text, tick = tokens.Bright, tokens.Tick+" "
		}
		lines = append(lines, paint(mark, at(tokens.Focus, ground))+
			paint(tick, at(tokens.Success, ground))+
			marked(fit(item.Name, nameWidth), p.Typed, name)+
			paint(fit(OneLine(item.Example), inside-4-nameWidth-kindWidth-2), at(tokens.Faint, ground))+
			paint(fitRight(item.Kind, kindWidth), at(tokens.Faint, ground))+blank(2, ground))
	}
	if len(p.Items) == 0 {
		lines = append(lines, paint("    "+p.Nothing, at(tokens.Muted, tokens.Panel)))
	}
	return panel{width: p.Width, title: p.Title, focused: true, ground: tokens.Panel}.view(append(lines, ""))
}

func (p Picker) inSight() (from, to int) {
	from = window(p.Selected, p.Height, len(p.Items))
	return from, min(len(p.Items), from+p.Height)
}

// At gives the item on this line, or -1.
func (p Picker) At(y int) int {
	const above = 3 // the border, what is typed and a blank line
	from, to := p.inSight()
	return within(from+y-above, from, to)
}

func pickerPreviews() []Preview {
	items := []Item{{Name: "service", Example: "search", Kind: "text", On: true}, {Name: "status", Example: "200", Kind: "number", On: true},
		{Name: "region", Example: "eu-west", Kind: "text"}, {Name: "active", Example: "true", Kind: "yes/no"}}
	picker := Picker{Width: 66, Height: 8, Title: "columns", Hint: "type to find a field", Items: items, Selected: 2}
	none := picker
	none.Items, none.Typed, none.Nothing = nil, "zebra", "no field like that"
	return []Preview{
		{"picker/normal", "Choosing columns", picker.View},
		{"picker/nothing", "No field fits", none.View},
	}
}
