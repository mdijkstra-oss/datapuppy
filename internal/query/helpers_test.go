package query

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

var now = time.Date(2026, 12, 27, 17, 0, 0, 0, time.UTC)

// oneOfEach has a field of each type.
func oneOfEach(t *testing.T) Log {
	t.Helper()
	return logOf(t,
		`{"time":"2026-12-27T14:00:00Z","level":"error","service":"checkout","responseTime":900,"active":true,"tags":["db"]}`,
		`{"time":"2026-12-27T14:00:01Z","level":"info","service":"auth","responseTime":20,"active":false,"tags":["cache"]}`,
		`{"time":"2026-12-27T14:00:02Z","level":"info","service":"auth","tags":["cache"]}`,
	)
}

// logOf reads lines of JSON from one file.
func logOf(t *testing.T, lines ...string) Log {
	t.Helper()
	var named []namedLine
	for _, line := range lines {
		named = append(named, namedLine{Fields: json.RawMessage(line)})
	}
	return build(t, named).Log
}

// typed reads filters as someone would type them.
func typed(t *testing.T, log Log, texts ...string) []Filter {
	t.Helper()
	var filters []Filter
	for _, text := range texts {
		filter, err := Read(text, log.Summary, log.Now)
		require.NoError(t, err)
		filters = append(filters, filter)
	}
	return filters
}

type namedLine struct {
	Name   string          `json:"name"`
	File   string          `json:"file"`
	Fields json.RawMessage `json:"fields"` // keeps every digit
}

type ask struct {
	Filters   []string `json:"filters"`
	Sort      string   `json:"sort"`
	Ascending bool     `json:"ascending"`
	Later     string   `json:"later"` // how much time has passed
	Found     []string `json:"found"`
}

// namedLog is a log in which each line has a name, which is not part of the line.
type namedLog struct {
	Log
	names []string
}

func readCase(t *testing.T, name string) (namedLog, []ask) {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", name+".json"))
	require.NoError(t, err)
	defer func() { _ = file.Close() }()
	var content struct {
		Lines []namedLine `json:"lines"`
		Asks  []ask       `json:"asks"`
	}
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&content))
	require.NotEmpty(t, content.Asks)
	return build(t, content.Lines), content.Asks
}

func build(t *testing.T, lines []namedLine) namedLog {
	t.Helper()
	whole := schema.New()
	log := namedLog{Log: Log{Now: now}}
	for _, line := range lines {
		record, ok := whole.File(line.File).Add(line.Fields)
		require.True(t, ok, "not a line of a log: %s", line.Fields)
		log.Lines = append(log.Lines, Line{File: line.File, Record: record})
		log.names = append(log.names, line.Name)
	}
	log.Summary = whole.Summary(1000)
	return log
}

func (l namedLog) namesOf(places []int) []string {
	names := []string{}
	for _, place := range places {
		names = append(names, l.names[place])
	}
	return names
}

// after is the same log when some time has passed.
func (l namedLog) after(t *testing.T, passed string) Log {
	t.Helper()
	log := l.Log
	if passed != "" {
		duration, err := time.ParseDuration(passed)
		require.NoError(t, err)
		log.Now = log.Now.Add(duration)
	}
	return log
}
