package query

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestReadsTypedFilters(t *testing.T) {
	t.Run("sloppy typing", func(t *testing.T) {
		// 🎬 Given fields with capitals in their names
		log := oneOfEach(t)

		// ⚡ When someone types a filter sloppily, with other capitals and with spaces or
		//    without them
		filters := typed(t, log, "responseTime>=30", "responsetime >= 30", "  RESPONSETIME   >=30 ")

		// 🎯 Then it is still understood
		want := Filter{Field: "responseTime", Op: AtLeast, Value: "30"}
		assert.Equal(t, []Filter{want, want, want}, filters)
	})

	t.Run("no comparison", func(t *testing.T) {
		// 🎬 Given a field of each type
		log := oneOfEach(t)

		// ⚡ When someone types only the name of the field and a value
		filters := typed(t, log, "service checkout", "responseTime 30", "active true", "level error", "tags db", "time 15m")

		// 🎯 Then the field has to equal the value, a list has to have it as an item, and for
		//    the time it means that long ago until now
		assert.Equal(t, []Filter{
			{Field: "service", Op: Equals, Value: "checkout"},
			{Field: "responseTime", Op: Equals, Value: "30"},
			{Field: "active", Op: Equals, Value: "true"},
			{Field: "level", Op: Equals, Value: "error"},
			{Field: "tags", Op: Has, Value: "db"},
			{Field: "time", Op: Last, Value: "15m"},
		}, filters)
	})

	t.Run("a minus excludes", func(t *testing.T) {
		// 🎬 Given any filter that has an opposite
		log := oneOfEach(t)

		// ⚡ When someone types a minus in front of it
		filters := typed(t, log,
			"-service=auth", "-service~au", "-level>=warn", "-tags has db", "-timeout",
			"-responseTime>30", "-active=true")

		// 🎯 Then it asks for the opposite: the other side of a limit, or the other of true and
		//    false. Lines without the field are still not found by those two
		limit := Filter{Field: "responseTime", Op: AtMost, Value: "30"}
		const fast = 1 // the second line, which is not active
		notActive := Filter{Field: "active", Op: Equals, Value: "false"}
		assert.Equal(t, []Filter{
			{Field: "service", Op: IsNot, Value: "auth"},
			{Field: "service", Op: Lacks, Value: "au"},
			{Field: "level", Op: LessThan, Value: "warn"},
			{Field: "tags", Op: HasNot, Value: "db"},
			{Op: HasNot, Value: "timeout"},
			limit,
			notActive,
		}, filters)
		assert.Equal(t, []int{fast}, Find(log, Query{Filters: []Filter{limit}}))
		assert.Equal(t, []int{fast}, Find(log, Query{Filters: []Filter{notActive}}))
	})

	t.Run("a time without a date is today", func(t *testing.T) {
		// 🎬 Given that it is just after midnight for the user
		amsterdam := time.FixedZone("Amsterdam", 3600)
		log := oneOfEach(t)
		log.Now = time.Date(2026, 12, 27, 0, 10, 0, 0, amsterdam)

		// ⚡ When they ask for lines after a time late in the evening, first without a date and
		//    then with the date of yesterday
		filters := typed(t, log, "time after 23:50", "time after 2026-12-26 23:50")

		// 🎯 Then the first means that time today, never yesterday, and the second means
		//    yesterday, both on their own clock
		assert.Equal(t, []Filter{
			{Field: "time", Op: After, Value: "23:50", From: time.Date(2026, 12, 27, 23, 50, 0, 0, amsterdam)},
			{Field: "time", Op: After, Value: "2026-12-26 23:50", From: time.Date(2026, 12, 26, 23, 50, 0, 0, amsterdam)},
		}, filters)
	})
}

func TestExplainsWhatIsWrongWithAFilter(t *testing.T) {
	cases := []struct {
		name     string
		messages map[string]string // by what was typed
	}{
		{
			// 🎬 Given a field of each type
			// ⚡ When someone compares it with nothing, or with something that does not fit it,
			//    such as a word for a number
			// 🎯 Then they read what this field needs, with an example or the possible values
			name: "a value that does not fit the field",
			messages: map[string]string{
				"service=":          "service needs a value",
				"tags has":          "tags needs a value",
				"responseTime>=":    "responseTime needs a number, such as 30",
				"responseTime>fast": "responseTime needs a number, such as 30",
				"active=maybe":      "active is either true or false",
				"level>=loud":       "level is one of trace, debug, info, warn, error or fatal",
				"time after noon":   "time needs a time, such as 14:30 or 2026-12-31 14:30",
				"time last while":   "time needs how long ago, such as 30s, 15m or 2h",
			},
		},
		{
			// 🎬 Given a filter for the last few minutes, which has no opposite
			// ⚡ When someone tries to exclude it
			// 🎯 Then they read that this cannot be excluded
			name:     "nothing to exclude",
			messages: map[string]string{"-time last 15m": `"last 15m" cannot be excluded, use "time before" instead`},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			log := oneOfEach(t)
			for text, message := range tt.messages {
				_, err := Read(text, log.Summary, log.Now)

				assert.EqualError(t, err, message, "typed: %s", text)
			}
		})
	}
}
