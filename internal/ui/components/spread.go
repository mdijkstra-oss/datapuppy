package components

import (
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

var steps = []rune(" ▁▂▃▄▅▆▇█")

// Spread is a small chart of how numbers are spread, between the lowest and highest.
type Spread struct {
	Low, High string
	Bars      func(count int) []int
}

func (s Spread) view(width int) string {
	muted := look{text: tokens.Muted, ground: tokens.Panel}
	low, high := paint(" "+s.Low+" ", muted), paint(" "+s.High+" ", muted)
	room := max(1, width-ansi.StringWidth(low)-ansi.StringWidth(high))
	bars := s.Bars(room)
	top := 1
	for _, n := range bars {
		top = max(top, n)
	}
	colors := tokens.FocusGradient(room)
	var b strings.Builder
	for i, n := range bars {
		// The square root keeps long tails visible.
		height := int(math.Ceil(math.Sqrt(float64(n)/float64(top)) * 8))
		b.WriteString(paint(string(steps[height]), look{text: colors[i], ground: tokens.Panel}))
	}
	return low + b.String() + high
}

func sampleSpread() *Spread {
	return &Spread{Low: "18", High: "84", Bars: func(count int) []int {
		bars := make([]int, count)
		for i := range bars {
			bars[i] = max(0, 40-(i-8)*(i-8)/4)
		}
		return bars
	}}
}
