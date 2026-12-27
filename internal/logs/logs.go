// Package logs learns from log lines which fields they have, what each field
// means and how it can be filtered and sorted.
package logs

import "time"

// Log is what is known about a log so far.
type Log struct{}

func New() *Log { return &Log{} }

// Add learns from one line. It returns false for a line that is not a JSON
// object, which is ignored.
func (l *Log) Add(line []byte) (Record, bool) { return Record{}, false }

// Summary describes the lines so far, with up to top values per field.
func (l *Log) Summary(top int) Summary { return Summary{} }

// Record is one line. Fields has the values as they were logged, by full name
// such as "http.status". Numbers are json.Number, lists are []any.
type Record struct {
	Fields map[string]any `json:"fields"`
}

type Summary struct {
	Lines int `json:"lines"`

	// The fields that hold these, or "" if there is none.
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`

	// Columns are the suggested fields to show next to time and level.
	Columns []string `json:"columns"`

	// Fields are in the order in which they first appeared.
	Fields []Field `json:"fields"`
}

type Field struct {
	Name    string   `json:"name"`
	Type    Type     `json:"type"`
	Filters []Filter `json:"filters"`
	Lines   int      `json:"lines"`         // how many lines have it
	Odd     int      `json:"odd,omitempty"` // how many of those have a value that does not fit Type
	Top     []Value  `json:"top,omitempty"` // the most common values so far, none for times
}

// Order compares records by this field, for slices.SortStableFunc.
func (f Field) Order(descending bool) func(a, b Record) int {
	return func(a, b Record) int { return 0 }
}

// Value is a value as it was logged and how many lines have it.
type Value struct {
	Text  string `json:"text"`
	Lines int    `json:"lines"`
}

type Type string

const (
	Text   Type = "text"
	Number Type = "number"
	Bool   Type = "yes/no"
	Time   Type = "time"
	Level  Type = "level"
	List   Type = "list"
)

// Filter is a way to filter on a field.
type Filter string

const (
	Equals   Filter = "equals"
	Contains Filter = "contains"
	Compare  Filter = "compare" // more than, less than, before, after
	Has      Filter = "has"     // a list with this item
)

// Severity is a log level on one scale, whatever the log calls it.
type Severity int

const (
	Unknown Severity = iota
	Trace
	Debug
	Info
	Warn
	Error
	Fatal
)

// ParseSeverity reads the value of a level field.
func ParseSeverity(value any) Severity { return Unknown }

// ParseTime reads the value of a time field. A time without a zone is UTC.
func ParseTime(value any) (time.Time, bool) { return time.Time{}, false }
