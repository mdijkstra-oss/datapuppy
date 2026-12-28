package components

import (
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

const longestPillValue = 36

// Pill is one filter. Excluding ones look different.
type Pill struct {
	Name     string // such as "age ≥"
	Value    string
	Tone     Tone // Quiet for a normal one
	Excludes bool
	Selected bool
	Flash    float64 // from 1, just added, to 0
}

func (p Pill) View() string {
	name := look{text: tokens.Text, ground: tokens.Tag}
	value := look{text: tokens.OnAccent, ground: tokens.Accent, bold: true}
	if p.Tone != Quiet {
		value.ground = tokens.Mix(p.Tone.color(), tokens.Shade, .3)
	}
	if p.Excludes {
		name.text, value.ground = tokens.Danger, tokens.Faint
	}
	if p.Flash > 0 {
		name.ground = tokens.Mix(name.ground, tokens.Focus, p.Flash)
		value.ground = tokens.Mix(value.ground, tokens.Bright, p.Flash)
	}
	if p.Selected {
		name.text, name.ground = tokens.Background, tokens.Focus
		value.text, value.ground = tokens.Background, tokens.Focus
	}
	return paint(" "+p.Name+" ", name) + paint(" "+cut(OneLine(p.Value), longestPillValue)+" ", value)
}

func SamplePills() []Pill {
	return []Pill{
		{Name: "age ≥", Value: "30"},
		{Name: "service =", Value: "checkout"},
		{Name: "region ≠", Value: "eu-west", Excludes: true},
		{Name: "level ≥", Value: "warn", Tone: Warning},
	}
}

func pillPreviews() []Preview {
	pill := func(name, shows string, p Pill) Preview {
		return Preview{"pill/" + name, shows, p.View}
	}
	selected := SamplePills()
	selected[2].Selected = true
	return []Preview{
		pill("normal", "A filter", SamplePills()[0]),
		pill("excluding", "A filter that leaves lines out", SamplePills()[2]),
		pill("level", "A filter on a level has its colour", SamplePills()[3]),
		pill("selected", "Ready to edit, flip or remove", selected[2]),
		pill("just-added", "It flashes", Pill{Name: "age ≥", Value: "30", Flash: .7}),
		pill("long", "A long value is cut", Pill{Name: "has", Value: strings.Repeat("connection reset by peer ", 4)}),
	}
}
