// Package query finds the lines of a log that someone wants to see, and helps
// them say which ones.
package query

import (
	"time"

	"structured-logs-tui/internal/schema"
)

// Line is a line of a log and the file it came from.
type Line struct {
	File   string
	Record schema.Record
}

// Log is what there is to search.
type Log struct {
	Lines   []Line // in the order in which they arrived
	Summary schema.Summary
	Now     time.Time // on the clock of the user
}

// Query is what someone wants to see. Without a Sort the newest line comes first.
type Query struct {
	Filters   []Filter
	Sort      string // the name of a field
	Ascending bool
}

// Find gives the places in log.Lines of the lines that match, in order.
func Find(log Log, q Query) []int { return nil }

// Count is how many lines match.
func Count(log Log, filters []Filter) int { return 0 }

// CountWithout is, for each filter, how many lines match when it is left out.
func CountWithout(log Log, filters []Filter) []int { return nil }

// Columns are the fields to show next to the time, level and message, best first.
func Columns(summary schema.Summary, filters []Filter) []string { return nil }

// Part is one of the equal parts of a period. InPeriod(From, To) finds its lines.
type Part struct {
	From, To time.Time
	Lines    int
	Errors   int // how many of those are errors or worse
}

// OverTime counts the lines that match in each part of the whole log, or of the
// period that is filtered on.
func OverTime(log Log, filters []Filter, parts int) []Part { return nil }
