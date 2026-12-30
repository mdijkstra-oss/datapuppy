package components

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

const (
	ColumnGap = 2
	// MoreWidth is the room for the note that some columns do not fit.
	MoreWidth = 7
)

// Table shows rows in columns. Its caller chooses which columns and rows fit.
type Table struct {
	Width   int
	Height  int // with the heading
	Focused bool
	Columns []Column
	Rows    []Row
	Before  bool   // there are columns to the left that do not fit
	After   int    // how many there are to the right
	Badge   string // in the heading, about lines above
	Under   string // a badge for Foot, about lines below
	BadgeAt int    // the column that has room for them
	Empty   string // what to show without rows
}

type Column struct {
	Label  string
	Width  int
	Right  bool // for numbers
	Sorted Sorted
	Picked bool
}

type Sorted int

const (
	NotSorted Sorted = iota
	Descending
	Ascending
)

type Row struct {
	Cells    []Cell
	Tone     Tone
	Alert    bool
	Selected bool
}

type Cell struct {
	Text string
	Weak string // comes after the text, but matters less
	Tone Tone
	Lit  bool // a bit brighter, for what is read first
	Bold bool
	Find string // the part to mark
}

func (t Table) View() string {
	lines := []string{t.heading()}
	if len(t.Rows) == 0 && t.Empty != "" {
		lines = append(lines, centered(t.Empty, t.Width, t.Height-1)...)
	}
	for _, row := range t.Rows {
		lines = append(lines, t.row(row))
	}
	for len(lines) < t.Height {
		lines = append(lines, "")
	}
	return strings.Join(lines[:max(1, t.Height)], "\n")
}

func (t Table) heading() string {
	var parts []string
	for _, column := range t.Columns {
		parts = append(parts, column.heading(t.Focused))
	}
	head := "  "
	if t.Before {
		head = colored(tokens.MoreLeft+" ", tokens.Focus)
	}
	head += strings.Join(parts, strings.Repeat(" ", ColumnGap))
	if t.After > 0 {
		more := colored(fmt.Sprintf("+%d", t.After), tokens.Muted) + colored(" "+tokens.MoreRight, tokens.Focus)
		head = fit(head, t.Width-MoreWidth) + fitRight(more, MoreWidth)
	}
	return t.withBadge(head)
}

// withBadge puts the badge over the empty part of a heading.
func (t Table) withBadge(head string) string {
	if t.Badge == "" || t.BadgeAt >= len(t.Columns) {
		return head
	}
	badge, at := badge(t.Badge), t.badgePlace()
	column := t.Columns[t.BadgeAt]
	if column.Width <= ansi.StringWidth(column.Label)+2*ColumnGap+ansi.StringWidth(badge) {
		return head
	}
	return ansi.Cut(head, 0, at) + badge + ansi.Cut(head, at+ansi.StringWidth(badge), t.Width)
}

// Foot is the line under the table, with the badge in the same place as in the heading.
func (t Table) Foot() string {
	if t.Under == "" || t.BadgeAt >= len(t.Columns) {
		return ""
	}
	badge := badge(t.Under)
	return blank(max(0, min(t.badgePlace(), t.Width-ansi.StringWidth(badge))), nil) + badge
}

func badge(text string) string {
	return paint(" "+text+" ", look{text: tokens.OnAccent, ground: tokens.Accent, bold: true})
}

// badgePlace is after the label of its column.
func (t Table) badgePlace() int {
	at := 2 + ansi.StringWidth(t.Columns[t.BadgeAt].Label) + 2*ColumnGap
	for _, before := range t.Columns[:t.BadgeAt] {
		at += before.Width + ColumnGap
	}
	return at
}

func (c Column) heading(focused bool) string {
	l, arrow := look{text: tokens.Faint}, ""
	switch c.Sorted {
	case Descending:
		l.text, arrow = tokens.AccentSoft, " "+tokens.Descending
	case Ascending:
		l.text, arrow = tokens.AccentSoft, " "+tokens.Ascending
	case NotSorted:
	}
	if focused && c.Picked {
		l = look{text: tokens.Bright, bold: true, underlined: true}
	}
	text := paint(cut(c.Label, c.Width-ansi.StringWidth(arrow)), l) + colored(arrow, tokens.Focus)
	if c.Right {
		return fitRight(text, c.Width)
	}
	return fit(text, c.Width)
}

// HeadingAt gives the column at this place, or -1.
func (t Table) HeadingAt(x int) int {
	from := 2
	for i, column := range t.Columns {
		if x >= from && x < from+column.Width {
			return i
		}
		from += column.Width + ColumnGap
	}
	return -1
}

// MoreAt is -1 for the note about columns to the left, 1 for the one on the right,
// and 0 for any other place in the heading.
func (t Table) MoreAt(x int) int {
	switch {
	case t.Before && x >= 0 && x < 2:
		return -1
	case t.After > 0 && x >= t.Width-MoreWidth && x < t.Width:
		return 1
	}
	return 0
}

// IsBadge is true for the place of the badge in the heading, and IsUnder for the one
// in Foot.
func (t Table) IsBadge(x int) bool { return t.withBadge("") != "" && t.isIn(t.Badge, x) }
func (t Table) IsUnder(x int) bool { return t.Foot() != "" && t.isIn(t.Under, x) }

func (t Table) isIn(text string, x int) bool {
	width := ansi.StringWidth(badge(text))
	at := min(t.badgePlace(), t.Width-width)
	return x >= at && x < at+width
}

// EmptyAt gives which line of Empty is on this line below the heading.
func (t Table) EmptyAt(y int) int {
	lines := centered(t.Empty, t.Width, t.Height-1)
	return y - slices.IndexFunc(lines, func(line string) bool { return strings.TrimSpace(ansi.Strip(line)) != "" })
}

func (t Table) row(r Row) string {
	var ground color.Color
	bar, barColor := " ", r.Tone.color()
	if r.Alert {
		bar = tokens.Alert
	}
	if r.Selected {
		bar, ground = tokens.Cursor, tokens.SelectedDim
		if t.Focused {
			ground = tokens.Selected
		}
		if !r.Alert {
			barColor = tokens.AccentSoft
		}
	}
	line := paint(bar+" ", look{text: barColor, ground: ground})
	for i, column := range t.Columns {
		if i > 0 {
			line += blank(ColumnGap, ground)
		}
		if i < len(r.Cells) {
			line += r.Cells[i].view(column, ground, r.Selected)
		}
	}
	return line + blank(t.Width-ansi.StringWidth(line), ground)
}

func (c Cell) view(column Column, ground color.Color, selected bool) string {
	l := look{text: c.Tone.color(), ground: ground, bold: c.Bold}
	if c.Lit && c.Tone == Danger {
		l.text = tokens.Mix(tokens.Danger, tokens.Bright, .55)
	}
	if c.Lit && selected {
		l.text = tokens.Mix(l.text, tokens.Bright, .6)
	}
	if c.Weak != "" {
		text := cut(c.Text, column.Width)
		rest := column.Width - ansi.StringWidth(text)
		return paint(text, l) + paint(fit(c.Weak, rest), look{text: tokens.Faint, ground: ground})
	}
	if column.Right {
		return paint(fitRight(OneLine(c.Text), column.Width), l)
	}
	return marked(fitKeepingEnd(c.Text, column.Width), c.Find, l)
}

// fitKeepingEnd keeps "+7 lines" in sight when the first line is long.
func fitKeepingEnd(text string, width int) string {
	const enoughRoom = 30
	whole := OneLine(text)
	first, _, more := strings.Cut(text, "\n")
	first = OneLine(first)
	if !more || width <= enoughRoom || ansi.StringWidth(whole) <= width {
		return fit(whole, width)
	}
	end := strings.TrimPrefix(whole, first)
	return cut(first, width-ansi.StringWidth(end)) + end
}

func SampleColumns() []Column {
	return []Column{
		{Label: "time", Width: 12, Sorted: Descending},
		{Label: "level", Width: 5},
		{Label: "message", Width: 53, Picked: true},
		{Label: "service", Width: 12},
		{Label: "status", Width: 8, Right: true},
	}
}

func sampleRow(tone Tone, level, message, service, status string) Row {
	bad := tone == Danger
	text := Plain
	if bad {
		text = tone
	}
	last := Cell{Text: status}
	if status == "" {
		last = Cell{Text: "·", Tone: Absent}
	}
	return Row{Tone: tone, Alert: bad || tone == Warning, Cells: []Cell{
		{Text: "16:59:43", Weak: ".974", Tone: Plain},
		{Text: level, Tone: tone, Bold: bad},
		{Text: message, Tone: text, Lit: true},
		{Text: service},
		last,
	}}
}

func SampleRows() []Row {
	return []Row{
		sampleRow(Info, "info", "request completed", "gateway", "200"),
		sampleRow(Warning, "warn", "slow query", "search", "200"),
		sampleRow(Danger, "error", "upstream timeout after 3000ms", "gateway", "504"),
		sampleRow(Faint, "debug", "index segment merged", "search", ""),
	}
}

func tablePreviews() []Preview {
	table := func(name, shows string, change func(*Table)) Preview {
		t := Table{Width: wide - 10, Height: 6, Focused: true, Columns: SampleColumns(), Rows: SampleRows()}
		t.Rows[0].Selected = true
		change(&t)
		return Preview{"table/" + name, shows, t.View}
	}
	empty := WayOut{Pills: SamplePills()[:3], Lines: []int{105, 0, 1240}, Selected: 2, Focused: true}
	return []Preview{
		table("normal", "Lines of each level, the first one selected", func(*Table) {}),
		table("unfocused", "The focus is somewhere else", func(t *Table) { t.Focused = false }),
		table("new-rows", "A badge counts the new rows out of sight", func(t *Table) {
			t.Badge, t.BadgeAt = "↑ 4 new", 2
		}),
		table("more-columns", "Columns on both sides do not fit", func(t *Table) { t.Before, t.After, t.Columns[2].Width = true, 3, 46 }),
		table("long", "A long message, one of several lines, and a marked word", func(t *Table) {
			t.Rows[1].Cells[2].Text = strings.Repeat("a very long message ", 6)
			t.Rows[2].Cells[2].Text = "panic: could not reserve stock for this order at all\n" + strings.Repeat("at main.go\n", 6) + "end"
			t.Rows[3].Cells[2].Find = "segment"
		}),
		table("nothing-found", "No line matches, and how to get some back", func(t *Table) { t.Rows, t.Height, t.Empty = nil, 12, empty.View() }),
		table("no-lines", "The log is still empty", func(t *Table) { t.Rows, t.Empty = nil, "Waiting for the first line" }),
	}
}
