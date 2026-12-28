package components

import (
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// panel draws a rounded box. The border shows whether it has the focus.
type panel struct {
	width   int
	title   string
	focused bool
	ground  color.Color
}

func (p panel) view(lines []string) string {
	colors := make([]color.Color, p.width)
	for i := range colors {
		colors[i] = tokens.Line
	}
	if p.focused {
		colors = tokens.FocusGradient(p.width)
	}
	edge := func(left, right string) string {
		var b strings.Builder
		b.WriteString(paint(left, look{text: colors[0], ground: p.ground}))
		for i := 1; i < p.width-1; i++ {
			b.WriteString(paint(tokens.Rule, look{text: colors[i], ground: p.ground}))
		}
		b.WriteString(paint(right, look{text: colors[p.width-1], ground: p.ground}))
		return b.String()
	}
	top := edge(tokens.TopLeft, tokens.TopRight)
	if title := paint(" "+p.title+" ", look{text: tokens.Muted, ground: p.ground}); p.title != "" && ansi.StringWidth(title)+4 < p.width {
		top = ansi.Cut(top, 0, 2) + title + ansi.Cut(top, 2+ansi.StringWidth(title), p.width)
	}
	out := []string{top}
	left := paint(tokens.Side, look{text: colors[0], ground: p.ground})
	right := paint(tokens.Side, look{text: colors[p.width-1], ground: p.ground})
	for _, line := range lines {
		line = cut(line, p.width-2)
		out = append(out, left+line+blank(p.width-2-ansi.StringWidth(line), p.ground)+right)
	}
	return strings.Join(append(out, edge(tokens.BottomLeft, tokens.BottomRight)), "\n")
}
