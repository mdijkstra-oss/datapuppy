package query

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// oneOfEach has a field of each type.
func oneOfEach(t *testing.T) Log {
	t.Helper()
	return logOf(t,
		`{"time":"2026-12-27T14:00:00Z","level":"error","service":"checkout","responseTime":900,"active":true,"tags":["db"]}`,
		`{"time":"2026-12-27T14:00:01Z","level":"info","service":"auth","responseTime":20,"active":false,"tags":["cache"]}`,
		`{"time":"2026-12-27T14:00:02Z","level":"info","service":"auth","tags":["cache"]}`,
	)
}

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

func TestSuggestsWhatToTypeNext(t *testing.T) {
	t.Run("fields", func(t *testing.T) {
		// 🎬 Given fields that start with the typed text, and others that only contain it
		log := logOf(t, `{"page":"/cart","Age":41,"language":"nl","city":"Leiden"}`)

		// ⚡ When someone is typing the name of a field
		suggestions := Suggest("ag", log.Summary, log.Now)

		// 🎯 Then the ones that start with it come first, then the others, and last the
		//    option to search for the text everywhere
		assert.Equal(t, []Suggestion{
			{Text: "Age ", Label: "Age", Hint: "number"},
			{Text: "page ", Label: "page", Hint: "text"},
			{Text: "language ", Label: "language", Hint: "text"},
			{Text: `"ag"`, Label: `"ag"`, Hint: "search everywhere"},
		}, suggestions)
	})

	t.Run("comparisons", func(t *testing.T) {
		// 🎬 Given a field of each type
		log := oneOfEach(t)

		// ⚡ When someone has picked the field
		choices := map[string][]string{}
		for _, field := range []string{"responseTime", "service", "level", "active", "time", "tags"} {
			for _, s := range Suggest(field+" ", log.Summary, log.Now) {
				choices[field] = append(choices[field], s.Text+": "+s.Hint)
			}
		}

		// 🎯 Then they can choose from these. Number: equals, is not, more than, at least, less
		//    than, at most. Text: equals, is not, contains, does not contain. Level: equals,
		//    is not, at least. True or false: equals. Time: in the last, after, before.
		//    List: has, does not have
		assert.Equal(t, map[string][]string{
			"responseTime": {
				"responseTime = : equals", "responseTime != : is not", "responseTime > : more than",
				"responseTime >= : at least", "responseTime < : less than", "responseTime <= : at most",
			},
			"service": {"service = : equals", "service != : is not", "service ~ : contains", "service !~ : does not contain"},
			"level":   {"level = : equals", "level != : is not", "level >= : at least"},
			"active":  {"active = : equals"},
			"time":    {"time last : in the last", "time after : after", "time before : before"},
			"tags":    {"tags has : has", "tags !has : does not have"},
		}, choices)
	})

	t.Run("values", func(t *testing.T) {
		// 🎬 Given a field with text or with only a few different numbers, and a part of a value
		log := logOf(t,
			`{"service":"batch","status":200}`,
			`{"service":"batch","status":200}`,
			`{"service":"batch","status":200}`,
			`{"service":"charge","status":404}`,
			`{"service":"Checkout","status":500}`,
			`{"service":"Checkout","status":500}`,
			`{"service":"auth","status":302}`,
		)

		// ⚡ When someone is typing the value
		texts := Suggest("service = ch", log.Summary, log.Now)
		numbers := Suggest("status = 0", log.Summary, log.Now)

		// 🎯 Then they see the values that fit, also the rare ones, each with its number of
		//    lines. The ones that start with the typed text come first, then the most common
		assert.Equal(t, []Suggestion{
			{Text: "service = Checkout", Label: "Checkout", Lines: 2},
			{Text: "service = charge", Label: "charge", Lines: 1},
			{Text: "service = batch", Label: "batch", Lines: 3},
		}, texts)
		assert.Equal(t, []Suggestion{
			{Text: "status = 200", Label: "200", Lines: 3},
			{Text: "status = 500", Label: "500", Lines: 2},
			{Text: "status = 404", Label: "404", Lines: 1},
			{Text: "status = 302", Label: "302", Lines: 1},
		}, numbers)
	})

	t.Run("levels", func(t *testing.T) {
		// 🎬 Given a log in which some levels never appear
		log := logOf(t, `{"level":30}`, `{"level":50}`, `{"level":"INFO"}`, `{"level":40}`)

		// ⚡ When someone is choosing a level
		suggestions := Suggest("level = ", log.Summary, log.Now)

		// 🎯 Then they see only the levels in the log, the most serious first, and by name even
		//    if the log writes them as numbers
		assert.Equal(t, []Suggestion{
			{Text: "level = error", Label: "error", Lines: 1},
			{Text: "level = warn", Label: "warn", Lines: 1},
			{Text: "level = info", Label: "info", Lines: 2},
		}, suggestions)
	})

	t.Run("limits for a number", func(t *testing.T) {
		// 🎬 Given a number that is different on almost every line
		var lines []string
		for took := range 101 {
			lines = append(lines, fmt.Sprintf(`{"took":%d}`, took))
		}
		log := logOf(t, lines...)

		// ⚡ When someone is choosing a limit for it
		more := Suggest("took > ", log.Summary, log.Now)
		less := Suggest("took < ", log.Summary, log.Now)

		// 🎯 Then they see limits that split the lines in a useful way, such as the highest
		//    tenth for "more than" and the lowest tenth for "less than"
		assertLimits(t, []limit{{"upper half", 50}, {"highest tenth", 90}, {"highest hundredth", 99}}, more)
		assertLimits(t, []limit{{"lower half", 50}, {"lowest tenth", 10}}, less)
	})

	t.Run("times", func(t *testing.T) {
		// 🎬 Given the time of a line
		log := oneOfEach(t)
		log.Now = time.Date(2026, 12, 27, 17, 10, 0, 0, time.UTC)

		// ⚡ When someone is choosing how far to look back, or a time to start from
		durations := Suggest("time last ", log.Summary, log.Now)
		times := Suggest("time after ", log.Summary, log.Now)

		// 🎯 Then they see a few common durations, or the most recent half hours
		assert.Equal(t, []Suggestion{
			{Text: "time last 5m", Label: "5m"},
			{Text: "time last 15m", Label: "15m"},
			{Text: "time last 1h", Label: "1h"},
			{Text: "time last 2h", Label: "2h"},
		}, durations)
		assert.Equal(t, []Suggestion{
			{Text: "time after 17:00", Label: "17:00"},
			{Text: "time after 16:30", Label: "16:30"},
			{Text: "time after 16:00", Label: "16:00"},
			{Text: "time after 15:30", Label: "15:30"},
		}, times)
	})
}

type limit struct {
	hint  string
	about float64
}

// assertLimits allows a limit to be one line off, as the spread of a number may be.
func assertLimits(t *testing.T, want []limit, suggestions []Suggestion) {
	t.Helper()
	require.Len(t, suggestions, len(want))
	for i, s := range suggestions {
		assert.Equal(t, want[i].hint, s.Hint)
		value, err := strconv.ParseFloat(s.Label, 64)
		require.NoError(t, err)
		assert.InDelta(t, want[i].about, value, 1.01, s.Hint)
	}
}
