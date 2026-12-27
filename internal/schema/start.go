package schema

import (
	"cmp"
	"slices"
	"strings"
)

const (
	fewestStart, mostStart = 3, 5
	widestColumn           = 24

	clearlyGood = 1.05 // good enough for a fourth or fifth column
	standsOut   = 1.2
)

type scored struct {
	field *field
	score float64
}

// Layout helps to show lines in columns.
type Layout struct {
	Start   []string       // the few columns to start with, words before numbers
	Longest map[string]int // how many letters the longest value of each field has
}

func (s *Schema) Layout() Layout {
	layout := Layout{Start: s.start(), Longest: map[string]int{}}
	for _, f := range s.fields {
		layout.Longest[f.name] = f.longest
	}
	for _, file := range s.files {
		message := file.names().Message
		layout.Start = slices.DeleteFunc(layout.Start, func(name string) bool { return name == message })
	}
	return layout
}

// start chooses fields that are short, on many lines, and have values that differ
// but come back.
func (s *Schema) start() []string {
	best := s.scoredColumns()
	count := 0
	for count < min(len(best), mostStart) && (count < fewestStart || best[count].score > clearlyGood) {
		count++
	}
	best = best[:count]
	isNumber := func(c scored) int {
		if c.field.kind() == Number {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(best, func(a, b scored) int { return cmp.Compare(isNumber(a), isNumber(b)) })
	var names []string
	for _, c := range best {
		names = append(names, c.field.name)
	}
	return names
}

// StandOut gives the fields that say the most about just these records.
func StandOut(records []Record) []string {
	s := New()
	for _, r := range records {
		s.learnRecord(r)
	}
	var names []string
	for _, c := range s.scoredColumns() {
		if c.score > standsOut {
			names = append(names, c.field.name)
		}
	}
	return names
}

func (s *Schema) learnRecord(r Record) {
	var names []string
	for name := range r.Fields {
		names = append(names, name)
	}
	slices.Sort(names)
	s.learn(names, r.Fields)
}

func (s *Schema) scoredColumns() []scored {
	names := s.names()
	var columns []scored
	for _, f := range s.fields {
		isRole := f.name == names.Time || f.name == names.Level || f.name == names.Message
		if score := s.score(f); score > 0 && !isRole {
			columns = append(columns, scored{f, score})
		}
	}
	slices.SortStableFunc(columns, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.score, a.score), strings.Compare(a.field.name, b.field.name))
	})
	return columns
}

// score is 0 for a field that is not worth a column.
func (s *Schema) score(f *field) float64 {
	const few, some, many = 12, 20, 60
	seen, different := float64(f.lines)/float64(max(1, s.lines)), len(f.texts.counts)
	kind := f.kind()
	if different < 2 || seen < .2 || f.longest > widestColumn || kind == Time || kind == Level || kind == List {
		return 0
	}
	var score float64
	switch {
	case kind == Number && different > few:
		score = .6
	case kind == Number:
		score = .9
	case different <= some:
		score = 1
	case different <= many:
		score = .6
	default: // probably an id
		return 0
	}
	score *= seen
	if f.lastWordIn("service", "status", "error", "kind") || slices.Contains(f.words, "duration") {
		score += .5
	}
	if f.lastWordIn("host", "hostname", "node", "pod", "namespace", "env", "version", "pid") {
		score /= 2 // where it ran matters less than what happened
	}
	return score
}
