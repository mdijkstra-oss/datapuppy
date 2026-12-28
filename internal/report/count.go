package report

import (
	"cmp"
	"slices"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

// group is the lines with the same values, in the same period.
type group struct {
	start  time.Time
	values object
	lines  int
}

func count(log query.Log, places []int, q Question) ([]string, error) {
	by, err := columns(log.Summary, q.CountBy)
	if err != nil {
		return nil, err
	}
	timeOf := query.ValueOf(log.Summary, "time")
	groups := map[string]*group{}
	var ordered []*group
	for _, place := range places {
		line := log.Lines[place]
		var g group
		if q.Every > 0 {
			g.startAt(timeOf(line), q.Every)
		}
		for _, c := range by {
			g.values.add(c.name, sameLevel(c, line))
		}
		key := g.values.String()
		if groups[key] == nil {
			groups[key] = &g
			ordered = append(ordered, &g)
		}
		groups[key].lines++
	}
	slices.SortStableFunc(ordered, func(a, b *group) int {
		return cmp.Or(a.start.Compare(b.start), cmp.Compare(b.lines, a.lines))
	})
	var answer []string
	for _, g := range ordered {
		g.values.add("lines", g.lines)
		answer = append(answer, g.values.String())
	}
	return answer, nil
}

// startAt gives a group without a start to a line without a time.
func (g *group) startAt(value any, every time.Duration) {
	at, ok := schema.ParseTime(value)
	if !ok {
		g.values.add("time", nil)
		return
	}
	g.start = at.UTC().Truncate(every)
	g.values.add("time", g.start)
}

// sameLevel writes a level in one way, as files can each have their own.
func sameLevel(c column, line query.Line) any {
	value := c.value(line)
	if c.field.Type != schema.Level || value == nil {
		return value
	}
	return levelName(query.Show(value))
}

func levelName(text string) string {
	if severity := schema.ParseSeverity(text); severity != schema.Unknown {
		return severity.String()
	}
	return text
}
