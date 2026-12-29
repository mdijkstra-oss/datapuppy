package tabs

import (
	"slices"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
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

func (t *Tabs) showColumnsOf(f query.Filter) {
	tab := t.Open()
	usual := t.log.Summary
	usual.Columns = tab.Columns
	tab.Columns = query.Columns(usual, []query.Filter{f})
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

// SortBy goes down, then up, and then back to the newest line first.
func (t *Tabs) SortBy(field string) {
	q := &t.Open().Query
	isTime := field == "time" && q.Sort == ""
	switch {
	case isTime:
		q.Sort, q.Ascending = field, true
	case q.Sort != field:
		q.Sort, q.Ascending = field, false
	case !q.Ascending:
		q.Ascending = true
	default:
		q.Sort, q.Ascending = "", false
	}
	t.Open().Selected, t.Open().Above, t.Open().Below = 0, 0, 0
	t.Refresh()
}

// ToggleColumn shows or hides a column. From then on, only filters add columns.
func (t *Tabs) ToggleColumn(field string) {
	tab := t.Open()
	tab.own = true
	if at := slices.Index(tab.Columns, field); at >= 0 {
		tab.Columns = slices.Delete(slices.Clone(tab.Columns), at, at+1)
		if tab.Query.Sort == field {
			tab.Query.Sort, tab.Query.Ascending = "", false
			t.Refresh()
		}
		return
	}
	tab.Columns = append([]string{field}, tab.Columns...)
}

// chooseColumns shows the fields that are filtered and sorted on, then what stands
// out in these lines, and then the usual ones.
func (t *Tabs) chooseColumns(tab *Tab) {
	if tab.own {
		return
	}
	usual := t.log.Summary
	usual.Columns = t.start
	wanted := query.Columns(usual, append([]query.Filter{{Field: tab.Query.Sort}}, tab.Query.Filters...))
	extra := slices.Clone(wanted[:len(wanted)-len(t.start)])
	for _, name := range t.standOut(tab) {
		if !slices.Contains(wanted, name) && !query.AlwaysShown(t.log.Summary, name) {
			extra = append(extra, name)
		}
	}
	tab.Columns = append(extra, t.start...)
}

func (t *Tabs) standOut(tab *Tab) []string {
	const enoughLines = 1000
	if len(tab.Query.Filters) == 0 {
		return nil
	}
	var records []schema.Record
	for _, place := range tab.Places[:min(len(tab.Places), enoughLines)] {
		records = append(records, t.log.Lines[place].Record)
	}
	return schema.StandOut(records)
}
