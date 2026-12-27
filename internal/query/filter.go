package query

import (
	"time"

	"structured-logs-tui/internal/schema"
)

// Filter is one thing to ask of a line.
type Filter struct {
	// Field is the name of a field, or "" to search everywhere. "time", "level" and
	// "message" stand for the fields that hold those, whatever each file calls them.
	Field string
	Op    Op
	Value string // as it was typed

	// The period, for After, Before and Between.
	From, To time.Time
}

// Op is how a field is compared, as it can be typed.
type Op string

const (
	Equals   Op = "="
	IsNot    Op = "!="
	MoreThan Op = ">"
	AtLeast  Op = ">="
	LessThan Op = "<"
	AtMost   Op = "<="
	Contains Op = "~"
	Lacks    Op = "!~"
	Has      Op = "has" // a list with this item, or a line with this word
	HasNot   Op = "!has"
	Last     Op = "last" // from this long ago until now
	After    Op = "after"
	Before   Op = "before"
	Between  Op = "in"
)

// InPeriod is a filter for lines from one time up to, but not including, another.
func InPeriod(from, to time.Time) Filter { return Filter{} }

// Read understands a typed filter, such as "age>=30", "service checkout",
// "time after 14:30" or "-timeout". The error says what to type instead.
func Read(text string, summary schema.Summary, now time.Time) (Filter, error) {
	return Filter{}, nil
}

// Suggestion is a way to go on with a filter that is being typed.
type Suggestion struct {
	Text  string // what the typed text becomes
	Label string
	Hint  string // what it means, if the label does not say so
	Lines int    // how many lines have this value, for a value
}

// Suggest gives suggestions for a field, then for a comparison after a field and
// a space, and then for a value. The best one comes first.
func Suggest(text string, summary schema.Summary, now time.Time) []Suggestion { return nil }
