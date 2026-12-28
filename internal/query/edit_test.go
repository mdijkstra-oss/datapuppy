package query

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const editLine = `{"time":"2026-12-27T14:00:00Z","level":"info","msg":"said \"hi\"","age":30,"active":true,"tags":["new"],"note":" x "}`

func TestKnowsHowFarSomeoneIs(t *testing.T) {
	log := logOf(t, editLine)
	cases := map[string]struct {
		field string
		op    Op
		rest  string
	}{
		// 🎬 Given a log with a field called age
		// ⚡ When someone has typed this much
		// 🎯 Then only what can no longer change is settled
		"ag":        {"", "", "ag"},
		"age":       {"", "", "age"},
		"age ":      {"age", "", ""},
		"age>":      {"age", "", ">"},
		"age>=":     {"age", AtLeast, ""},
		"age > ":    {"age", MoreThan, ""},
		"-age>=3":   {"age", AtLeast, "3"},
		"time last": {"time", Last, ""},
		"zebra":     {"", "", "zebra"},
	}
	for text, want := range cases {
		t.Run(text, func(t *testing.T) {
			typed := SoFar(text, log.Summary)
			assert.Equal(t, want.field, typed.Field.Name)
			assert.Equal(t, want.op, typed.Op)
			assert.Equal(t, want.rest, typed.Rest)
			assert.Equal(t, text[0] == '-', typed.Excluded)
		})
	}
}

func TestFiltersCanBeEdited(t *testing.T) {
	log := logOf(t, editLine)
	for _, text := range []string{"age>=30", "active=true", "time after 14:30", "time last 5m", "timeout", "-timeout", "-age=3", `note=" x "`, "tags=new"} {
		t.Run(text, func(t *testing.T) {
			// 🎬 Given a filter
			filter := typed(t, log, text)[0]

			// ⚡ When someone edits it, and changes nothing
			again, err := Read(filter.Text(), log.Summary, now)

			// 🎯 Then it is still the same
			require.NoError(t, err)
			assert.Equal(t, filter, again)
		})
	}

	// 🎬 Given a period, 🎯 then it has no opposite
	_, ok := InPeriod(now, now.Add(time.Hour)).Opposite(log.Summary)
	assert.False(t, ok)
}

func TestFiltersOnWhatALineHas(t *testing.T) {
	// 🎬 Given a line with values of every type
	log := logOf(t, editLine, `{"level":"warn","msg":"other","age":31,"active":false,"tags":["old"],"note":"y"}`)

	for _, field := range []string{"level", "msg", "age", "active", "tags", "note"} {
		t.Run(field, func(t *testing.T) {
			// ⚡ When someone wants only lines with the same value
			filter, ok := SameAs(log.Lines[0], field, log.Summary)

			// 🎯 Then they find that line, and not the other one
			require.True(t, ok)
			assert.Equal(t, []int{0}, Find(log, Query{Filters: []Filter{filter}}))
		})
	}

	// 🎯 And a time, a list of objects, or something the line does not have, can't be used
	log = logOf(t, `{"time":"2026-12-27T14:00:00Z","items":[{"id":1}]}`)
	for _, field := range []string{"time", "items", "zebra"} {
		_, ok := SameAs(log.Lines[0], field, log.Summary)
		assert.False(t, ok, field)
	}
}
