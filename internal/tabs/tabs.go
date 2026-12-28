// Package tabs keeps several views of one log that is still growing, each with its
// own filters, sorting, columns and selected line.
package tabs

import (
	"slices"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

// Arrival is what came in at once.
type Arrival struct {
	Lines   []query.Line
	Texts   []string // the lines as they were written
	Summary schema.Summary
	Layout  schema.Layout
	Old     bool // the lines were already there when the log was opened

	CantRead []string // the files that can't be read now, each with the reason
}

// Tabs has at least one tab, and one of them is open.
type Tabs struct {
	log     query.Log
	texts   []string
	layout  schema.Layout
	start   []string
	settled bool // the start columns no longer change
	tabs    []*Tab
	open    int
	paused  bool
	waiting []Arrival
}

// Tab is one view. Its fields are for reading.
type Tab struct {
	Name     string // empty until someone gives it one
	Query    query.Query
	Columns  []string // next to the time, level and message
	Places   []int    // of the lines to show, in order
	Selected int      // which of those
	Unread   int      // matching lines since it was last open
	Bad      bool     // one of those is an error or worse
	Above    int      // matching lines that arrived while scrolled away from the top
	Below    int      // the same for the bottom, with the oldest line first

	own bool // someone chose the columns
}

func New(now time.Time) *Tabs {
	return &Tabs{log: query.Log{Now: now}, tabs: []*Tab{{}}}
}

func (t *Tabs) SetNow(now time.Time)    { t.log.Now = now }
func (t *Tabs) Now() time.Time          { return t.log.Now }
func (t *Tabs) Summary() schema.Summary { return t.log.Summary }
func (t *Tabs) Longest(field string) int {
	return t.layout.Longest[field]
}
func (t *Tabs) Total() int                { return len(t.log.Lines) }
func (t *Tabs) All() []*Tab               { return t.tabs }
func (t *Tabs) Open() *Tab                { return t.tabs[t.open] }
func (t *Tabs) OpenAt() int               { return t.open }
func (t *Tabs) Line(place int) query.Line { return t.log.Lines[place] }
func (t *Tabs) Explain(place int) schema.Explained {
	line := t.log.Lines[place]
	return t.log.Summary.Explain(line.File, line.Record)
}

// SelectedPlace gives false if there is no line to select.
func (t *Tabs) SelectedPlace() (int, bool) {
	tab := t.Open()
	if tab.Selected >= len(tab.Places) {
		return 0, false
	}
	return tab.Places[tab.Selected], true
}

// Text is the selected line as it was written.
func (t *Tabs) Text() string {
	place, ok := t.SelectedPlace()
	if !ok {
		return ""
	}
	return t.texts[place]
}

// Add takes in new lines, or lets them wait while paused. The open tab shows them
// after Refresh, so that many arrivals can share one.
func (t *Tabs) Add(a Arrival) {
	if t.paused {
		t.waiting = append(t.waiting, a)
		return
	}
	t.log.Lines = append(t.log.Lines, a.Lines...)
	t.texts = append(t.texts, a.Texts...)
	t.log.Summary, t.layout = a.Summary, a.Layout
	t.settle(a)
	if a.Old {
		return
	}
	arrived := query.Log{Lines: a.Lines, Summary: a.Summary, Now: t.log.Now}
	for i, tab := range t.tabs {
		found := query.Find(arrived, query.Query{Filters: tab.Query.Filters})
		if i != t.open {
			tab.Unread += len(found)
			tab.Bad = tab.Bad || slices.ContainsFunc(found, func(place int) bool {
				line := a.Lines[place]
				return a.Summary.Explain(line.File, line.Record).Severity >= schema.Error
			})
			continue
		}
		oldestFirst := tab.Query.Sort == "time" && tab.Query.Ascending
		switch {
		case oldestFirst && len(tab.Places) > 0:
			tab.Below += len(found)
		case tab.Query.Sort == "" && tab.Selected > 0:
			tab.Above += len(found)
		}
	}
}

// settle fixes the start columns once enough is known, so that they do not move
// because a line came in.
func (t *Tabs) settle(a Arrival) {
	const enoughLines = 100
	if t.settled {
		return
	}
	t.start = a.Layout.Start
	t.settled = !a.Old && len(t.log.Lines) >= enoughLines
	for _, tab := range t.tabs {
		t.chooseColumns(tab)
	}
}

func (t *Tabs) Paused() bool { return t.paused }

func (t *Tabs) Waiting() int {
	count := 0
	for _, a := range t.waiting {
		count += len(a.Lines)
	}
	return count
}

// Pause lets new lines wait, or takes them all in when it was paused.
func (t *Tabs) Pause() {
	t.paused = !t.paused
	if t.paused {
		return
	}
	waiting := t.waiting
	t.waiting = nil
	for _, a := range waiting {
		t.Add(a)
	}
	t.Refresh()
}

// Refresh finds the lines of the open tab again. At the top it follows new lines,
// anywhere else the same line stays selected.
func (t *Tabs) Refresh() {
	tab := t.Open()
	selected, ok := t.SelectedPlace()
	following := tab.Selected == 0
	tab.Places = query.Find(t.log, tab.Query)
	if following {
		tab.Above = 0
	} else if at := slices.Index(tab.Places, selected); ok && at >= 0 {
		tab.Selected = at
	}
	tab.Selected = max(0, min(tab.Selected, len(tab.Places)-1))
	t.chooseColumns(tab)
}

// Select stays within the lines there are.
func (t *Tabs) Select(at int) {
	tab := t.Open()
	tab.Selected = max(0, min(at, len(tab.Places)-1))
	if tab.Selected == 0 {
		tab.Above = 0
	}
	if tab.Selected >= len(tab.Places)-1 {
		tab.Below = 0
	}
}

// Switch goes round at both ends.
func (t *Tabs) Switch(to int) {
	t.open = (to + len(t.tabs)) % len(t.tabs)
	t.Open().Unread, t.Open().Bad = 0, false
	t.Refresh()
}

// Create opens a new tab after the others.
func (t *Tabs) Create() {
	t.tabs = append(t.tabs, &Tab{})
	t.Switch(len(t.tabs) - 1)
}

// Close returns false for the last tab, which stays.
func (t *Tabs) Close() bool {
	if len(t.tabs) == 1 {
		return false
	}
	t.tabs = slices.Delete(t.tabs, t.open, t.open+1)
	t.Switch(min(t.open, len(t.tabs)-1))
	return true
}

func (t *Tabs) Rename(name string) { t.Open().Name = name }

// OverTime counts the lines of the open tab in equal parts of time.
func (t *Tabs) OverTime(parts int) []query.Part {
	return query.OverTime(t.log, t.Open().Query.Filters, parts)
}
