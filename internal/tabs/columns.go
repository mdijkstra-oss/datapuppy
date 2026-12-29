package tabs

import (
	"slices"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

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

func (t *Tabs) showColumnsOf(f query.Filter) {
	tab := t.Open()
	usual := t.log.Summary
	usual.Columns = tab.Columns
	tab.Columns = query.Columns(usual, []query.Filter{f})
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
