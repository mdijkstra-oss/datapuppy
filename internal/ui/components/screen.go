package components

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Screen puts parts below each other, with one floating over them and one in the
// middle of everything.
type Screen struct {
	Width, Height, Margin int
	Parts                 []string
	Bottom                string

	Floating             string
	FloatingX, FloatingY int
	Middle               string
}

func (s Screen) View() string {
	lines := strings.Split(strings.Join(s.Parts, "\n"), "\n")
	for len(lines) < s.Height-2 {
		lines = append(lines, "")
	}
	lines = append(lines[:s.Height-2], "", s.Bottom)
	side := strings.Repeat(" ", s.Margin)
	for i := range lines {
		lines[i] = side + lines[i]
	}
	layers := []*lipgloss.Layer{lipgloss.NewLayer(strings.Join(lines, "\n"))}
	if s.Floating != "" {
		x := max(s.Margin, min(s.FloatingX, s.Width-s.Margin-lipgloss.Width(s.Floating)))
		layers = append(layers, lipgloss.NewLayer(s.Floating).X(x).Y(s.FloatingY).Z(1))
	}
	if s.Middle != "" {
		x, y := (s.Width-lipgloss.Width(s.Middle))/2, max(1, (s.Height-lipgloss.Height(s.Middle))/2)
		layers = append(layers, lipgloss.NewLayer(s.Middle).X(x).Y(y).Z(2))
	}
	return lipgloss.NewCompositor(layers...).Render()
}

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
