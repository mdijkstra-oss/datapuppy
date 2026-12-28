package query

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

const fewNumbers = 12

// Suggestion is a way to go on with a filter that is being typed.
type Suggestion struct {
	Text  string // what the typed text becomes
	Label string
	Hint  string // what it means, if the label does not say so
	Lines int    // how many lines have this value, for a value
}

var meanings = map[Op]string{
	Equals: "equals", IsNot: "is not",
	MoreThan: "more than", AtLeast: "at least", LessThan: "less than", AtMost: "at most",
	Contains: "contains", Lacks: "does not contain",
	Has: "has", HasNot: "does not have",
	Last: "in the last", After: "after", Before: "before",
}

// Suggest gives suggestions for a field, then for a comparison after a field and
// a space, and then for a value. The best one comes first.
func Suggest(text string, summary schema.Summary, now time.Time) []Suggestion {
	text, excluded := strings.CutPrefix(strings.TrimLeft(text, " "), "-")
	text = strings.TrimLeft(text, " ")
	field, rest, found := cutField(text, summary)

	var suggestions []Suggestion
	if found && rest != "" {
		suggestions = suggestAfter(field, strings.TrimSpace(rest), excluded, now)
	} else {
		suggestions = suggestFields(summary, text)
	}
	if excluded {
		for i := range suggestions {
			suggestions[i].Text = "-" + suggestions[i].Text
		}
	}
	return suggestions
}

func suggestFields(summary schema.Summary, typed string) []Suggestion {
	var suggestions []Suggestion
	if !strings.HasPrefix(typed, `"`) {
		for _, f := range Fields(summary) {
			suggestions = append(suggestions, suggestField(f.Name, f.Type))
		}
		if typed != "" {
			for _, a := range aliasesOf(summary) {
				suggestions = append(suggestions, suggestField(a.name, a.field.Type))
			}
		}
		suggestions = fitting(suggestions, typed)
	}
	if word := strings.Trim(strings.TrimSpace(typed), `"`); word != "" {
		quoted := `"` + word + `"`
		suggestions = append(suggestions, Suggestion{Text: quoted, Label: quoted, Hint: "search everywhere"})
	}
	return suggestions
}

func suggestField(name string, t schema.Type) Suggestion {
	return Suggestion{Text: name + " ", Label: name, Hint: string(t)}
}

func suggestAfter(field schema.Field, typed string, excluded bool, now time.Time) []Suggestion {
	canUse := func(op Op) bool { return !excluded || opposites[op] != "" }
	op, value, found := cutOp(typed)
	if found && slices.Contains(opsFor(field.Type), op) {
		if !canUse(op) {
			return nil
		}
		return suggestValues(field, op, value, now)
	}
	var suggestions []Suggestion
	for _, op := range suggestedOps(field.Type) {
		if strings.HasPrefix(string(op), strings.ToLower(typed)) && canUse(op) {
			suggestions = append(suggestions, Suggestion{Text: field.Name + " " + string(op) + " ", Label: string(op), Hint: meanings[op]})
		}
	}
	if usual := opsFor(field.Type)[0]; typed != "" && canUse(usual) {
		suggestions = append(suggestions, suggestValues(field, usual, typed, now)...)
	}
	return suggestions
}

func suggestedOps(t schema.Type) []Op {
	if t == schema.Level {
		return []Op{Equals, IsNot, AtLeast}
	}
	return opsFor(t)
}

func suggestValues(field schema.Field, op Op, typed string, now time.Time) []Suggestion {
	var values []Suggestion
	switch {
	case op == Last:
		values = labelled("5m", "15m", "1h", "2h")
	case field.Type == schema.Time:
		values = labelled(recentHalfHours(now)...)
	case field.Type == schema.Level:
		values = levelsIn(field)
	case field.Type == schema.Number && op != Equals && op != IsNot && !hasFewValues(field):
		values = limits(field.Spread, op)
	default:
		values = commonValues(field)
	}
	for i := range values {
		values[i].Text = field.Name + " " + string(op) + " " + quote(values[i].Label)
	}
	return fitting(values, strings.TrimPrefix(typed, `"`))
}

// fitting keeps what contains the typed text, first what starts with it.
func fitting(suggestions []Suggestion, typed string) []Suggestion {
	typed = strings.ToLower(typed)
	var starts, others []Suggestion
	for _, s := range suggestions {
		switch label := strings.ToLower(s.Label); {
		case strings.HasPrefix(label, typed):
			starts = append(starts, s)
		case strings.Contains(label, typed):
			others = append(others, s)
		}
	}
	return append(starts, others...)
}

func labelled(labels ...string) []Suggestion {
	var suggestions []Suggestion
	for _, label := range labels {
		suggestions = append(suggestions, Suggestion{Label: label})
	}
	return suggestions
}

func recentHalfHours(now time.Time) []string {
	latest := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute()/30*30, 0, 0, now.Location())
	var times []string
	for i := range 4 {
		at := latest.Add(-time.Duration(i) * 30 * time.Minute)
		layout := "15:04"
		if at.Day() != now.Day() {
			layout = "2006-01-02 15:04"
		}
		times = append(times, at.Format(layout))
	}
	return times
}

func levelsIn(field schema.Field) []Suggestion {
	lines := map[schema.Severity]int{}
	for _, value := range field.Top {
		lines[schema.ParseSeverity(value.Text)] += value.Lines
	}
	var levels []Suggestion
	for severity := schema.Fatal; severity > schema.Unknown; severity-- {
		if lines[severity] > 0 {
			levels = append(levels, Suggestion{Label: severity.String(), Lines: lines[severity]})
		}
	}
	return levels
}

// commonValues counts values that differ only in capitals as one, as a filter does.
func commonValues(field schema.Field) []Suggestion {
	var values []Suggestion
	places := map[string]int{}
	for _, value := range field.Top {
		if !fitsType(field.Type, value.Text) {
			continue
		}
		same := strings.ToLower(value.Text)
		if place, ok := places[same]; ok {
			values[place].Lines += value.Lines
			continue
		}
		places[same] = len(values)
		values = append(values, Suggestion{Label: value.Text, Lines: value.Lines})
	}
	slices.SortStableFunc(values, func(a, b Suggestion) int { return cmp.Compare(b.Lines, a.Lines) })
	return values
}

// hasFewValues also checks that the values are all there are, because rare ones
// can be missing from Top.
func hasFewValues(field schema.Field) bool {
	lines := 0
	for _, value := range field.Top {
		lines += value.Lines
	}
	return len(field.Top) <= fewNumbers && lines == field.Lines
}

type limitAt struct {
	part float64
	hint string
}

// limits leaves out a limit that is the same as another one, or that no line can
// be past.
func limits(spread *schema.Spread, op Op) []Suggestion {
	parts, last := []limitAt{{.5, "upper half"}, {.9, "highest tenth"}, {.99, "highest hundredth"}}, spread.At(1)
	if op == LessThan || op == AtMost {
		parts, last = []limitAt{{.5, "lower half"}, {.1, "lowest tenth"}}, spread.At(0)
	}
	var suggestions []Suggestion
	for _, p := range parts {
		label := rounded(spread.At(p.part))
		nothingPast := label == rounded(last) && (op == LessThan || op == MoreThan)
		seen := slices.ContainsFunc(suggestions, func(s Suggestion) bool { return s.Label == label })
		if !nothingPast && !seen {
			suggestions = append(suggestions, Suggestion{Label: label, Hint: p.hint})
		}
	}
	return suggestions
}

// rounded gives three digits, or more to keep a number above 100 whole.
func rounded(number float64) string {
	if math.Abs(number) < 100 {
		number, _ = strconv.ParseFloat(strconv.FormatFloat(number, 'g', 3, 64), 64)
	} else {
		number = math.Round(number)
	}
	return strconv.FormatFloat(number, 'f', -1, 64)
}
