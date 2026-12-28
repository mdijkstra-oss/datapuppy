package schema

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each case reads testdata/<name>.log.jsonl and expects testdata/<name>.expected.json.
// The node, go, python, php and rust logs were written by pino, log/slog,
// python-json-logger, Monolog and tracing-subscriber.
func TestExplainsLogs(t *testing.T) {
	cases := []string{
		// 🎬 Given the log of a Node service that writes levels as numbers and times as
		//    milliseconds, where only POST requests have a payload
		// ⚡ When someone asks what is in it
		// 🎯 Then the levels and times are understood, with the original values kept,
		//    and the payload fields are listed by their full name with how many lines have them
		"node",

		// 🎬 Given the log of a Go service with nested fields, lists, a rarely used field
		//    and one that is always null
		// ⚡ When someone asks what is in it
		// 🎯 Then every field has a type and its filters, except a list of objects, which has
		//    no simple value to filter on, and each item in a list can still be opened.
		//    The null field is not listed. The useful fields are suggested as columns, best
		//    first: the message, then top-level fields, then nested ones, but none three deep.
		//    The rarely used field comes last
		"go",

		// 🎬 Given the log of a Python service with its own names for time, level and message,
		//    an error text on only a few lines, and some lines that are not JSON
		// ⚡ When someone asks what is in it
		// 🎯 Then time, level and message are found, the error text is one of the top columns,
		//    and the lines that are not JSON are ignored
		"python",

		// 🎬 Given the log of a PHP service that writes each level as its own number and as
		//    a name, and times one hour ahead of UTC
		// ⚡ When someone asks what is in it
		// 🎯 Then the name is the level, the number is not suggested as a column,
		//    and the times are the right moment
		"php",

		// 🎬 Given the log of a Rust service that nests its message
		// ⚡ When someone asks what is in it
		// 🎯 Then the nested message is found
		"rust",

		// 🎬 Given a duration that is "N/A" on a rare line, and a customer that is a number
		//    on half of the lines and text on the others
		// ⚡ When someone asks how they can be filtered
		// 🎯 Then the duration compares as a number, with the odd value counted,
		//    and the customer can only be filtered as text
		"odd-values",

		// 🎬 Given a game log where "level" is the level of the player, from 1 to 80
		// ⚡ When someone asks what is in it
		// 🎯 Then it is a normal number, and the log has no log level
		"player-level",

		// 🎬 Given an order ID that would be a valid time, and a payment ID so long that
		//    computers normally round it
		// ⚡ When someone asks what is in it
		// 🎯 Then both are normal numbers with every digit intact, and the log has no time
		"large-ids",
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			lines, expected := readLog(t, name), readExpected(t, name)

			schema := New()
			records := addAll(schema, lines)
			summary := schema.Summary(2)

			assert.Equal(t, expected, explain(t, summary, records))
		})
	}
}

func TestKeepsLearningWhileLinesArrive(t *testing.T) {
	// 🎬 Given a stream with only a startup line so far, which has a level but no message
	lines := readLog(t, "stream")
	schema := New()
	records := addAll(schema, lines[:1])
	assert.Equal(t, readExpected(t, "stream-after-1-line"), explain(t, schema.Summary(2), records))

	// ⚡ When normal lines arrive
	records = append(records, addAll(schema, lines[1:])...)

	// 🎯 Then the message and the new fields are found, the suggested columns are based on
	//    all lines so far, and times in seconds are read to the millisecond
	assert.Equal(t, readExpected(t, "stream-after-4-lines"), explain(t, schema.Summary(2), records))
}

func TestSortsByWhatTheValuesMean(t *testing.T) {
	missing := Record{Fields: map[string]any{}}
	duration := func(v any) Record { return Record{Fields: map[string]any{"duration": v}} }
	level := func(v any) Record { return Record{Fields: map[string]any{"level": v}} }
	at := func(v any) Record { return Record{Fields: map[string]any{"at": v}} }
	city := func(v any) Record { return Record{Fields: map[string]any{"city": v}} }

	cases := []struct {
		name     string
		field    Field
		records  []Record
		up, down []Record
	}{
		{
			// 🎬 Given durations, of which one is "N/A" and one is missing
			// ⚡ When the lines are sorted by duration, up and then down
			// 🎯 Then the numbers come first in the asked order, and both times
			//    "N/A" follows and the line without a duration is last
			name:    "odd and missing values stay at the bottom",
			field:   Field{Name: "duration", Type: Number},
			records: []Record{missing, duration(json.Number("40")), duration("N/A"), duration(json.Number("120")), duration(json.Number("9"))},
			up:      []Record{duration(json.Number("9")), duration(json.Number("40")), duration(json.Number("120")), duration("N/A"), missing},
			down:    []Record{duration(json.Number("120")), duration(json.Number("40")), duration(json.Number("9")), duration("N/A"), missing},
		},
		{
			// 🎬 Given lines with different log levels
			// ⚡ When they are sorted by level, up and then down
			// 🎯 Then they go by how serious they are, not by alphabet
			name:    "levels go by seriousness",
			field:   Field{Name: "level", Type: Level},
			records: []Record{level("warn"), level("error"), level("debug"), level("info")},
			up:      []Record{level("debug"), level("info"), level("warn"), level("error")},
			down:    []Record{level("error"), level("warn"), level("info"), level("debug")},
		},
		{
			// 🎬 Given times from places with different clocks
			// ⚡ When the lines are sorted by time, up and then down
			// 🎯 Then they follow the actual moment, not the text
			name:    "times go by the actual moment",
			field:   Field{Name: "at", Type: Time},
			records: []Record{at("2026-12-27T15:00:02Z"), at("2026-12-27T10:00:03-05:00"), at("2026-12-27T16:00:01+01:00")},
			up:      []Record{at("2026-12-27T16:00:01+01:00"), at("2026-12-27T15:00:02Z"), at("2026-12-27T10:00:03-05:00")},
			down:    []Record{at("2026-12-27T10:00:03-05:00"), at("2026-12-27T15:00:02Z"), at("2026-12-27T16:00:01+01:00")},
		},
		{
			// 🎬 Given texts, some with capitals and some without
			// ⚡ When the lines are sorted by that text, up and then down
			// 🎯 Then they go by alphabet, ignoring capitals
			name:    "text ignores capitals",
			field:   Field{Name: "city", Type: Text},
			records: []Record{city("Zwolle"), city("amsterdam"), city("Leiden")},
			up:      []Record{city("amsterdam"), city("Leiden"), city("Zwolle")},
			down:    []Record{city("Zwolle"), city("Leiden"), city("amsterdam")},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			up, down := slices.Clone(tt.records), slices.Clone(tt.records)

			slices.SortStableFunc(up, tt.field.Order(false))
			slices.SortStableFunc(down, tt.field.Order(true))

			assert.Equal(t, tt.up, up)
			assert.Equal(t, tt.down, down)
		})
	}
}

func TestKnowsHowNumbersAreSpread(t *testing.T) {
	// 🎬 Given a number with so many different values that not all of them are kept, a few
	//    of them far higher than the rest
	const lines = 20_000
	sorted := make([]float64, lines)
	for i := range sorted {
		sorted[i] = float64(i + 1)
		if i >= lines*99/100 {
			sorted[i] *= 1000
		}
	}
	schema := New()
	for _, i := range rand.New(rand.NewPCG(1, 2)).Perm(lines) {
		schema.Add(fmt.Appendf(nil, `{"took":%.0f}`, sorted[i]))
	}

	// ⚡ When someone asks below which value a part of the lines falls, such as half of them
	spread := schema.Summary(2).Fields[0].Spread

	// 🎯 Then the lowest and highest value are exact, and for any part in between the answer
	//    is off by at most one in a hundred lines
	assert.Equal(t, sorted[0], spread.At(0))
	assert.Equal(t, sorted[lines-1], spread.At(1))
	for _, part := range []float64{0.01, 0.1, 0.25, 0.5, 0.75, 0.9, 0.99} {
		below, _ := slices.BinarySearch(sorted, spread.At(part))
		assert.InDelta(t, part*lines, below, lines/100, "below which value is %v of the lines", part)
	}
}

func TestSpreadCopesWithAnyNumber(t *testing.T) {
	notNumbers := []string{`"NaN"`, `"Infinity"`, `"-inf"`}
	cases := []struct {
		name   string
		values []string
		want   shape
		margin float64 // how far off each bar may be
	}{
		{
			// 🎬 Given durations from 1 to 30, and a few that were logged as "NaN",
			//    "Infinity" or "-inf"
			// ⚡ When someone asks how they are spread
			// 🎯 Then only the real durations count
			name:   "words for numbers that do not exist",
			values: slices.Concat(notNumbers, upTo(30)),
			want:   shape{Lowest: 1, Highest: 30, Bars: []int{10, 10, 10}},
		},
		{
			// 🎬 Given the same words, and so many durations that not all of them are kept
			// ⚡ When someone asks how they are spread
			// 🎯 Then only the real durations count, and the chart is about right
			name:   "the same words among very many numbers",
			values: slices.Concat(notNumbers, upTo(3000)),
			want:   shape{Lowest: 1, Highest: 3000, Bars: []int{667, 667, 667}},
			margin: 20,
		},
		{
			// 🎬 Given the lowest and the highest number a computer can hold, and 0
			// ⚡ When someone asks how they are spread
			// 🎯 Then there is one at the start, one in the middle and one at the end
			name:   "numbers extremely far apart",
			values: []string{"-1.7976931348623157e308", "0", "1.7976931348623157e308"},
			want:   shape{Lowest: -math.MaxFloat64, Highest: math.MaxFloat64, Bars: []int{1, 1, 1}},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			schema := New()
			for _, value := range tt.values {
				schema.Add([]byte(`{"took":` + value + `}`))
			}

			spread := schema.Summary(2).Fields[0].Spread
			require.NotNil(t, spread)
			got := shape{Lowest: spread.At(0), Highest: spread.At(1), Bars: spread.Bars(len(tt.want.Bars))}

			assert.InDeltaSlice(t, tt.want.Bars, got.Bars, tt.margin)
			got.Bars = tt.want.Bars
			assert.Equal(t, tt.want, got)
		})
	}
}

// shape is what someone sees of how numbers are spread.
type shape struct {
	Lowest, Highest float64
	Bars            []int
}

func upTo(highest int) []string {
	var numbers []string
	for i := range highest {
		numbers = append(numbers, strconv.Itoa(i+1))
	}
	return numbers
}

// explanation is the content of an expected.json file.
type explanation struct {
	Summary    Summary   `json:"summary"`
	First      Record    `json:"first"`      // the first line, with its values as they were logged
	FirstTime  time.Time `json:"firstTime"`  // when the first line was logged
	Severities []string  `json:"severities"` // of every line
}

func explain(t *testing.T, summary Summary, records []Record) explanation {
	t.Helper()
	require.NotEmpty(t, records, "no line was understood")
	for i := range summary.Fields {
		summary.Fields[i].Spread = nil // TestKnowsHowNumbersAreSpread checks it
	}
	e := explanation{Summary: summary, First: records[0]}
	e.FirstTime, _ = ParseTime(records[0].Fields[summary.Time])
	if summary.Level != "" {
		for _, r := range records {
			e.Severities = append(e.Severities, severityNames[ParseSeverity(r.Fields[summary.Level])])
		}
	}
	return e
}

var severityNames = map[Severity]string{
	Unknown: "unknown", Trace: "trace", Debug: "debug", Info: "info", Warn: "warn", Error: "error", Fatal: "fatal",
}

func readLog(t *testing.T, name string) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name+".log.jsonl"))
	require.NoError(t, err)
	return slices.Collect(strings.Lines(string(content)))
}

func readExpected(t *testing.T, name string) explanation {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", name+".expected.json"))
	require.NoError(t, err)
	defer func() { _ = file.Close() }()
	decoder := json.NewDecoder(file)
	decoder.UseNumber() // keep every digit
	decoder.DisallowUnknownFields()
	var expected explanation
	require.NoError(t, decoder.Decode(&expected))
	return expected
}

// addAll gives the lines that were understood.
func addAll(schema *Schema, lines []string) []Record {
	var records []Record
	for _, line := range lines {
		if r, ok := schema.Add([]byte(line)); ok {
			records = append(records, r)
		}
	}
	return records
}
