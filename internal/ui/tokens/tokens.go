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
	Background  color.Color
	Panel       color.Color
	Selected    color.Color
	SelectedDim color.Color // selected, while the focus is elsewhere
	Line        color.Color
	Tag         color.Color // behind the name of a filter
	Ghost       color.Color // where a chart has nothing
)

// Text, from weak to strong.
var (
	Faint    color.Color
	Muted    color.Color
	Text     color.Color
	Bright   color.Color
	OnAccent color.Color // on a strong colour, such as Accent
)

// Meaning.
var (
	Accent     color.Color
	AccentSoft color.Color
	Focus      color.Color
	Danger     color.Color
	Warning    color.Color
	Success    color.Color
	Notice     color.Color
	Info       color.Color
)

// Shade makes a colour deeper, so that OnAccent can be read on it.
var Shade color.Color

func init() { UseLight(false) }

// UseLight chooses the colours for a light or a dark terminal. They are those of
// Catppuccin: Latte and Mocha. Some of Latte are too pale for text, so those are
// made deeper.
func UseLight(light bool) {
	c := lipgloss.LightDark(!light)
	pick := func(latte, mocha string) color.Color { return c(lipgloss.Color(latte), lipgloss.Color(mocha)) }
	deeper := func(latte string, part float64, mocha string) color.Color {
		return c(Mix(lipgloss.Color(latte), color.Black, part), lipgloss.Color(mocha))
	}

	Background = pick("#EFF1F5", "#1E1E2E")
	Panel = pick("#E6E9EF", "#181825")
	Selected = pick("#CCD0DA", "#313244")
	SelectedDim = pick("#DCE0E8", "#282838")
	Line = pick("#ACB0BE", "#585B70")
	Tag = pick("#CCD0DA", "#313244")
	Ghost = pick("#CCD0DA", "#313244")

	Faint = deeper("#6C6F85", .25, "#9399B2")
	Muted = deeper("#5C5F77", .15, "#A6ADC8")
	Text = pick("#4C4F69", "#CDD6F4")
	Bright = deeper("#4C4F69", .5, "#FFFFFF")
	OnAccent, Shade = pick("#FFFFFF", "#11111B"), pick("#4C4F69", "#1E1E2E")

	Accent = pick("#8839EF", "#CBA6F7")
	AccentSoft = deeper("#1E66F5", .25, "#B4BEFE")
	Focus = deeper("#EA76CB", .5, "#F5C2E7")
	Danger = deeper("#D20F39", .15, "#F38BA8")
	Warning = deeper("#DF8E1D", .5, "#F9E2AF")
	Success = deeper("#40A02B", .45, "#A6E3A1")
	Notice = deeper("#179299", .4, "#94E2D5")
	Info = deeper("#1E66F5", .3, "#89B4FA")
}

// Dog is a colour of the terminal itself, so that it suits a light and a dark one
// where the app has not found out which it is.
var Dog color.Color = lipgloss.Yellow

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
	NewLine     = "↵"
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
	Flash   = 500 * time.Millisecond // a new pill
	Message = 2200 * time.Millisecond

	TypingPause = 150 * time.Millisecond // before counting what matches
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
