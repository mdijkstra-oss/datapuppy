// Package query finds the lines of a log that someone wants to see, and helps
// them say which ones.
package query

import (
	"slices"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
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
func Find(log Log, q Query) []int {
	found := inParts(len(log.Lines), func(from, to int) []int {
		matches := matchAll(log, q.Filters)
		var places []int
		for place := from; place < to; place++ {
			if matches(log.Lines[place]) {
				places = append(places, place)
			}
		}
		return places
	})
	places := slices.Concat(found...)
	slices.Reverse(places)
	log.sort(places, timeField, false)
	if q.Sort != "" && (q.Sort != timeField || q.Ascending) {
		log.sort(places, q.Sort, q.Ascending)
	}
	return places
}

// sort keeps lines with equal values in the order they are in.
func (l Log) sort(places []int, field string, ascending bool) {
	value, kind := ValueOf(l.Summary, field), fieldNamed(l.Summary, field).Type
	if kind == schema.Time {
		sortBy(places, func(place int) time.Time {
			at, _ := schema.ParseTime(value(l.Lines[place]))
			return at
		}, timeOrder(ascending))
		return
	}
	sortBy(places, func(place int) any { return value(l.Lines[place]) }, kind.Order(!ascending))
}

// sortBy reads each value once, because reading a time is slow.
func sortBy[T any](places []int, read func(place int) T, inOrder func(a, b T) int) {
	type placed struct {
		place int
		value T
	}
	lines := make([]placed, len(places))
	inParts(len(places), func(from, to int) any {
		for i := from; i < to; i++ {
			lines[i] = placed{places[i], read(places[i])}
		}
		return nil
	})
	for i, line := range sortStable(lines, func(a, b placed) int { return inOrder(a.value, b.value) }) {
		places[i] = line.place
	}
}

// timeOrder puts lines without a time last in both directions.
func timeOrder(ascending bool) func(a, b time.Time) int {
	return func(a, b time.Time) int {
		switch {
		case a.IsZero() || b.IsZero():
			return -a.Compare(b)
		case ascending:
			return a.Compare(b)
		}
		return b.Compare(a)
	}
}

// Count is how many lines match.
func Count(log Log, filters []Filter) int {
	count := 0
	for _, found := range inParts(len(log.Lines), func(from, to int) int {
		matches, count := matchAll(log, filters), 0
		for _, line := range log.Lines[from:to] {
			if matches(line) {
				count++
			}
		}
		return count
	}) {
		count += found
	}
	return count
}

// CountWithout is, for each filter, how many lines match when it is left out.
func CountWithout(log Log, filters []Filter) []int {
	var counts []int
	for i := range filters {
		counts = append(counts, Count(log, slices.Delete(slices.Clone(filters), i, i+1)))
	}
	return counts
}
