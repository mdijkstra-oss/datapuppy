package viewer

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Everything can be done with the mouse alone.

func TestFiltersWithOnlyTheMouse(t *testing.T) {
	// 🎬 Given a log of two services
	u := use(t, twoServices()...)

	// ⚡ When someone clicks through the suggestions
	u.click("to filter")
	u.click("service   ")
	u.click("=")
	u.click("mail   ")

	// 🎯 Then only the lines of that service are left
	assert.Equal(t, []string{"service = mail"}, u.filters())
}

func TestASecondClickOpens(t *testing.T) {
	t.Run("a line", func(t *testing.T) {
		// 🎬 Given someone who clicked on a line
		u := use(t, twoServices()...)
		u.click("message 3")
		require.False(t, u.m.details)

		// ⚡ When they click on it again
		u.click("message 3")

		// 🎯 Then it opens
		assert.True(t, u.m.details)
		assert.Equal(t, onDetails, u.m.focus)
	})

	t.Run("a field, which filters on it", func(t *testing.T) {
		// 🎬 Given an open line, with another field selected
		u := use(t, twoServices()...)
		u.press("enter")
		x, y := u.find("event", 0)
		_, row := u.find("n   ", y+1)
		x += len("event") // in the field, and not on its tick

		// ⚡ When they click twice on that field
		u.clickAt(x, row)
		before := u.filters()
		u.clickAt(x, row)

		// 🎯 Then only the second click filters
		assert.Empty(t, before)
		assert.Equal(t, []string{"n = 9"}, u.filters())
	})

	t.Run("a filter, to edit it", func(t *testing.T) {
		// 🎬 Given two filters
		u := use(t, twoServices()...)
		u.press("/", "type:service=mail", "enter", "type:n>2", "enter", "esc")

		// ⚡ When someone clicks twice on the first one
		u.click("service =")
		before := u.filters()
		u.click("service =")

		// 🎯 Then they can change it
		assert.Len(t, before, 2)
		assert.Equal(t, "service = mail", u.m.typing.text)
	})
}

func TestClicksOnAnotherFilterWhileEditingOne(t *testing.T) {
	// 🎬 Given someone who is editing the first of two filters
	u := use(t, twoServices()...)
	u.press("/", "type:service=mail", "enter", "type:n>2", "enter", "left", "left", "enter")
	require.Len(t, u.filters(), 1)

	// ⚡ When they click on the other one
	_, tabs := u.find("n > 2", 0)
	x, y := u.find("n >", tabs+1)
	u.clickAt(x, y)

	// 🎯 Then the first is back, and the other is selected
	require.Equal(t, []string{"service = mail", "n > 2"}, u.filters())
	assert.Equal(t, 1, u.m.typing.pill)
}

func TestSelectsATimeRangeByDragging(t *testing.T) {
	var lines []string
	for minute := range 30 {
		lines = append(lines, fmt.Sprintf(`{"time":"2026-12-27T14:%02d:00Z","msg":"a"}`, minute))
	}

	for name, to := range map[string]int{"to the right": 90, "to the left": 10, "and off the screen": -20} {
		t.Run(name, func(t *testing.T) {
			// 🎬 Given a chart
			u := use(t, lines...)
			_, chart := u.find("14:00", 0)

			// ⚡ When someone drags over it, and ends somewhere else
			u.clickAt(50, chart-1)
			u.m.Update(tea.MouseMotionMsg{X: to, Y: chart + 9, Button: tea.MouseLeft})
			u.m.Update(tea.MouseReleaseMsg{X: to, Y: chart + 9})

			// 🎯 Then it filters on that period
			require.Len(t, u.filters(), 1)
			assert.Contains(t, u.filters()[0], "time")
			assert.Less(t, len(u.m.tabs.Open().Places), len(lines))
			assert.NotEmpty(t, u.m.tabs.Open().Places)
			assert.Equal(t, onTable, u.m.focus)
		})
	}

	t.Run("but not with one click", func(t *testing.T) {
		// 🎬 Given a chart
		u := use(t, lines...)
		_, chart := u.find("14:00", 0)

		// ⚡ When someone clicks on it, and moves the mouse after that
		u.clickAt(50, chart-1)
		u.m.Update(tea.MouseReleaseMsg{X: 50, Y: chart - 1})
		u.m.Update(tea.MouseMotionMsg{X: 90, Y: chart - 1})

		// 🎯 Then there is no filter yet, and the keys go on from there
		assert.Empty(t, u.filters())
		assert.Equal(t, onChart, u.m.focus)
		assert.Equal(t, u.m.brush.from, u.m.brush.to)
	})
}

func TestSortsByTheHeadingThatIsClicked(t *testing.T) {
	// 🎬 Given a log of two services
	u := use(t, twoServices()...)

	// ⚡ When someone clicks on its heading, and again
	u.click("service ")
	first := u.m.tabs.Open().Query
	u.click("service ")
	second := u.m.tabs.Open().Query

	// 🎯 Then it sorts by that column, and then the other way around
	assert.Equal(t, "service", first.Sort)
	assert.False(t, first.Ascending)
	assert.True(t, second.Ascending)
}

func TestHintsWorkLikeTheirKeys(t *testing.T) {
	// 🎬 Given an open line
	u := use(t, twoServices()...)
	u.click("enter open")
	require.Equal(t, onDetails, u.m.focus)

	// ⚡ When someone clicks on one of two arrows
	x, y := u.find("↑↓ field", 0)
	u.clickAt(x+1, y)

	// 🎯 Then only that one is pressed, and esc goes back
	assert.Equal(t, 1, u.m.field)
	u.clickAt(x, y)
	assert.Equal(t, 0, u.m.field)
	u.click("esc back")
	assert.False(t, u.m.details)
}

func TestChoosesColumnsWithTheMouse(t *testing.T) {
	// 🎬 Given the list of columns
	u := use(t, manyFields...)
	u.click("c columns")
	before := u.m.tabs.Open().Columns
	name := u.m.picker.names()[1]
	_, top := u.find("type to find a field", 0)
	x, y := u.find(name, top)

	// ⚡ When someone clicks on one, and then next to the list
	u.clickAt(x, y)
	after := u.m.tabs.Open().Columns
	u.clickAt(1, 1)

	// 🎯 Then that column comes or goes, and the list closes
	assert.NotEqual(t, before, after)
	assert.Equal(t, onTable, u.m.focus)
}

func TestTogglesAColumnWithTheTickOfItsField(t *testing.T) {
	for name, width := range map[string]int{"next to the table": 150, "over the table": 80} {
		t.Run(name, func(t *testing.T) {
			// 🎬 Given an open line
			u := use(t, manyFields...)
			u.m.Update(tea.WindowSizeMsg{Width: width, Height: 42})
			u.press("enter")
			before := u.m.tabs.Open().Columns
			_, top := u.find("event", 0)
			x, y := u.find("zone", top+1)

			// ⚡ When someone clicks twice in front of the name of a field
			u.clickAt(x-2, y)
			after := u.m.tabs.Open().Columns
			picked, _ := u.m.pickedField()
			u.clickAt(x-2, y)

			// 🎯 Then its column comes or goes, and then the other way around, without a filter
			assert.Equal(t, "zone", picked)
			assert.NotEqual(t, slices.Contains(before, "zone"), slices.Contains(after, "zone"))
			assert.ElementsMatch(t, before, u.m.tabs.Open().Columns)
			assert.Empty(t, u.filters())
		})
	}
}

func TestBringsLinesBackWithTheMouse(t *testing.T) {
	// 🎬 Given two filters that match nothing together
	u := use(t, twoServices()...)
	u.press("/", "type:service=mail", "enter", "type:service!=mail", "enter", "esc")
	require.Empty(t, u.m.tabs.Open().Places)

	// ⚡ When someone clicks on what one of them hides
	_, y := u.find("Without this one", 0)
	x, _ := u.find("service ≠", y)
	u.clickAt(x, y+2)

	// 🎯 Then that filter is gone
	assert.Equal(t, []string{"service = mail"}, u.filters())
	assert.NotEmpty(t, u.m.tabs.Open().Places)
}

func TestEverySpotCanBeClicked(t *testing.T) {
	places := map[string][]string{
		"the list": {}, "an event": {"enter"}, "typing": {"/"}, "a value": {"/", "type:service="}, "a number": {"/", "type:n>"},
		"a filter": {"/", "type:service=mail", "enter", "left"}, "the chart": {"h"}, "columns": {"c"}, "keys": {"?"}, "a name": {"r"},
		"nothing found": {"/", "type:zebra", "enter", "enter"}, "two tabs": {"n", "esc"},
	}
	for name, keys := range places {
		for _, size := range []tea.WindowSizeMsg{{Width: 150, Height: 42}, {Width: 64, Height: 18}, {Width: 20, Height: 5}} {
			t.Run(fmt.Sprintf("%s at %dx%d", name, size.Width, size.Height), func(t *testing.T) {
				for y := 0; y < size.Height; y += 5 {
					// 🎬 Given this screen
					u := use(t, twoServices()...)
					u.m.Update(size)
					u.press(keys...)

					// ⚡ When someone clicks somewhere on it
					// 🎯 Then nothing breaks
					x := y * 11 % size.Width
					u.clickAt(x, y)
					u.m.Update(tea.MouseReleaseMsg{X: x, Y: y})
					_ = u.m.View()
				}
			})
		}
	}
}

func twoServices() []string {
	var lines []string
	for i := range 10 {
		lines = append(lines, fmt.Sprintf(`{"time":"2026-12-27T14:%02d:00Z","level":"info","msg":"message %d","service":"%s","n":%d}`, i, i, []string{"mail", "auth"}[i%2], i))
	}
	return lines
}

// click is on the first place where this text is on the screen.
func (u user) click(text string) {
	x, y := u.find(text, 0)
	u.clickAt(x+strings.IndexFunc(text, func(r rune) bool { return r != ' ' }), y)
}

func (u user) clickAt(x, y int) { u.m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}) }

func (u user) find(text string, from int) (x, y int) {
	screen := ansi.Strip(u.m.View().Content)
	for y, line := range strings.Split(screen, "\n") {
		if before, _, ok := strings.Cut(line, text); ok && y >= from {
			return ansi.StringWidth(before), y
		}
	}
	panic(fmt.Sprintf("%q is not on the screen:\n%s", text, screen))
}
