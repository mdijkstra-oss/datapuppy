// Package report answers a question about a log in lines of JSON, for scripts and
// other programs.
package report

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

// Question is what to give. Without anything in it, that is every line as it was
// written, the newest first.
type Question struct {
	Queries   []string // filters, as someone types them
	Select    []string // only these fields
	Sort      string
	Ascending bool
	CountBy   []string      // count lines per value of these fields
	Every     time.Duration // count lines per period
	Fields    bool          // describe the fields instead
	Limit     int           // 0 for no limit
}

func (q Question) counts() bool { return len(q.CountBy) > 0 || q.Every > 0 }

func (q Question) check() error {
	switch {
	case q.Fields && (q.counts() || len(q.Queries)+len(q.Select) > 0 || q.Sort != ""):
		return errors.New("--fields describes the whole log, use it without the other options")
	case q.counts() && (len(q.Select) > 0 || q.Sort != "" || q.Ascending):
		return errors.New("counts have their own fields and order, use --count-by and --every without --select, --sort and --ascending")
	case q.Every < 0 || q.Limit < 0:
		return errors.New("--every and --limit can't be below 0")
	}
	return nil
}

// Answer gives lines of JSON. texts are the lines of the log as they were written.
func Answer(log query.Log, texts []string, q Question) ([]string, error) {
	if err := q.check(); err != nil {
		return nil, err
	}
	var answer []string
	var err error
	if q.Fields {
		answer = describe(log.Summary)
	} else {
		answer, err = find(log, texts, q)
	}
	if q.Limit > 0 && len(answer) > q.Limit {
		answer = answer[:q.Limit]
	}
	return answer, err
}

func find(log query.Log, texts []string, q Question) ([]string, error) {
	filters, err := readAll(log, q.Queries)
	if err != nil {
		return nil, err
	}
	selected, err := columns(log.Summary, q.Select)
	if err != nil {
		return nil, err
	}
	if q.Sort == "" {
		q.Sort = "time"
	} else if by, err := columns(log.Summary, []string{q.Sort}); err != nil {
		return nil, err
	} else {
		q.Sort = by[0].field.Name
	}
	places := query.Find(log, query.Query{Filters: filters, Sort: q.Sort, Ascending: q.Ascending})
	if q.counts() {
		return count(log, places, q)
	}
	var answer []string
	for _, place := range places {
		if len(selected) == 0 {
			answer = append(answer, texts[place])
			continue
		}
		var line object
		for _, c := range selected {
			line.add(c.name, c.value(log.Lines[place]))
		}
		answer = append(answer, line.String())
	}
	return answer, nil
}

// column is a field by the name that someone gave it.
type column struct {
	name  string
	field schema.Field
	value func(query.Line) any
}

func columns(summary schema.Summary, names []string) ([]column, error) {
	var all []column
	for _, name := range names {
		name = strings.TrimSpace(name)
		field, ok := query.FieldNamed(summary, name)
		if !ok {
			return nil, fmt.Errorf("no field called %q, see --fields", name)
		}
		all = append(all, column{name, field, query.ValueOf(summary, field.Name)})
	}
	return all, nil
}

var looksLikeFilter = regexp.MustCompile(`^-?\s*([\w.@-]+)\s*(=|!=|<|>|~|!~)`)

// readAll is stricter than someone typing in the app, who sees that a filter on an
// unknown field became a search for text.
func readAll(log query.Log, typed []string) ([]query.Filter, error) {
	var filters []query.Filter
	for _, text := range typed {
		filter, err := query.Read(text, log.Summary, log.Now)
		if err != nil {
			return nil, err
		}
		if like := looksLikeFilter.FindStringSubmatch(text); filter.Field == "" && like != nil {
			return nil, fmt.Errorf("no field called %q, see --fields, or put quotes around the filter to search for it as text", like[1])
		}
		filters = append(filters, filter)
	}
	return filters, nil
}

func describe(summary schema.Summary) []string {
	var answer []string
	for _, f := range query.Fields(summary) {
		var line object
		line.add("name", f.Name)
		line.add("type", f.Type)
		line.add("lines", f.Lines)
		if f.Spread != nil {
			line.add("lowest", f.Spread.At(0))
			line.add("highest", f.Spread.At(1))
		} else if len(f.Top) > 0 {
			line.add("values", valuesOf(f))
		}
		answer = append(answer, line.String())
	}
	return answer
}

// valuesOf counts a level once that files write in different ways.
func valuesOf(f schema.Field) []schema.Value {
	if f.Type != schema.Level {
		return f.Top
	}
	var values []schema.Value
	for _, value := range f.Top {
		name := levelName(value.Text)
		at := slices.IndexFunc(values, func(v schema.Value) bool { return v.Text == name })
		if at < 0 {
			values = append(values, schema.Value{Text: name, Lines: value.Lines})
			continue
		}
		values[at].Lines += value.Lines
	}
	slices.SortStableFunc(values, func(a, b schema.Value) int { return cmp.Compare(b.Lines, a.Lines) })
	return values
}
