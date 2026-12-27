package logs

import (
	"encoding/json"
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
// The node, go and python logs were written by pino, log/slog and python-json-logger.
func TestExplainsLogs(t *testing.T) {
	cases := []string{
		// 🎬 Given the log of a Node service that writes levels as numbers and times as
		//    milliseconds, where only POST requests have a payload
		// ⚡ When someone asks what is in it
		// 🎯 Then the levels and times are understood, with the original values kept,
		//    and the payload fields are listed by their full name with how many lines have them
		"node",

		// 🎬 Given the log of a Go service that writes levels as words and nests its fields,
		//    including a list of feature flags and a list of ordered products
		// ⚡ When someone asks what is in it
		// 🎯 Then every field has a type and the ways it can be filtered,
		//    and each flag and product can still be opened separately
		"go",

		// 🎬 Given the log of a Python service with its own names for time, level and message,
		//    an error text on only a few lines, and some lines that are not JSON
		// ⚡ When someone asks what is in it
		// 🎯 Then time, level and message are found, the error text is one of the top columns,
		//    and the lines that are not JSON are ignored
		"python",

		// 🎬 Given a duration that is a number on nearly every line and "N/A" on a rare one
		// ⚡ When someone asks how it can be filtered
		// 🎯 Then it can be compared as a number, and the odd values are counted
		"rare-odd-value",

		// 🎬 Given a customer that is often a number and often text
		// ⚡ When someone asks how it can be filtered
		// 🎯 Then it can only be filtered as text
		"mixed-values",

		// 🎬 Given a game log where "level" is the level of the player, from 1 to 80
		// ⚡ When someone asks what is in it
		// 🎯 Then it is a normal number, and the log has no log level
		"player-level",

		// 🎬 Given an order ID that is as large as a timestamp
		// ⚡ When someone asks what is in it
		// 🎯 Then it is a normal number with every digit intact, and not a time
		"large-order-id",
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			lines, expected := readLog(t, name), readExpected(t, name)

			log := New()
			records := addAll(log, lines)
			summary := log.Summary(2)

			require.NotEmpty(t, records, "no line was understood")
			actual := explanation{Summary: summary, First: records[0]}
			actual.FirstTime, _ = ParseTime(records[0].Fields[summary.Time])
			if summary.Level != "" {
				for _, r := range records {
					actual.Severities = append(actual.Severities, severityNames[ParseSeverity(r.Fields[summary.Level])])
				}
			}
			assert.Equal(t, expected, actual)
		})
	}
}

func TestKeepsLearningWhileLinesArrive(t *testing.T) {
	// 🎬 Given a stream that has delivered only one line, and is already explained
	lines := readLog(t, "stream")
	log := New()
	addAll(log, lines[:1])
	assert.Equal(t, readExpected(t, "stream-after-1-line").Summary, log.Summary(2))

	// ⚡ When more lines arrive, with a new field and new values
	addAll(log, lines[1:])

	// 🎯 Then asking again gives an answer based on all lines so far,
	//    including the suggested columns
	assert.Equal(t, readExpected(t, "stream-after-3-lines").Summary, log.Summary(2))
}

func TestSortsByWhatTheValuesMean(t *testing.T) {
	missing := Record{Fields: map[string]any{}}
	duration := func(v any) Record { return Record{Fields: map[string]any{"duration": v}} }
	level := func(v any) Record { return Record{Fields: map[string]any{"level": v}} }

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

// explanation is the content of an expected.json file.
type explanation struct {
	Summary    Summary   `json:"summary"`
	First      Record    `json:"first"`      // the first line, with its values as they were logged
	FirstTime  time.Time `json:"firstTime"`  // when the first line was logged
	Severities []string  `json:"severities"` // of every line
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
func addAll(log *Log, lines []string) []Record {
	var records []Record
	for _, line := range lines {
		if r, ok := log.Add([]byte(line)); ok {
			records = append(records, r)
		}
	}
	return records
}
