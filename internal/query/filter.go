package query

import (
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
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
	Last     Op = "last" // from this long ago on
	After    Op = "after"
	Before   Op = "before"
	Between  Op = "in"
)

// InPeriod is a filter for lines from one time up to, but not including, another.
func InPeriod(from, to time.Time) Filter {
	value := from.Format(time.TimeOnly) + " – " + to.Format(time.TimeOnly)
	return Filter{Field: timeField, Op: Between, Value: value, From: from, To: to}
}

var opposites = map[Op]Op{
	Equals: IsNot, IsNot: Equals,
	MoreThan: AtMost, AtMost: MoreThan,
	AtLeast: LessThan, LessThan: AtLeast,
	Contains: Lacks, Lacks: Contains,
	Has: HasNot, HasNot: Has,
	After: Before, Before: After,
}

// The first one is meant when someone types no comparison.
func opsFor(t schema.Type) []Op {
	switch t {
	case schema.Number, schema.Level:
		return []Op{Equals, IsNot, MoreThan, AtLeast, LessThan, AtMost}
	case schema.Bool:
		return []Op{Equals}
	case schema.Time:
		return []Op{Last, After, Before}
	case schema.List:
		return []Op{Has, HasNot}
	default:
		return []Op{Equals, IsNot, Contains, Lacks}
	}
}

// Symbol is how a comparison is shown.
func (o Op) Symbol() string {
	switch o {
	case IsNot:
		return "≠"
	case AtLeast:
		return "≥"
	case AtMost:
		return "≤"
	default:
		return string(o)
	}
}
