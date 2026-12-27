// Package logs learns from log lines which fields they have, what each field
// means and how it can be filtered and sorted.
package logs

// Log is what is known about a log so far.
type Log struct {
	lines  int
	fields []*field
	byName map[string]*field
}

func New() *Log { return &Log{byName: map[string]*field{}} }

// Add learns from one line. It returns false for a line that is not a JSON
// object, which is ignored.
func (l *Log) Add(line []byte) (Record, bool) {
	names, values, ok := flatten(line)
	if !ok {
		return Record{}, false
	}
	l.lines++
	for _, name := range names {
		f := l.byName[name]
		if f == nil {
			f = newField(name)
			l.byName[name] = f
			l.fields = append(l.fields, f)
		}
		f.learn(values[name])
	}
	return Record{Fields: values}, true
}

// Summary describes the lines so far, with up to top values per field.
func (l *Log) Summary(top int) Summary {
	s := Summary{
		Lines:   l.lines,
		Time:    nameOf(l.timeField()),
		Level:   nameOf(l.levelField()),
		Message: nameOf(l.messageField()),
		Columns: l.columns(),
	}
	for _, f := range l.fields {
		s.Fields = append(s.Fields, f.describe(top))
	}
	return s
}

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

	// Columns are the fields worth showing next to time and level, best first.
	// Show as many as fit.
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
	Top     []Value  `json:"top,omitempty"` // the most common values so far, none for times; approximate when a field has very many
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
