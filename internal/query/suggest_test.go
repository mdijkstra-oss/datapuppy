package query

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
