package schema

import (
	"encoding/json"
	"unicode/utf8"

	"github.com/caio/go-tdigest/v4"
)

// field is what was learned about one field.
type field struct {
	name    string
	words   []string
	lines   int
	longest int
	fits    map[Type]int // how many values can be read as each type
	texts   *tally

	digest *tdigest.TDigest // of the numbers, nil while texts still has them all
}

func newField(name string) *field {
	return &field{name: name, words: wordsOf(name), fits: map[Type]int{}, texts: newTally()}
}

func (f *field) learn(value any) {
	f.lines++
	switch value := value.(type) {
	case []any:
		f.fits[List]++
		f.learnItems(value)
		return
	case bool:
		f.fits[Bool]++
	case json.Number:
		if number, err := value.Float64(); err == nil {
			f.fits[Number]++
			f.learnNumber(number, value.String())
		}
	}
	if f.namedLikeLevel() && ParseSeverity(value) != Unknown {
		f.fits[Level]++
	}
	_, isNumber := value.(json.Number)
	if !isNumber || f.namedLikeTime() {
		if _, ok := ParseTime(value); ok {
			f.fits[Time]++
		}
	}
	text, _ := textOf(value)
	f.longest = max(f.longest, utf8.RuneCountInString(text))
	f.texts.add(text)
}

func (f *field) learnItems(items []any) {
	seen := map[string]bool{}
	for _, item := range items {
		if text, ok := textOf(item); ok && !seen[text] {
			seen[text] = true
			f.texts.add(text)
		}
	}
}

// kind is the most specific type that at least 90% of the values fit.
func (f *field) kind() Type {
	for _, t := range []Type{Level, Time, Number, Bool, List} {
		if f.fits[t]*10 >= f.lines*9 {
			return t
		}
	}
	return Text
}

func (f *field) describe(top int) Field {
	d := Field{Name: f.name, Type: f.kind(), Lines: f.lines}
	listOfObjects := d.Type == List && len(f.texts.counts) == 0
	if !listOfObjects {
		d.Filters = filtersFor(d.Type)
	}
	if d.Type != Text {
		d.Odd = f.lines - f.fits[d.Type]
	}
	if d.Type == Number {
		d.Spread = f.spread()
	}
	if d.Type != Time {
		d.Top = f.texts.top(top)
	}
	return d
}

func filtersFor(t Type) []Filter {
	switch t {
	case Number, Level:
		return []Filter{Equals, Compare}
	case Time:
		return []Filter{Compare}
	case Bool:
		return []Filter{Equals}
	case List:
		return []Filter{Has}
	default:
		return []Filter{Equals, Contains}
	}
}
