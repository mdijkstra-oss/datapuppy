package screens

import (
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

// Spot is a kind of place on the screen that can be clicked.
type Spot int

const (
	Nowhere Spot = iota
	Outside      // of what is in front of everything
	InFront      // in there, but not on something
	OnState
	OnTab
	OnFilters
	OnPill
	OnOption
	OnChart
	OnHeading
	OnMore // columns, At is -1 for the left and 1 for the right
	OnNewAbove
	OnNewBelow
	OnRow
	OnEmpty // At is the line of what is there instead of rows
	OnField
	OnTick // of a field, for its column
	OnItem
	OnKey
)

// Hit is what is at a place on the screen.
type Hit struct {
	Spot Spot
	At   int    // which one, such as the third of the visible rows
	Key  string // for OnKey
}

// At gives what someone points at.
func (s Log) At(x, y int) Hit {
	s, l := s.sized()
	if l.TooSmall {
		return Hit{}
	}
	front, key := s.inFrontAt(l, x, y), ""
	x -= screenMargin
	if y == s.Height-1 {
		key = s.Keys.At(x)
	}
	switch {
	case key != "" && (front.Spot == Nowhere || front.Spot == Outside):
		return Hit{Spot: OnKey, Key: key}
	case front.Spot != Nowhere:
		return front
	}
	return s.behindAt(l, x, y)
}

func (s Log) behindAt(l Layout, x, y int) Hit {
	switch {
	case x < 0 || x >= l.Width:
	case y < l.chartY:
		return s.topAt(x, y)
	case y < l.tableY:
		if y <= l.chartY+l.ChartHeight {
			return Hit{Spot: OnChart, At: x}
		}
	case y == s.Height-2:
		if !l.HidesTable && s.Table.IsUnder(x) {
			return Hit{Spot: OnNewBelow}
		}
	case x < l.TableWidth && !l.HidesTable:
		return s.tableAt(x, y-l.tableY)
	case s.Details != nil:
		return s.detailsAt(l, x, y-l.tableY)
	}
	return Hit{}
}

// ChartAt gives the bar below or above this place, also next to the chart.
func (s Log) ChartAt(x int) int { return max(0, min(x-screenMargin, len(s.Chart.Bars)-1)) }

// which gives nothing for -1.
func which(spot Spot, at int) Hit {
	if at < 0 {
		return Hit{}
	}
	return Hit{Spot: spot, At: at}
}

func (s Log) inFrontAt(l Layout, x, y int) Hit {
	if s.Help != nil {
		return Hit{Spot: Outside} // there is nothing to click in it
	}
	if s.Picker != nil {
		picker, layer := s.picker(l)
		if !isOn(layer, x, y) {
			return Hit{Spot: Outside}
		}
		if at := picker.At(y - layer.Y); at >= 0 {
			return Hit{Spot: OnItem, At: at}
		}
		return Hit{Spot: InFront}
	}
	left, top, ok := s.dropdownPlace()
	if !ok || !isOn(components.Layer{View: s.Dropdown.View(), X: left, Y: top}, x, y) {
		return Hit{}
	}
	if at := s.Dropdown.At(y - top); at >= 0 {
		return Hit{Spot: OnOption, At: at}
	}
	return Hit{Spot: InFront}
}

func isOn(layer components.Layer, x, y int) bool {
	first, _, _ := strings.Cut(layer.View, "\n")
	return x >= layer.X && x < layer.X+components.Width(first) && y >= layer.Y && y <= layer.Y+strings.Count(layer.View, "\n")
}

func (s Log) topAt(x, y int) Hit {
	switch {
	case y == headerY && s.Header.IsState(x):
		return Hit{Spot: OnState}
	case y == tabsY:
		return which(OnTab, s.Tabs.At(x))
	case y >= filtersY:
		if pill := s.Filters.At(x, y-filtersY); pill >= 0 {
			return Hit{Spot: OnPill, At: pill}
		}
		return Hit{Spot: OnFilters}
	}
	return Hit{}
}

func (s Log) detailsAt(l Layout, x, y int) Hit {
	if !l.HidesTable {
		x -= l.TableWidth + 1
	}
	if s.Details.IsTick(x) {
		return which(OnTick, s.Details.At(y))
	}
	return which(OnField, s.Details.At(y))
}

// tableAt counts from the heading.
func (s Log) tableAt(x, y int) Hit {
	switch row := y - 1; {
	case y > 0 && row < len(s.Table.Rows):
		return Hit{Spot: OnRow, At: row}
	case y > 0 && len(s.Table.Rows) == 0:
		return which(OnEmpty, s.Table.EmptyAt(row))
	case y > 0:
	case s.Table.IsBadge(x):
		return Hit{Spot: OnNewAbove}
	case s.Table.MoreAt(x) != 0:
		return Hit{Spot: OnMore, At: s.Table.MoreAt(x)}
	default:
		return which(OnHeading, s.Table.HeadingAt(x))
	}
	return Hit{}
}
