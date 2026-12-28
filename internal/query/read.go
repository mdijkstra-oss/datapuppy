package query

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

// Read understands a typed filter, such as "age>=30", "service checkout",
// "time after 14:30" or "-timeout". The error says what to type instead.
func Read(text string, summary schema.Summary, now time.Time) (Filter, error) {
	text, excluded := strings.CutPrefix(strings.TrimSpace(text), "-")
	filter, err := readFilter(strings.TrimSpace(text), summary, now)
	if err != nil || !excluded {
		return filter, err
	}
	return filter.exclude(fieldNamed(summary, filter.Field).Type)
}

func readFilter(text string, summary schema.Summary, now time.Time) (Filter, error) {
	field, rest, found := cutField(text, summary)
	if !found {
		word := strings.Trim(text, `"`)
		if word == "" {
			return Filter{}, errors.New("type a field or a word to search for")
		}
		return Filter{Op: Has, Value: word}, nil
	}
	op, value, found := cutOp(strings.TrimSpace(rest))
	allowed := opsFor(field.Type)
	switch {
	case !found:
		op = allowed[0]
	case field.Type == schema.List && op == Equals:
		op = Has
	case field.Type == schema.List && op == IsNot:
		op = HasNot
	case !slices.Contains(allowed, op) && op.isWord():
		op, value = allowed[0], strings.TrimSpace(rest)
	case !slices.Contains(allowed, op):
		return Filter{}, fmt.Errorf("%s does not work with %s, use %s", field.Name, op, listed(allowed))
	}
	if value == "" {
		return Filter{}, needs(field, op)
	}
	return complete(Filter{Field: field.Name, Op: op, Value: unquote(value)}, field, now)
}

func (f Filter) exclude(t schema.Type) (Filter, error) {
	if t == schema.Bool && f.Field != "" {
		f.Value = strconv.FormatBool(f.Value != "true")
		return f, nil
	}
	opposite, ok := opposites[f.Op]
	if !ok {
		return Filter{}, fmt.Errorf(`"%s %s" cannot be excluded, use "%s before" instead`, f.Op, f.Value, f.Field)
	}
	f.Op, f.From, f.To = opposite, f.To, f.From
	return f, nil
}

func complete(f Filter, field schema.Field, now time.Time) (Filter, error) {
	switch field.Type {
	case schema.Time:
		return completeTime(f, field, now)
	case schema.Bool:
		f.Value = strings.ToLower(f.Value)
	default:
	}
	if !fitsType(field.Type, f.Value) {
		return Filter{}, needs(field, f.Op)
	}
	return f, nil
}

func needs(field schema.Field, op Op) error {
	var need string
	switch {
	case op == Last:
		need = "needs how long ago, such as 30s, 15m or 2h"
	case field.Type == schema.Time:
		need = "needs a time, such as 14:30 or 2026-12-31 14:30"
	case field.Type == schema.Number:
		need = "needs a number, such as 30"
	case field.Type == schema.Bool:
		need = "is either true or false"
	case field.Type == schema.Level:
		need = "is one of trace, debug, info, warn, error or fatal"
	default:
		need = "needs a value"
	}
	return fmt.Errorf("%s %s", field.Name, need)
}

func completeTime(f Filter, field schema.Field, now time.Time) (Filter, error) {
	if f.Op == Last {
		if ago, err := time.ParseDuration(f.Value); err != nil || ago <= 0 {
			return Filter{}, needs(field, f.Op)
		}
		return f, nil
	}
	at, ok := readTime(f.Value, now)
	if !ok {
		return Filter{}, needs(field, f.Op)
	}
	if f.Op == After {
		f.From = at
	} else {
		f.To = at
	}
	return f, nil
}

func readTime(text string, now time.Time) (time.Time, bool) {
	today := now.Format(time.DateOnly) + " "
	for _, full := range []string{text, today + text} {
		for _, layout := range []string{"2006-01-02 15:04", time.DateTime} {
			if at, err := time.ParseInLocation(layout, full, now.Location()); err == nil {
				return at, true
			}
		}
	}
	return time.Time{}, false
}

// cutField finds the longest field name that the text starts with. Capitals only
// matter between names that are otherwise the same.
func cutField(text string, summary schema.Summary) (field schema.Field, rest string, found bool) {
	longest, exact := 0, false
	try := func(name string, f schema.Field) {
		size := len(name)
		if size == 0 || size > len(text) || !strings.EqualFold(text[:size], name) || !endsName(text[size:]) {
			return
		}
		sameCase := text[:size] == name
		if size > longest || size == longest && sameCase && !exact {
			field, rest, found, longest, exact = f, text[size:], true, size, sameCase
		}
	}
	for _, f := range Fields(summary) {
		try(f.Name, f)
	}
	for _, a := range aliasesOf(summary) {
		try(a.name, a.field)
	}
	return field, rest, found
}

func endsName(after string) bool {
	return after == "" || strings.ContainsRune(" =!<>~", rune(after[0]))
}

// cutOp finds the comparison that the text starts with. A word such as "last" has
// to end there.
func cutOp(text string) (op Op, value string, found bool) {
	for _, op := range []Op{IsNot, AtLeast, AtMost, Lacks, HasNot, Equals, MoreThan, LessThan, Contains, Has, Last, After, Before} {
		size := len(op)
		if size > len(text) || !strings.EqualFold(text[:size], string(op)) {
			continue
		}
		if value := text[size:]; !op.isWord() || value == "" || value[0] == ' ' {
			return op, strings.TrimSpace(value), true
		}
	}
	return "", text, false
}

func (o Op) isWord() bool {
	return strings.HasSuffix(string(o), "has") || o == Last || o == After || o == Before
}

func listed(ops []Op) string {
	var texts []string
	for _, op := range ops {
		texts = append(texts, string(op))
	}
	if len(texts) == 1 {
		return texts[0]
	}
	last := len(texts) - 1
	return strings.Join(texts[:last], ", ") + " or " + texts[last]
}

// quote makes sure that a value reads back as it is.
func quote(value string) string {
	if value == strings.TrimSpace(value) && value != "" && unquote(value) == value {
		return value
	}
	return `"` + value + `"`
}

func unquote(text string) string {
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		return text[1 : len(text)-1]
	}
	return text
}
