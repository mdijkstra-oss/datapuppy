package tabs

import (
	"slices"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
)

// Title is the name of the tab, or else its filters.
func (tab *Tab) Title() string {
	filters := tab.Query.Filters
	switch {
	case tab.Name != "":
		return tab.Name
	case len(filters) == 0:
		return "Everything"
	case len(filters) == 1 && filters[0].Field == "level" && filters[0].Op == query.Equals && filters[0].Value != "":
		level := filters[0].Value
		return strings.ToUpper(level[:1]) + level[1:] + "s"
	}
	var parts []string
	for _, f := range filters {
		parts = append(parts, shortly(f))
	}
	return strings.Join(parts, " · ")
}

func shortly(f query.Filter) string {
	switch {
	case f.Field == "" && f.Op == query.HasNot:
		return "not “" + f.Value + "”"
	case f.Field == "":
		return "“" + f.Value + "”"
	case f.Op == query.Equals:
		return f.Value
	}
	return f.Field + " " + f.Op.Symbol() + " " + f.Value
}

// Filter puts a filter at this place in the open tab, and gives the place where it
// is. One that is already there is not added again.
func (t *Tabs) Filter(f query.Filter, at int) int {
	filters := t.Open().Query.Filters
	if same := slices.Index(filters, f); same >= 0 {
		return same
	}
	at = max(0, min(at, len(filters)))
	t.setFilters(slices.Insert(slices.Clone(filters), at, f))
	if t.Open().own {
		t.showColumnsOf(f)
	}
	return at
}

func (t *Tabs) RemoveFilter(at int) {
	t.setFilters(slices.Delete(slices.Clone(t.Open().Query.Filters), at, at+1))
}

// Flip turns a filter into its opposite, if it has one.
func (t *Tabs) Flip(at int) {
	filters := slices.Clone(t.Open().Query.Filters)
	if opposite, ok := filters[at].Opposite(t.log.Summary); ok {
		filters[at] = opposite
		t.setFilters(filters)
	}
}

// Zoom filters on a period, instead of on any other time. It gives the place of
// that filter.
func (t *Tabs) Zoom(from, to time.Time) int {
	filters := slices.DeleteFunc(slices.Clone(t.Open().Query.Filters), func(f query.Filter) bool { return f.Field == "time" })
	t.setFilters(append(filters, query.InPeriod(from, to)))
	return len(filters)
}

func (t *Tabs) setFilters(filters []query.Filter) {
	tab := t.Open()
	tab.Query.Filters = filters
	tab.Selected, tab.Above, tab.Below = 0, 0, 0
	t.Refresh()
}

// Counter counts the lines there are now that match. It can run in the background,
// also while new lines are added.
func (t *Tabs) Counter(filters []query.Filter) func() int {
	log := t.log
	return func() int { return query.Count(log, filters) }
}

// CountWithout is, for each filter, how many lines there would be without it.
func (t *Tabs) CountWithout() []int { return query.CountWithout(t.log, t.Open().Query.Filters) }
