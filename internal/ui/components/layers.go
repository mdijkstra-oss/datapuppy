package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Layer is something to draw at a place, over the layers before it.
type Layer struct {
	View string
	X, Y int
}

func Layers(layers ...Layer) string {
	var all []*lipgloss.Layer
	for i, layer := range layers {
		all = append(all, lipgloss.NewLayer(layer.View).X(layer.X).Y(layer.Y).Z(i))
	}
	return lipgloss.NewCompositor(all...).Render()
}

// InMiddle gives a layer in the middle of a window.
func InMiddle(view string, width, height int) Layer {
	return Layer{View: view, X: (width - lipgloss.Width(view)) / 2, Y: max(1, (height-lipgloss.Height(view))/2)}
}

// Width is how many columns a text takes.
func Width(text string) int { return ansi.StringWidth(text) }

// Beside puts two parts next to each other, with a space between them.
func Beside(left, right string, leftWidth, height int) string {
	lefts, rights := strings.Split(left, "\n"), strings.Split(right, "\n")
	lines := make([]string, height)
	for i := range lines {
		if leftWidth > 0 {
			if i < len(lefts) {
				lines[i] = fit(lefts[i], leftWidth) + " "
			} else {
				lines[i] = strings.Repeat(" ", leftWidth+1)
			}
		}
		if i < len(rights) {
			lines[i] += rights[i]
		}
	}
	return strings.Join(lines, "\n")
}
