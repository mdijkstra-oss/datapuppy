package query

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Each case reads testdata/<name>.json, which has the lines of a log in the order in
// which they arrived, and what someone asks with the names of the lines they find.
func TestFindsLines(t *testing.T) {
	cases := []string{
		// 🎬 Given people of different ages, one whose age is "unknown" and one without an age
		// ⚡ When someone asks for an age of at least 30 and less than 40
		// 🎯 Then only the people from 30 up to and including 39 are left
		"range",

		// 🎬 Given two very long order numbers that differ only in the last digit
		// ⚡ When someone asks for one of them
		// 🎯 Then only that order is found, not the other one
		"long-numbers",

		// 🎬 Given a filter for a value of a field, one for a part of a value of that same
		//    field, and one on a different field
		// ⚡ When the lines are filtered
		// 🎯 Then a line needs only one of the first two, ignoring capitals, but must also
		//    match the filter on the other field
		"any-of",

		// 🎬 Given a filter that excludes a value of a field, one that excludes a part of a value
		//    of that same field, and one that excludes a word anywhere
		// ⚡ When the lines are filtered
		// 🎯 Then lines that match any of the three are gone, and lines without the field stay
		"excluded",

		// 🎬 Given a service that writes its levels as numbers, and one that writes them as words
		//    in a field with another name
		// ⚡ When someone asks for warnings and up, or for errors only
		// 🎯 Then the first gives warnings, errors and fatal errors, and the second only errors
		"levels",

		// 🎬 Given a field that holds a list
		// ⚡ When someone asks for either of two items, or excludes one item
		// 🎯 Then the first gives every line with at least one of the two, and the second only
		//    lines without that item, whatever else is in their lists
		"list",

		// 🎬 Given a word that is in the message of one line, in a nested field of another and in
		//    the list of a third, with different capitals, and only in a field name of a fourth
		// ⚡ When someone types that word, and then adds a second word
		// 🎯 Then first the lines with the word in a value are found, not the fourth, and then
		//    only the ones that have both words
		"word",

		// 🎬 Given lines of two services that name their time differently, before, at the start
		//    of, inside and at the end of a time range, and one without a time
		// ⚡ When someone asks for that range
		// 🎯 Then the start belongs to it and the end does not, so two ranges next to each
		//    other never show the same line. The line without a time is gone
		"time-range",

		// 🎬 Given a filter for the last few minutes, and a line that is just recent enough
		// ⚡ When time passes and nothing else changes
		// 🎯 Then the line is no longer found
		"last-minutes",

		// 🎬 Given lines of two services that name their time and level differently, which arrived
		//    out of order, some at the same moment, and one without a time or level
		// ⚡ When nobody has chosen how to sort them, and then someone sorts by level, down and up
		// 🎯 Then first the newest comes first, and at the same moment the last to arrive. Sorted
		//    by level the most serious come first, or last when going up, and equal levels stay
		//    newest first. The line without a time or level is always last
		"order",
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			log, asks := readCase(t, name)
			for _, ask := range asks {
				query := Query{Filters: typed(t, log.Log, ask.Filters...), Sort: ask.Sort, Ascending: ask.Ascending}

				places := Find(log.after(t, ask.Later), query)

				assert.Equal(t, ask.Found, log.namesOf(places), "asked: %+v", ask)
			}
		})
	}
}

func TestCountsBeforeChangingFilters(t *testing.T) {
	t.Run("adding a filter", func(t *testing.T) {
		// 🎬 Given lines that are filtered on one value of a field
		log := logOf(t,
			`{"service":"checkout"}`,
			`{"service":"checkout"}`,
			`{"service":"auth"}`,
			`{"service":"mail"}`,
		)
		current := typed(t, log, "service=checkout")

		// ⚡ When someone is about to add a second value of that field
		added := typed(t, log, "service=checkout", "service=auth")

		// 🎯 Then the count they see is what they get after adding it, which is more than now
		assert.Equal(t, 2, Count(log, current))
		assert.Equal(t, 3, Count(log, added))
		assert.Len(t, Find(log, Query{Filters: added}), 3)
	})

	t.Run("dropping a filter when nothing matches", func(t *testing.T) {
		// 🎬 Given several filters that together match nothing
		log := logOf(t,
			`{"service":"checkout","level":"info","region":"eu"}`,
			`{"service":"checkout","level":"info","region":"eu"}`,
			`{"service":"checkout","level":"info","region":"eu"}`,
			`{"service":"checkout","level":"info","region":"us"}`,
			`{"service":"auth","level":"error","region":"eu"}`,
			`{"service":"mail","level":"error","region":"eu"}`,
		)
		filters := typed(t, log, "service=checkout", "level>=error", "region=eu")

		// ⚡ When someone wants to know which one is in the way
		counts := CountWithout(log, filters)

		// 🎯 Then they see for each filter how many lines come back without it
		assert.Equal(t, []int{2, 3, 0}, counts)
	})
}
