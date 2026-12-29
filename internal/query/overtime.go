package query

import (
	"slices"
	"sort"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

// Part is one of the equal parts of a period. InPeriod(From, To) finds its lines.
type Part struct {
	From, To time.Time
	Lines    int
	Errors   int // how many of those are errors or worse
}

// OverTime counts the lines that match in each part of the whole log, or of the
// period that is filtered on. There are no parts if no line can be in that period.
func OverTime(log Log, filters []Filter, parts int) []Part {
	from, to := log.period(filters)
	if parts < 1 || !from.Before(to) {
		return nil
	}
	to = from.Add(to.Sub(from)) // a Duration holds 292 years at most
	divided := divide(from, to, parts)
	for _, counted := range inParts(len(log.Lines), func(first, end int) []Part {
		return countIn(slices.Clone(divided), log, filters, log.Lines[first:end])
	}) {
		for i, part := range counted {
			divided[i].Lines += part.Lines
			divided[i].Errors += part.Errors
		}
	}
	return divided
}

// countIn adds the lines that match to the part they are in.
func countIn(divided []Part, log Log, filters []Filter, lines []Line) []Part {
	matches, from, to := matchAll(log, filters), divided[0].From, divided[len(divided)-1].To
	for _, line := range lines {
		if !matches(line) {
			continue
		}
		at := log.Summary.TimeOf(line.File, line.Record)
		if at.Before(from) || !at.Before(to) {
			continue
		}
		part := &divided[sort.Search(len(divided), func(i int) bool { return at.Before(divided[i].To) })]
		part.Lines++
		if log.Summary.SeverityOf(line.File, line.Record) >= schema.Error {
			part.Errors++
		}
	}
	return divided
}

func divide(from, to time.Time, parts int) []Part {
	divided := make([]Part, parts)
	step, rest := to.Sub(from)/time.Duration(parts), to.Sub(from)%time.Duration(parts)
	start := from
	for i := range divided {
		end := from.Add(step*time.Duration(i+1) + rest*time.Duration(i+1)/time.Duration(parts))
		divided[i] = Part{From: start, To: end}
		start = end
	}
	return divided
}

// period runs from the first line until just after the last one, as far as the
// filters on the time allow.
func (l Log) period(filters []Filter) (from, to time.Time) {
	from, to = l.wholePeriod()
	for _, f := range filters {
		if f.Field != timeField {
			continue
		}
		start, end := f.period(l.Now)
		if start.After(from) {
			from = start
		}
		if !end.IsZero() && end.Before(to) {
			to = end
		}
	}
	return from.In(l.Now.Location()), to.In(l.Now.Location())
}

func (l Log) wholePeriod() (from, to time.Time) {
	type period struct{ from, to time.Time }
	var whole period
	for _, p := range inParts(len(l.Lines), func(first, end int) (p period) {
		for _, line := range l.Lines[first:end] {
			if at := l.Summary.TimeOf(line.File, line.Record); !at.IsZero() {
				p.from, p.to = earliest(p.from, at), latest(p.to, at.Add(1))
			}
		}
		return p
	}) {
		if !p.from.IsZero() {
			whole = period{earliest(whole.from, p.from), latest(whole.to, p.to)}
		}
	}
	return whole.from, whole.to
}

// earliest leaves out a zero time.
func earliest(a, b time.Time) time.Time {
	if a.IsZero() || b.Before(a) {
		return b
	}
	return a
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
