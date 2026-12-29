// Package schema reads log lines into records, and learns from them which fields a
// log has, what each field means and how it can be filtered and sorted.
package schema

import "slices"

// Schema is what is known about a log so far. A log can be made of several
// files, which may each have their own names for the time, level and message.
type Schema struct {
	lines  int
	fields []*field
	byName map[string]*field
	files  map[string]*Schema
	whole  *Schema // the log that this file is part of, or nil

	forms  *forms // shared with the whole log
	byForm map[*form][]*field
	parser *Parser  // for Add
	busy   []*field // the ones that have values to learn from
}

func New() *Schema {
	return with(newForms())
}

func with(forms *forms) *Schema {
	return &Schema{byName: map[string]*field{}, files: map[string]*Schema{}, byForm: map[*form][]*field{}, forms: forms}
}

// File gives the schema of one file of this log. Lines added to it count for the
// whole log too, which has the values. The file only knows its names and types.
func (s *Schema) File(name string) *Schema {
	file := s.files[name]
	if file == nil {
		file = with(s.forms)
		file.whole = s
		s.files[name] = file
	}
	return file
}

// Add learns from one line. It returns false for a line that is not a JSON
// object, which is ignored.
func (s *Schema) Add(line []byte) (Record, bool) {
	if s.parser == nil {
		s.parser = s.Parser()
	}
	records := s.parser.Parse([]string{string(line)})
	if len(records) == 0 {
		return Record{}, false
	}
	s.Learn(records)
	return records[0], true
}

// Parser gives a new parser for lines of this log.
func (s *Schema) Parser() *Parser { return &Parser{forms: s.forms} }

// Summary describes the lines so far, with up to top values per field.
func (s *Schema) Summary(top int) Summary {
	summary := Summary{
		Lines:   s.lines,
		Names:   s.names(),
		Columns: s.columns(),
	}
	if len(s.files) > 0 {
		summary.Files = map[string]Names{}
	}
	for name, file := range s.files {
		names := file.names()
		summary.Files[name] = names
		summary.Columns = slices.DeleteFunc(summary.Columns, func(column string) bool { return column == names.Message })
	}
	for _, f := range s.fields {
		summary.Fields = append(summary.Fields, f.describe(top))
	}
	return summary
}

type Summary struct {
	Lines int `json:"lines"`

	Names                  // of the log as a whole
	Files map[string]Names `json:"-"` // of each file, if it was added by file

	// Columns are the fields worth showing next to time and level, best first.
	// Show as many as fit. If the log was added by file, their messages are left out.
	Columns []string `json:"columns"`

	// Fields are in the order in which they first appeared.
	Fields []Field `json:"fields"`
}

// Names are the fields that hold these, or "" if there is none.
type Names struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type Field struct {
	Name    string   `json:"name"`
	Type    Type     `json:"type"`
	Filters []Filter `json:"filters"`
	Lines   int      `json:"lines"`         // how many lines have it
	Odd     int      `json:"odd,omitempty"` // how many of those have a value that does not fit Type
	Top     []Value  `json:"top,omitempty"` // the most common values so far, none for times; approximate when a field has very many
	Spread  *Spread  `json:"-"`             // how the values of a number are spread, nil for other types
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

func (s Severity) String() string {
	return [...]string{"unknown", "trace", "debug", "info", "warn", "error", "fatal"}[s]
}
