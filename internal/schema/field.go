package schema

import (
	"encoding/json"
	"strconv"
	"unicode/utf8"

	"github.com/caio/go-tdigest/v4"
)

// field is what was learned about one field.
type field struct {
	name                  string
	words                 []string
	mayBeLevel, mayBeTime bool // by its name
	lines                 int
	longest               int
	fits                  [kinds]int // how many values can be read as each type
	texts                 *tally

	digest *tdigest.TDigest // of the numbers, nil while texts still has them all

	whole   *field  // the same field in the whole log, for a field of one file
	waiting []place // values to learn from
}

// The types that a value can fit, the most specific first.
const (
	isLevel = iota
	isTime
	isNumber
	isBool
	isList
	kinds
)

var typeOf = [kinds]Type{Level, Time, Number, Bool, List}

// learned is what a value says, so that it is read once for the file and the whole log.
type learned struct {
	fits    [kinds]bool
	text    string
	letters int
	number  float64
	items   []string // of a list, each once
}

func newField(name string) *field {
	f := &field{name: name, words: wordsOf(name), texts: newTally()}
	f.mayBeLevel, f.mayBeTime = f.namedLikeLevel(), f.namedLikeTime()
	return f
}

func (f *field) read(value written) learned {
	var l learned
	switch value.json[0] {
	case '[':
		l.fits[isList], l.items = true, itemsOf(value.list())
		return l
	case '"':
		l.text = value.unquote()
	case 't', 'f':
		l.text, l.fits[isBool] = value.json, true
	default:
		number, err := strconv.ParseFloat(value.json, 64)
		l.text, l.number, l.fits[isNumber] = value.json, number, err == nil
		if f.mayBeTime {
			_, l.fits[isTime] = parseEpoch(json.Number(value.json))
		}
	}
	if value.json[0] == '"' {
		_, l.fits[isTime] = parseTimeText(l.text)
	}
	l.fits[isLevel] = f.mayBeLevel && severityOf(l.text) != Unknown
	l.letters = utf8.RuneCountInString(l.text)
	return l
}

func (f *field) count(value learned) {
	f.lines++
	for i, fits := range value.fits {
		if fits {
			f.fits[i]++
		}
	}
}

// remember is for the values themselves. For a file of a log only the whole log does.
func (f *field) remember(value learned) {
	if value.fits[isList] {
		for _, item := range value.items {
			f.texts.add(item)
		}
		return
	}
	if value.fits[isNumber] {
		f.learnNumber(value.number, value.text)
	}
	f.longest = max(f.longest, value.letters)
	f.texts.add(value.text)
}

func itemsOf(list []any) []string {
	var items []string
	seen := map[string]bool{}
	for _, item := range list {
		if text, ok := textOf(item); ok && !seen[text] {
			seen[text] = true
			items = append(items, text)
		}
	}
	return items
}

// kind is the most specific type that at least 90% of the values fit.
func (f *field) kind() Type {
	if i := f.mostSpecific(); i < kinds {
		return typeOf[i]
	}
	return Text
}

func (f *field) mostSpecific() int {
	for i, count := range f.fits {
		if count*10 >= f.lines*9 {
			return i
		}
	}
	return kinds
}

func (f *field) describe(top int) Field {
	d := Field{Name: f.name, Type: f.kind(), Lines: f.lines}
	listOfObjects := d.Type == List && len(f.texts.counts) == 0
	if !listOfObjects {
		d.Filters = filtersFor(d.Type)
	}
	if d.Type != Text {
		d.Odd = f.lines - f.fits[f.mostSpecific()]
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
