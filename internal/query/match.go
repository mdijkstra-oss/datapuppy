package query

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

type matcher func(Line) bool

// matchAll needs every filter to match, except that of several filters that ask for
// something in the same field, one is enough.
func matchAll(log Log, filters []Filter) matcher {
	var all []matcher
	either := map[string][]matcher{}
	for _, f := range filters {
		matches := f.matcher(log.Summary, log.Now)
		if f.Field != "" && (f.Op == Equals || f.Op == Contains || f.Op == Has) {
			either[f.Field] = append(either[f.Field], matches)
		} else {
			all = append(all, matches)
		}
	}
	for _, some := range either {
		all = append(all, matchAny(some))
	}
	return func(line Line) bool {
		for _, matches := range all {
			if !matches(line) {
				return false
			}
		}
		return true
	}
}

func matchAny(some []matcher) matcher {
	return func(line Line) bool {
		for _, matches := range some {
			if matches(line) {
				return true
			}
		}
		return false
	}
}

func (f Filter) matcher(summary schema.Summary, now time.Time) matcher {
	switch f.Op {
	case IsNot, Lacks, HasNot:
		asked := f
		asked.Op = opposites[f.Op]
		matches := asked.matcher(summary, now)
		return func(line Line) bool { return !matches(line) }
	default:
	}

	if f.Field == "" {
		word := strings.ToLower(f.Value)
		return func(line Line) bool {
			if cantHave(line.Record.Text(), word) {
				return false
			}
			for _, value := range line.Record.All() {
				if anyText(value, func(text string) bool { return contains(text, word) }) {
					return true
				}
			}
			return false
		}
	}

	value, fits := ValueOf(summary, f.Field), f.fits(fieldNamed(summary, f.Field).Type, now)
	return func(line Line) bool {
		v := value(line)
		return v != nil && fits(v)
	}
}

func (f Filter) fits(t schema.Type, now time.Time) func(any) bool {
	switch f.Op {
	case Last, After, Before, Between:
		from, to := f.period(now)
		return func(value any) bool {
			at, ok := schema.ParseTime(value)
			return ok && !at.Before(from) && (to.IsZero() || at.Before(to))
		}
	case Contains:
		part := strings.ToLower(f.Value)
		return func(value any) bool {
			return anyText(value, func(text string) bool { return contains(text, part) })
		}
	case Has:
		return func(value any) bool {
			return anyText(value, func(text string) bool { return strings.EqualFold(text, f.Value) })
		}
	default:
		t, want := typedAs(t, f.Value)
		return func(value any) bool {
			order, ok := t.Compare(value, want)
			return ok && f.Op.allows(order)
		}
	}
}

func (o Op) allows(order int) bool {
	switch o {
	case MoreThan:
		return order > 0
	case AtLeast:
		return order >= 0
	case LessThan:
		return order < 0
	case AtMost:
		return order <= 0
	default:
		return order == 0
	}
}

// period has a zero time for a side that is open.
func (f Filter) period(now time.Time) (from, to time.Time) {
	if f.Op == Last {
		ago, _ := time.ParseDuration(f.Value)
		return now.Add(-ago), time.Time{}
	}
	return f.From, f.To
}

// typedAs gives typed text the form that it has in a log. It stays text if it does
// not fit, because the type of a field can change after a filter was typed.
func typedAs(t schema.Type, text string) (schema.Type, any) {
	switch {
	case !fitsType(t, text):
		return schema.Text, text
	case t == schema.Number:
		return t, json.Number(text)
	case t == schema.Bool:
		return t, text == "true"
	}
	return t, text
}

func fitsType(t schema.Type, text string) bool {
	switch t {
	case schema.Number:
		number, err := strconv.ParseFloat(text, 64)
		return err == nil && !math.IsNaN(number) && !math.IsInf(number, 0)
	case schema.Bool:
		return text == "true" || text == "false"
	case schema.Level:
		return schema.ParseSeverity(text) != schema.Unknown
	default:
		return true
	}
}

// anyText looks through a value and everything inside it.
func anyText(value any, matches func(string) bool) bool {
	switch value := value.(type) {
	case nil:
		return false
	case string:
		return matches(value)
	case []any:
		for _, item := range value {
			if anyText(item, matches) {
				return true
			}
		}
		return false
	case map[string]any:
		for _, inner := range value {
			if anyText(inner, matches) {
				return true
			}
		}
		return false
	default:
		return matches(fmt.Sprint(value))
	}
}
