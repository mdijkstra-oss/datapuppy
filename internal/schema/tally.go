package schema

import (
	"cmp"
	"maps"
	"slices"
)

const maxDistinct = 1000

// tally counts values. To limit memory it forgets the rarest half when there
// are too many different ones.
type tally struct {
	counts map[string]*count
	added  int
}

type count struct {
	lines int
	place int // in the order in which values were first seen
}

func newTally() *tally { return &tally{counts: map[string]*count{}} }

func (t *tally) add(text string) {
	if c := t.counts[text]; c != nil {
		c.lines++
		return
	}
	if t.isFullFor(text) {
		for _, rare := range t.ranked()[maxDistinct/2:] {
			delete(t.counts, rare)
		}
	}
	t.added++
	t.counts[text] = &count{lines: 1, place: t.added}
}

func (t *tally) isFullFor(text string) bool {
	return len(t.counts) == maxDistinct && t.counts[text] == nil
}

// ranked gives the most common values first, and the earliest of equals.
func (t *tally) ranked() []string {
	return slices.SortedFunc(maps.Keys(t.counts), func(a, b string) int {
		x, y := t.counts[a], t.counts[b]
		return cmp.Or(cmp.Compare(y.lines, x.lines), cmp.Compare(x.place, y.place))
	})
}

func (t *tally) top(n int) []Value {
	var values []Value
	for _, text := range t.ranked()[:min(n, len(t.counts))] {
		values = append(values, Value{Text: text, Lines: t.counts[text].lines})
	}
	return values
}
