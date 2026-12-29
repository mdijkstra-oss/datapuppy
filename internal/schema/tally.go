package schema

import (
	"cmp"
	"slices"
)

const maxDistinct = 1000

// tally counts values. To limit memory it forgets the rarest half when there
// are too many different ones.
type tally struct {
	places map[string]int // in counts
	counts []count        // in the order in which values were first seen
}

type count struct {
	text  string
	lines int
}

func newTally() *tally { return &tally{places: map[string]int{}} }

func (t *tally) add(text string) {
	if place, ok := t.places[text]; ok {
		t.counts[place].lines++
		return
	}
	if len(t.counts) == maxDistinct {
		t.forget()
	}
	t.places[text] = len(t.counts)
	t.counts = append(t.counts, count{text, 1})
}

func (t *tally) forget() {
	kept := t.ranked()[:maxDistinct/2]
	slices.Sort(kept) // back to the order in which they were seen
	clear(t.places)
	for i, place := range kept {
		t.counts[i] = t.counts[place]
		t.places[t.counts[i].text] = i
	}
	clear(t.counts[len(kept):])
	t.counts = t.counts[:len(kept)]
}

func (t *tally) isFullFor(text string) bool {
	_, known := t.places[text]
	return len(t.counts) == maxDistinct && !known
}

// ranked gives the places of the most common values first, and the earliest of equals.
func (t *tally) ranked() []int {
	places := make([]int, len(t.counts))
	for i := range places {
		places[i] = i
	}
	slices.SortFunc(places, func(a, b int) int {
		return cmp.Or(cmp.Compare(t.counts[b].lines, t.counts[a].lines), cmp.Compare(a, b))
	})
	return places
}

func (t *tally) top(n int) []Value {
	var values []Value
	for _, place := range t.ranked()[:min(n, len(t.counts))] {
		values = append(values, Value{Text: t.counts[place].text, Lines: t.counts[place].lines})
	}
	return values
}
