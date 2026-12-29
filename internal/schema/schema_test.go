package schema

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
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

		// 🎬 Given the system log of a Mac, which calls its levels "messageType" and has names
		//    of its own for some of them, a few lines without a level, and a last line that
		//    only counts the others
		// ⚡ When someone asks what is in it
		// 🎯 Then "Default" is a normal level and "Fault" is worse than an error
		"macos",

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

// explanation is the content of an expected.json file.
type explanation struct {
	Summary    Summary   `json:"summary"`
	First      fields    `json:"first"`      // the first line, with its values as they were logged
	FirstTime  time.Time `json:"firstTime"`  // when the first line was logged
	Severities []string  `json:"severities"` // of every line
}

type fields struct {
	Fields map[string]any `json:"fields"`
}

func explain(t *testing.T, summary Summary, records []Record) explanation {
	t.Helper()
	require.NotEmpty(t, records, "no line was understood")
	for i := range summary.Fields {
		summary.Fields[i].Spread = nil // TestKnowsHowNumbersAreSpread checks it
	}
	e := explanation{Summary: summary, First: fields{maps.Collect(records[0].All())}}
	e.FirstTime, _ = ParseTime(records[0].Value(summary.Time))
	if summary.Level != "" {
		for _, r := range records {
			e.Severities = append(e.Severities, severityNames[ParseSeverity(r.Value(summary.Level))])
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
