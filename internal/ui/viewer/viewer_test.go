package viewer

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
	"github.com/mdijkstra-oss/datapuppy/internal/tabs"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

func TestThePickedColumnStaysPicked(t *testing.T) {
	line := func(i int) string {
		return fmt.Sprintf(`{"service":"s%d","status":%d,"region":"r%d","user_id":%d}`, i%2, 200+i%3, i%3, i)
	}
	t.Run("when a column comes in front of it", func(t *testing.T) {
		// 🎬 Given someone who picked the status column
		u := use(t, line(1), line(2), line(3), line(4))
		for u.m.allColumns()[u.m.pickedColumn()] != "status" {
			u.press("right")
		}

		// ⚡ When a filter adds a column in front, and they sort
		u.press("/", "type:user_id>=2", "enter", "enter", "s")

		// 🎯 Then it still sorts by the status
		assert.Equal(t, "status", u.m.tabs.Open().Query.Sort)
	})

	t.Run("until it goes away", func(t *testing.T) {
		// 🎬 Given someone who picked the last column, which is there because of a filter
		u := use(t, line(1), line(2), line(3), line(4))
		u.press("/", "type:user_id>=2", "enter", "enter")
		for u.m.allColumns()[u.m.pickedColumn()] != "user_id" {
			u.press("right")
		}

		// ⚡ When they remove that filter, and sort
		u.press("/", "left", "backspace", "esc", "esc", "s")

		// 🎯 Then it sorts by the time, as that is the first column
		assert.Equal(t, "time", u.m.tabs.Open().Query.Sort)
	})
}

func TestTakesWhatWasTypedInFull(t *testing.T) {
	// 🎬 Given longer names and values that come first, because they are more common
	lines := slices.Repeat([]string{`{"user_id":7,"user":"bobby","service":"auth-service"}`}, 3)
	lines = append(lines, `{"user_id":8,"user":"bob","service":"auth"}`)
	for typed, want := range map[string]string{
		"user=bob": "user = bob", "service=auth": "service = auth", "service!=auth": "service != auth",
	} {
		t.Run(typed, func(t *testing.T) {
			// ⚡ When someone types a shorter one in full
			u := use(t, lines...)
			u.press("/", "type:"+typed, "enter")

			// 🎯 Then they get that one
			assert.Equal(t, []string{want}, u.filters())
		})
	}
}

func TestNewLinesDoNotChangeTheChoice(t *testing.T) {
	// 🎬 Given someone who went down to the third value in the dropdown
	u := use(t, `{"service":"a"}`, `{"service":"a"}`, `{"service":"a"}`, `{"service":"b"}`, `{"service":"b"}`, `{"service":"c"}`)
	u.press("/", "type:service=", "down", "down")

	// ⚡ When a line arrives before they accept it
	u.arrive(`{"service":"a"}`)
	u.press("enter")

	// 🎯 Then they get the value they chose
	assert.Equal(t, []string{"service = c"}, u.filters())
}

func TestClickingAwayKeepsTheFilterThatWasEdited(t *testing.T) {
	// 🎬 Given someone who is editing a filter
	u := use(t, `{"service":"mail","n":1}`, `{"service":"auth","n":2}`, `{"service":"mail","n":3}`)
	u.press("/", "type:service=mail", "enter", "left", "enter")
	require.Empty(t, u.filters())

	// ⚡ When they click on the tab
	u.clickTab()

	// 🎯 Then the filter is as it was
	assert.Equal(t, []string{"service = mail"}, u.filters())
	assert.Equal(t, onTable, u.m.focus)
}

func TestTheSelectedPeriodStaysTheSame(t *testing.T) {
	// 🎬 Given someone who is selecting a period on the chart
	u := use(t, `{"time":"2026-12-27T14:00:00Z","msg":"a"}`, `{"time":"2026-12-27T14:10:00Z","msg":"b"}`)
	u.press("h", "space", "left", "left")
	period := u.m.selectedRange().Label

	// ⚡ When a much later line arrives, and they accept the period
	u.arrive(`{"time":"2026-12-27T16:59:00Z","msg":"c"}`)
	during := u.m.selectedRange().Label
	u.press("enter")

	// 🎯 Then it is still the period that they selected
	assert.Equal(t, period, during)
	assert.Equal(t, period, u.m.tabs.Open().Query.Filters[0].Value)
}

func TestKeysGoToWhatIsVisible(t *testing.T) {
	t.Run("in a tab without matches", func(t *testing.T) {
		// 🎬 Given an open event, and another tab in which nothing matches
		u := use(t, `{"service":"mail"}`)
		u.press("n", "type:zebra", "enter", "enter", "1", "enter")
		require.Equal(t, onDetails, u.m.focus)

		// ⚡ When they go to that tab and press enter
		u.press("2", "enter")

		// 🎯 Then that removes the filter that is in the way
		assert.Empty(t, u.filters())
	})

	t.Run("in an event with fewer fields", func(t *testing.T) {
		// 🎬 Given someone at the last field of an event
		u := use(t, `{"a":"1"}`, `{"a":"1","b":"2","c":"3"}`)
		u.press("enter", "down", "down")

		// ⚡ When they go to an event that has only one field
		u.press("]")

		// 🎯 Then that one is selected
		assert.Zero(t, u.m.field)
	})
}

func TestLinesOfAValueStayInTheirPlace(t *testing.T) {
	// 🎬 Given an event with a value of several lines
	u := use(t, `{"stack":"one\ntwo\nthree"}`)
	height := strings.Count(u.m.View().Content, "\n")

	// ⚡ When someone filters on it, and then edits that filter
	u.press("enter", "enter", "esc")
	filtered := strings.Split(u.m.View().Content, "\n")
	u.press("/", "left", "enter")
	editing := strings.Count(u.m.View().Content, "\n")

	// 🎯 Then nothing on the screen moves down
	assert.Len(t, filtered, height+1)
	assert.Contains(t, filtered[4], "━")
	assert.Equal(t, height, editing)
}

func TestOnlyOffersColumnsThatAreNotThereYet(t *testing.T) {
	// 🎬 Given two files that each have their own names for the time, level and message
	u := use(t)
	u.arriveIn("a.log", slices.Repeat([]string{`{"time":"2026-12-27T14:00:00Z","level":"info","msg":"hello","n":1}`}, 3)...)
	u.arriveIn("b.log", slices.Repeat([]string{`{"ts":"2026-12-27T14:00:00Z","severity":"info","message":"hello","n":2}`}, 3)...)

	// ⚡ When someone wants to choose columns
	u.press("c")

	// 🎯 Then none of those names is offered
	assert.Equal(t, []string{"n"}, u.m.picker.names())
}

func TestSaysWhichFilesCantBeRead(t *testing.T) {
	// 🎬 Given an open folder
	u := use(t, `{"msg":"hello"}`)

	// ⚡ When two of its files can't be read
	u.m.Update(ArrivedMsg{Arrival: tabs.Arrival{CantRead: []string{"a.log: permission denied", "b.log: input/output error"}}})

	// 🎯 Then the header names the first one with the reason, and the lines stay
	assert.Equal(t, "can't read a.log: permission denied and 1 more", u.m.header().Note)
	assert.Equal(t, 1, u.m.tabs.Total())
}

func TestFollowsTheTerminal(t *testing.T) {
	t.Cleanup(func() { tokens.UseLight(false) })
	for name, background := range map[string]color.Color{"light": color.White, "dark": color.Black} {
		t.Run(name, func(t *testing.T) {
			// 🎬 Given the app in a terminal
			u := use(t, `{"msg":"hello"}`)

			// ⚡ When the terminal says what its background is
			u.m.Update(tea.BackgroundColorMsg{Color: background})

			// 🎯 Then the app is as light or dark as that
			assert.Equal(t, name == "dark", tea.BackgroundColorMsg{Color: u.m.View().BackgroundColor}.IsDark())
		})
	}
}

// user looks at a log on a clock that stands still.
type user struct {
	m      *Model
	schema *schema.Schema
}

func use(t *testing.T, lines ...string) user {
	t.Helper()
	now := time.Date(2026, 12, 27, 17, 0, 0, 0, time.UTC)
	u := user{New("app.log", func() time.Time { return now }), schema.New()}
	u.m.Update(tea.WindowSizeMsg{Width: 150, Height: 42})
	if len(lines) > 0 {
		u.arrive(lines...)
	}
	return u
}

func (u user) arrive(lines ...string) { u.arriveIn("app.log", lines...) }

func (u user) arriveIn(file string, lines ...string) {
	var a tabs.Arrival
	for _, line := range lines {
		record, _ := u.schema.File(file).Add([]byte(line))
		a.Lines = append(a.Lines, query.Line{File: file, Record: record})
		a.Texts = append(a.Texts, line)
	}
	a.Summary, a.Layout = u.schema.Summary(10), u.schema.Layout()
	u.m.Update(ArrivedMsg{Arrival: a})
	u.m.refresh()
}

func (u user) press(keys ...string) {
	codes := map[string]rune{
		"left": tea.KeyLeft, "right": tea.KeyRight, "down": tea.KeyDown, "enter": tea.KeyEnter,
		"esc": tea.KeyEscape, "backspace": tea.KeyBackspace, "home": tea.KeyHome, "end": tea.KeyEnd,
	}
	for _, key := range keys {
		text, isText := strings.CutPrefix(key, "type:")
		switch {
		case codes[key] != 0:
			u.m.Update(tea.KeyPressMsg{Code: codes[key]})
			continue
		case key == "space":
			text = " "
		case !isText:
			text = key
		}
		for _, letter := range text {
			u.m.Update(tea.KeyPressMsg{Code: letter, Text: string(letter)})
		}
	}
}

func (u user) clickTab() { u.m.Update(tea.MouseClickMsg{X: 5, Y: 3}) }

func (u user) filters() []string {
	var texts []string
	for _, f := range u.m.tabs.Open().Query.Filters {
		texts = append(texts, f.Text())
	}
	return texts
}
