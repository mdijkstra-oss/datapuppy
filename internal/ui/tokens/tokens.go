// Package tokens has every colour, symbol and duration of the UI, named for its
// role. It is the only place with raw values.
package tokens

import (
	"image/color"
	"time"

	"charm.land/lipgloss/v2"
)

// Surfaces, from the back to the front.
var (
	Background  = lipgloss.Color("#19181F")
	Panel       = lipgloss.Color("#201F28")
	Selected    = lipgloss.Color("#2E2B40")
	SelectedDim = lipgloss.Color("#24232C") // selected, while the focus is elsewhere
	Line        = lipgloss.Color("#3A3943")
	Ghost       = lipgloss.Color("#33313D") // where a chart has nothing
)

// Text, from weak to strong.
var (
	Faint  = lipgloss.Color("#5F5D6B")
	Muted  = lipgloss.Color("#8A8798")
	Text   = lipgloss.Color("#C9C6D3")
	Bright = lipgloss.Color("#FFFAF1")
)

// Meaning.
var (
	Accent     = lipgloss.Color("#6B50FF")
	AccentSoft = lipgloss.Color("#9B87FF")
	Focus      = lipgloss.Color("#FF60FF")
	Danger     = lipgloss.Color("#FF577D")
	Warning    = lipgloss.Color("#F5D76E")
	Success    = lipgloss.Color("#12C78F")
	Notice     = lipgloss.Color("#68FFD6")
	info       = lipgloss.Color("#5CB8FF")
	Info       = Mix(info, Muted, .45)
)

// Symbols.
const (
	Prompt      = "❯"
	Caret       = "▏"
	Cursor      = "▌"
	Alert       = "┃" // next to a line that needs attention, so colour is not the only sign
	Dot         = "●"
	EmptyDot    = "○"
	Tick        = "▪"
	Missing     = "·"
	Paused      = "‖"
	Descending  = "↓"
	Ascending   = "↑"
	MoreLeft    = "←"
	MoreRight   = "→"
	Ellipsis    = "…"
	RuleOn      = "━"
	Rule        = "─"
	Side        = "│"
	TopLeft     = "╭"
	TopRight    = "╮"
	BottomLeft  = "╰"
	BottomRight = "╯"
)

// Motion.
const (
	Flash   = 500 * time.Millisecond  // a new pill
	Glow    = 900 * time.Millisecond  // a new row
	Light   = 1200 * time.Millisecond // the dot of a tab
	Message = 2200 * time.Millisecond

	GrowSpeed   = 16.0
	GrowDamping = .85
)

// Mix goes from one colour to another, for part 0 to 1.
func Mix(from, to color.Color, part float64) color.Color {
	part = max(0, min(1, part))
	r1, g1, b1, _ := from.RGBA()
	r2, g2, b2, _ := to.RGBA()
	between := func(x, y uint32) uint8 { return uint8((float64(x)*(1-part) + float64(y)*part) / 257) }
	return color.RGBA{between(r1, r2), between(g1, g2), between(b1, b2), 255}
}

// FocusGradient runs along the border of what has the focus.
func FocusGradient(width int) []color.Color { return lipgloss.Blend1D(max(2, width), Accent, Focus) }

// BrandGradient is for the name of the app.
func BrandGradient(width int) []color.Color {
	return lipgloss.Blend1D(max(2, width), AccentSoft, Focus)
}

// ChartGradient runs along the bars of a chart.
func ChartGradient(width int) []color.Color {
	return lipgloss.Blend1D(max(2, width), Accent, AccentSoft)
}
