package viewer

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every key means the same in each part of the app, except while typing.

func TestSpaceShowsAndHidesAColumn(t *testing.T) {
	for name, keys := range map[string][]string{"in the list of columns": {"c", "type:zone"}, "in an event": {"enter", "end"}} {
		t.Run(name, func(t *testing.T) {
			// 🎬 Given someone who selected a field
			u := use(t, manyFields...)
			u.press(keys...)
			before := u.m.tabs.Open().Columns

			// ⚡ When they press space, and then again
			u.press("space")
			after := u.m.tabs.Open().Columns
			u.press("space")

			// 🎯 Then its column comes or goes, and then it is as it was
			assert.NotEqual(t, before, after)
			assert.ElementsMatch(t, before, u.m.tabs.Open().Columns)
			assert.False(t, u.m.tabs.Paused())
		})
	}
}

func TestEnterFiltersOnAField(t *testing.T) {
	t.Run("in an event, on its value", func(t *testing.T) {
		u := use(t, manyFields...)
		u.press("enter", "end", "enter")
		assert.Equal(t, []string{"zone = z"}, u.filters())
	})

	t.Run("in the list of columns, on a value to type", func(t *testing.T) {
		u := use(t, manyFields...)
		u.press("c", "type:zone", "enter", "type:=z", "enter")
		assert.Equal(t, []string{"zone = z"}, u.filters())
	})
}

func TestCOpensTheListOfColumns(t *testing.T) {
	// 🎬 Given someone who selected a field of an event
	u := use(t, manyFields...)
	u.press("enter", "end")

	// ⚡ When they press the same key as in the table
	u.press("c")

	// 🎯 Then the same list opens, at that field
	require.Equal(t, onColumns, u.m.focus)
	assert.Equal(t, "zone", u.m.picker.names()[u.m.picker.selected])
}

func TestEscGoesBackToWhereSomeoneWas(t *testing.T) {
	for _, from := range []focus{onTable, onDetails} {
		for name, key := range map[string]string{"filter": "/", "columns": "c", "chart": "h", "name": "r", "keys": "?"} {
			t.Run(name, func(t *testing.T) {
				u := use(t, `{"time":"2026-12-27T14:00:00Z","a":1}`, `{"time":"2026-12-27T15:00:00Z","a":2}`)
				if from == onDetails {
					u.press("enter")
				}
				u.press(key)
				require.NotEqual(t, from, u.m.focus)
				u.press("esc")
				assert.Equal(t, from, u.m.focus)
			})
		}
	}
}

func TestQQuitsUnlessSomeoneTypes(t *testing.T) {
	quits := func(keys ...string) bool {
		u := use(t, `{"time":"2026-12-27T14:00:00Z","a":1}`, `{"time":"2026-12-27T15:00:00Z","a":2}`)
		u.press(keys...)
		cmd := u.m.key(tea.KeyPressMsg{Code: 'q', Text: "q"})
		return cmd != nil && cmd() == tea.Quit()
	}
	assert.True(t, quits(), "in the table")
	assert.True(t, quits("enter"), "in an event")
	assert.True(t, quits("h"), "on the chart")
	assert.True(t, quits("?"), "in the list of keys")
	assert.False(t, quits("/"), "in the filter bar")
	assert.False(t, quits("c"), "in the list of columns")
	assert.False(t, quits("r"), "in the name of a tab")
}

func TestPPauses(t *testing.T) {
	for name, keys := range map[string][]string{"in the table": nil, "in an event": {"enter"}} {
		t.Run(name, func(t *testing.T) {
			u := use(t, manyFields...)
			u.press(append(keys, "p")...)
			assert.True(t, u.m.tabs.Paused())
		})
	}
}

func TestMovesInWhatHasTheFocus(t *testing.T) {
	// 🎬 Given an open event
	u := use(t, manyFields...)
	u.press("enter")

	// ⚡ When someone goes to the end, and back to the start
	u.press("end")
	last := u.m.field
	u.press("home")

	// 🎯 Then they moved through its fields, and it is still the same event
	assert.Equal(t, 2, last)
	assert.Zero(t, u.m.field)
	assert.Zero(t, u.m.tabs.Open().Selected)
}

func TestSSortsByWhatIsSelected(t *testing.T) {
	// 🎬 Given someone who selected a field of an event
	u := use(t, manyFields...)
	u.press("enter", "end")
	line := u.m.tabs.Text()

	// ⚡ When they sort
	u.press("s")

	// 🎯 Then it sorts by that field, and the event stays open
	assert.Equal(t, "zone", u.m.tabs.Open().Query.Sort)
	assert.Equal(t, line, u.m.tabs.Text())
	assert.Equal(t, onDetails, u.m.focus)
}

func TestBackspaceRemovesAFilter(t *testing.T) {
	for name, keys := range map[string][]string{"in the filter bar": {"/", "left"}, "when nothing matches": nil} {
		t.Run(name, func(t *testing.T) {
			u := use(t, manyFields...)
			u.press("/", "type:zebra", "enter", "esc")
			u.press(append(keys, "backspace")...)
			assert.Empty(t, u.filters())
		})
	}
}

var manyFields = []string{`{"app":"a","part":"p","zone":"y"}`, `{"app":"a","part":"p","zone":"z"}`}
