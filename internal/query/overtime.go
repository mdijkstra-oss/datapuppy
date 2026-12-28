package query

import (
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
	matches := matchAll(log, filters)
	for _, line := range log.Lines {
		if !matches(line) {
			continue
		}
		says := log.Summary.Explain(line.File, line.Record)
		if says.Time.Before(from) || !says.Time.Before(to) {
			continue
		}
		part := &divided[sort.Search(parts, func(i int) bool { return says.Time.Before(divided[i].To) })]
		part.Lines++
		if says.Severity >= schema.Error {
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
	for _, line := range l.Lines {
		at := l.Summary.Explain(line.File, line.Record).Time
		if at.IsZero() {
			continue
		}
		if from.IsZero() || at.Before(from) {
			from = at
		}
		if !at.Before(to) {
			to = at.Add(1)
		}
	}
	return from, to
}
