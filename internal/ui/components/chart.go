package components

import (
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

const (
	// AxisStep is how many bars there are from one label to the next.
	AxisStep = 20

	fullCell = 8 // a cell is drawn in this many steps

	// A chart is at least this high, so a handful does not look like a flood.
	lowestTop = 4
)

// Chart shows amounts over time, one bar per column.
type Chart struct {
	Height int
	Bars   []Bar
	Axis   []string // a label for every AxisStep bars
	Range  *Range   // what is being selected, nil for nothing
}

type Bar struct{ Total, Bad int }

// Range is from one bar up to and including another.
type Range struct {
	From, To         int
	Label, Note, Bad string
}

func (c Chart) View() string {
	top := lowestTop
	for _, bar := range c.Bars {
		top = max(top, bar.Total)
	}
	colors := tokens.ChartGradient(len(c.Bars))
	var lines []string
	for row := c.Height - 1; row >= 0; row-- {
		var line strings.Builder
		for x, bar := range c.Bars {
			var ground color.Color
			if c.Range != nil && x >= c.Range.From && x <= c.Range.To {
				ground = tokens.Selected
			}
			size := func(n int) int {
				if n == 0 {
					return 0
				}
				return max(1, n*c.Height*fullCell/top)
			}
			line.WriteString(cell(row, size(bar.Bad), size(bar.Total), colors[x], ground))
		}
		lines = append(lines, line.String())
	}
	return strings.Join(append(lines, c.bottom()), "\n")
}

// cell can show two colours: what is bad below, and the rest above it.
func cell(row, bad, total int, normal, ground color.Color) string {
	inCell := func(size int) int { return max(0, min(fullCell, size-row*fullCell)) }
	bad, total = inCell(bad), inCell(total)
	switch {
	case total == 0 && row == 0:
		return paint(string(steps[1]), look{text: tokens.Ghost, ground: ground})
	case total == 0:
		return blank(1, ground)
	case bad == 0:
		return paint(string(steps[total]), look{text: normal, ground: ground})
	case total > bad:
		ground = normal
	}
	return paint(string(steps[bad]), look{text: tokens.Danger, ground: ground})
}

func (c Chart) bottom() string {
	width := len(c.Bars)
	if c.Range == nil {
		var axis strings.Builder
		for i, label := range c.Axis {
			axis.WriteString(fit(label, min(AxisStep, width-i*AxisStep)))
		}
		return colored(axis.String(), tokens.Faint)
	}
	tip := colored(c.Range.Label, tokens.Bright) + colored("  "+c.Range.Note, tokens.Muted)
	if c.Range.Bad != "" {
		tip += colored("  "+c.Range.Bad, tokens.Danger)
	}
	size := ansi.StringWidth(tip)
	at := max(0, min((c.Range.From+c.Range.To)/2-size/2, width-size))
	return strings.Repeat(" ", at) + tip
}

func chartPreviews() []Preview {
	bars := make([]Bar, wide)
	for i := range bars {
		bars[i] = Bar{Total: i * 7 % 23}
		if i > 40 && i < 52 {
			bars[i] = Bar{Total: 40 + i%5, Bad: 15 + i%9}
		}
	}
	chart := Chart{Height: 3, Bars: bars, Axis: []string{"14:00", "14:30", "15:00", "15:30", "16:00", "16:30"}}
	selecting := chart
	selecting.Range = &Range{From: 38, To: 54, Label: "15:02:10 – 15:27:40", Note: "601 lines", Bad: "208 errors"}
	return []Preview{
		{"chart/normal", "Lines over time, with the errors in red", chart.View},
		{"chart/empty", "Nothing matches", Chart{Height: 3, Bars: make([]Bar, wide), Axis: chart.Axis}.View},
		{"chart/selecting", "Selecting a time range", selecting.View},
	}
}
