package viewer

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/tokens"
)

// counting is how many lines match what is being typed. For a large log that takes
// long, so it waits for a pause in the typing, and then runs in the background.
type counting struct {
	filters []query.Filter // nil if there is nothing to count
	since   time.Time      // when these were typed
	running bool           // there is one at a time, also if it is for what was typed before
	known   bool
	matches int
	shown   int // how many lines there were when it was counted
}

type countedMsg struct {
	filters []query.Filter
	matches int
	shown   int
}

func (c *counting) want(filters []query.Filter, now time.Time) {
	if !slices.Equal(filters, c.filters) {
		*c = counting{filters: filters, since: now, running: c.running}
	}
}

func (m *Model) counted(msg countedMsg) {
	c := &m.counting
	c.running = false
	if slices.Equal(msg.filters, c.filters) {
		c.known, c.matches, c.shown = true, msg.matches, msg.shown
		m.fillDropdown()
	}
}

func (c *counting) note() string {
	if !c.known {
		return tokens.Ellipsis + " matches"
	}
	return components.Plural(c.matches, "match", "matches")
}

// waits is true until the typing has paused for long enough.
func (c *counting) waits(now time.Time) bool {
	return c.filters != nil && !c.known && now.Sub(c.since) < tokens.TypingPause
}

// count starts counting if that is needed, also again after new lines are shown.
func (m *Model) count() tea.Cmd {
	c := &m.counting
	isDone := c.known && c.shown == m.shown
	if c.filters == nil || c.running || isDone || c.waits(m.now) {
		return nil
	}
	c.running = true
	filters, shown, count := c.filters, m.shown, m.tabs.Counter(c.filters)
	return func() tea.Msg { return countedMsg{filters, count(), shown} }
}
