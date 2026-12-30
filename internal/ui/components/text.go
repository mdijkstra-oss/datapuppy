// Package components has the parts that screens are made of. They get data that
// is ready to show and return text. They know nothing about logs.
package components

import (
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// Tone is what a text means, which decides its colour.
type Tone int

const (
	Quiet Tone = iota
	Plain
	Faint
	Strong
	Info
	Warning
	Danger
	Good
	Absent
)

func (t Tone) color() color.Color {
	return map[Tone]color.Color{
		Quiet: tokens.Muted, Plain: tokens.Text, Faint: tokens.Faint, Strong: tokens.Bright,
		Info: tokens.Info, Warning: tokens.Warning, Danger: tokens.Danger, Good: tokens.Success,
		Absent: tokens.Line,
	}[t]
}

type look struct {
	text, ground     color.Color
	bold, underlined bool
}

func paint(text string, l look) string {
	style := lipgloss.NewStyle().Bold(l.bold).Underline(l.underlined)
	if l.text != nil {
		style = style.Foreground(l.text)
	}
	if l.ground != nil {
		style = style.Background(l.ground)
	}
	return style.Render(text)
}

func colored(text string, c color.Color) string { return paint(text, look{text: c}) }

func blank(width int, ground color.Color) string {
	return paint(strings.Repeat(" ", max(0, width)), look{ground: ground})
}

func cut(text string, width int) string { return ansi.Truncate(text, max(0, width), tokens.Ellipsis) }

func fit(text string, width int) string {
	text = cut(text, width)
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func fitRight(text string, width int) string {
	text = cut(text, width)
	return strings.Repeat(" ", max(0, width-ansi.StringWidth(text))) + text
}

// apart puts one text on the left and one on the right.
func apart(left, right string, width int) string {
	gap := width - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 1 {
		return fit(left, width)
	}
	return left + strings.Repeat(" ", gap) + right
}

// OneLine makes a text of several lines safe to show in one row.
func OneLine(text string) string {
	first, rest, more := strings.Cut(ansi.Strip(text), "\n")
	first = strings.Map(func(r rune) rune {
		if r < ' ' {
			return ' '
		}
		return r
	}, first)
	if !more {
		return first
	}
	return first + "  +" + Plural(strings.Count(rest, "\n")+1, "line", "lines")
}

// marked makes the part that someone looks for stand out.
func marked(text, part string, l look) string {
	at := strings.Index(strings.ToLower(text), strings.ToLower(part))
	if part == "" || at < 0 || at+len(part) > len(text) {
		return paint(text, l)
	}
	found := l
	found.text, found.bold = tokens.Focus, true
	return paint(text[:at], l) + paint(text[at:at+len(part)], found) + paint(text[at+len(part):], l)
}

// Thousands writes 2948 as 2,948.
func Thousands(n int) string {
	text := strconv.Itoa(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}

func Plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return Thousands(n) + " " + many
}

// within gives -1 for what is not in this range.
func within(at, from, to int) int {
	if at < from || at >= to {
		return -1
	}
	return at
}

// window gives the first of size items to show, so that the selected one is in sight.
func window(selected, size, total int) int {
	return max(0, min(selected-size/2, total-size))
}
