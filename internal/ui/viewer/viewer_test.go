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

func TestTypingDoesNotWaitForTheCount(t *testing.T) {
	lines := []string{`{"service":"mail","n":1}`, `{"service":"mail","n":2}`, `{"service":"maps","n":3}`}

	t.Run("which comes after a pause", func(t *testing.T) {
		// 🎬 Given someone who is typing a filter
		u := use(t, lines...)
		u.press("/", "type:service~mai")
		during := u.m.typing.dropdown.Note

		// ⚡ When they stop for a moment
		u.pause()()

		// 🎯 Then only then the lines are counted
		assert.Equal(t, "… matches", during)
		assert.Equal(t, "2 matches", u.m.typing.dropdown.Note)
	})

	t.Run("and leaves out a count that is no longer about what was typed", func(t *testing.T) {
		// 🎬 Given a count that is still busy
		u := use(t, lines...)
		u.press("/", "type:service~mai")
		finish := u.pause()

		// ⚡ When someone types on before it is done
		u.press("backspace")
		finish()
		before := u.m.typing.dropdown.Note
		u.pause()()

		// 🎯 Then they only see the count for what is there now
		assert.Equal(t, "… matches", before)
		assert.Equal(t, "3 matches", u.m.typing.dropdown.Note)
	})

	t.Run("and keeps the count until new lines are counted too", func(t *testing.T) {
		// 🎬 Given someone who sees how many lines match
		u := use(t, lines...)
		u.press("/", "type:service~mai")
		u.pause()()

		// ⚡ When another line arrives
		finish := u.arrive(`{"service":"mail","n":4}`)
		before := u.m.typing.dropdown.Note
		finish()

		// 🎯 Then the number changes without going away first
		assert.Equal(t, "2 matches", before)
		assert.Equal(t, "3 matches", u.m.typing.dropdown.Note)
	})

	t.Run("and does the same for another suggestion than the first", func(t *testing.T) {
		// 🎬 Given someone who moved to the second suggestion, and sees its count
		u := use(t, lines...)
		u.press("/", "type:service=ma", "down")
		u.pause()()
		first := u.m.typing.dropdown.Note

		// ⚡ When another line arrives
		finish := u.arrive(`{"service":"maps","n":4}`)
		before := u.m.typing.dropdown.Note
		finish()

		// 🎯 Then the number changes without going away first
		assert.Equal(t, []string{"1 match", "1 match", "2 matches"}, []string{first, before, u.m.typing.dropdown.Note})
	})
}

func TestScrollingKeepsUpWithTheFingers(t *testing.T) {
	var lines []string
	for i := range 200 {
		lines = append(lines, fmt.Sprintf(`{"n":%d}`, i))
	}
	flick := func(u user) {
		for range 20 {
			u.m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		}
	}

	t.Run("by drawing many moves at once", func(t *testing.T) {
		// 🎬 Given a list that already moves
		u := use(t, lines...)
		u.pause()
		u.m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		first := u.m.View().Content

		// ⚡ When a flick gives many moves before the next frame
		flick(u)
		during := u.m.View().Content
		u.m.Update(FrameMsg{})

		// 🎯 Then nothing is drawn until that frame, which has all of them
		assert.Equal(t, first, during)
		assert.NotEqual(t, first, u.m.View().Content)
		assert.Equal(t, 63, u.m.tabs.Open().Selected)
	})

	t.Run("and a key comes after all of them", func(t *testing.T) {
		// 🎬 Given a flick that is not drawn yet
		u := use(t, lines...)
		u.pause()
		flick(u)

		// ⚡ When someone presses a key before the next frame
		u.press("down")

		// 🎯 Then it goes on from where the flick ended
		assert.Equal(t, 61, u.m.tabs.Open().Selected)
	})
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

func TestHoldingAnArrowMovesFasterOverTheChart(t *testing.T) {
	const presses = 45
	cases := []struct {
		name  string
		every time.Duration // between two presses
		check func(t *testing.T, moved int)
	}{
		// 🎯 Then it gets faster, but it can still be stopped in time
		{"when it is held", 33 * time.Millisecond, func(t *testing.T, moved int) {
			assert.Greater(t, moved, 2*presses)
			assert.Less(t, moved, 4*presses)
		}},
		// 🎯 Then it gets faster too
		{"when a slow keyboard holds it for longer", 90 * time.Millisecond, func(t *testing.T, moved int) { assert.Greater(t, moved, 4*presses) }},
		// 🎯 Then each press is one step
		{"but not when it is pressed many times", 200 * time.Millisecond, func(t *testing.T, moved int) { assert.Equal(t, presses, moved) }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			// 🎬 Given someone at the end of a wide chart
			u := use(t, `{"time":"2026-12-27T14:00:00Z","msg":"a"}`, `{"time":"2026-12-27T14:10:00Z","msg":"b"}`)
			u.m.Update(tea.WindowSizeMsg{Width: 400, Height: 40})
			u.press("h")
			start := u.m.brush.to

			// ⚡ When the same arrow comes in many times
			for range presses {
				*u.now = u.now.Add(tt.every)
				u.press("left")
			}
			tt.check(t, start-u.m.brush.to)

			// 🎯 Then the other arrow starts slowly again, to go back a bit
			before := u.m.brush.to
			*u.now = u.now.Add(tt.every)
			u.press("right")
			assert.Equal(t, before+1, u.m.brush.to)
		})
	}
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

// user looks at a log on a clock that stands still, except while they pause.
type user struct {
	m      *Model
	schema *schema.Schema
	now    *time.Time
}

func use(t *testing.T, lines ...string) user {
	t.Helper()
	now := time.Date(2026, 12, 27, 17, 0, 0, 0, time.UTC)
	u := user{New("app.log", func() time.Time { return now }), schema.New(), &now}
	u.m.Update(tea.WindowSizeMsg{Width: 150, Height: 42})
	if len(lines) > 0 {
		u.arrive(lines...)
	}
	return u
}

// pause gives a function that lets what started in the background finish.
func (u user) pause() (finish func()) {
	*u.now = u.now.Add(time.Second)
	return u.send(FrameMsg{})
}

func (u user) send(msg tea.Msg) (finish func()) {
	_, cmd := u.m.Update(msg)
	return func() {
		if cmd != nil {
			u.finish(cmd())
		}
	}
}

func (u user) finish(msg tea.Msg) {
	if several, ok := msg.(tea.BatchMsg); ok {
		for _, cmd := range several {
			u.finish(cmd())
		}
		return
	}
	u.m.Update(msg)
}

func (u user) arrive(lines ...string) (finish func()) { return u.arriveIn("app.log", lines...) }

func (u user) arriveIn(file string, lines ...string) (finish func()) {
	var a tabs.Arrival
	for _, line := range lines {
		record, _ := u.schema.File(file).Add([]byte(line))
		a.Lines = append(a.Lines, query.Line{File: file, Record: record})
	}
	a.Summary, a.Layout = u.schema.Summary(10), u.schema.Layout()
	arrived := u.send(ArrivedMsg{Arrival: a})
	u.m.refresh()
	shown := u.send(FrameMsg{})
	return func() { arrived(); shown() }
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
