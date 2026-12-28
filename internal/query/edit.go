package query

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

// Typed is how far someone is with typing a filter.
type Typed struct {
	Excluded bool
	Field    schema.Field // without a name until a field is settled
	Op       Op           // empty until a comparison is settled
	Rest     string       // what is typed after those
}

// SoFar splits what is typed. A field is settled by a space or a comparison after it,
// as it is for Suggest.
func SoFar(text string, summary schema.Summary) Typed {
	text, excluded := strings.CutPrefix(strings.TrimLeft(text, " "), "-")
	text = strings.TrimLeft(text, " ")
	field, rest, found := cutField(text, summary)
	if !found || rest == "" {
		return Typed{Excluded: excluded, Rest: text}
	}
	typed := Typed{Excluded: excluded, Field: field, Rest: strings.TrimLeft(rest, " ")}
	op, value, found := cutOp(typed.Rest)
	isSettled := value != "" || strings.HasSuffix(rest, " ") || !canGrow(op)
	if found && isSettled && slices.Contains(opsFor(field.Type), op) {
		typed.Op, typed.Rest = op, value
	}
	return typed
}

// canGrow is true for ">", which can become ">=".
func canGrow(op Op) bool { return op == MoreThan || op == LessThan }

// Text is what to type to get this filter. A period can't be typed, so it gives
// only the field.
func (f Filter) Text() string {
	switch {
	case f.Field == "" && f.Op == HasNot:
		return `-"` + f.Value + `"`
	case f.Field == "":
		return `"` + f.Value + `"`
	case f.Op == Between:
		return f.Field + " "
	}
	return f.Field + " " + string(f.Op) + " " + quote(f.Value)
}

// Opposite gives false for a filter that has none, such as a period.
func (f Filter) Opposite(summary schema.Summary) (Filter, bool) {
	opposite, err := f.exclude(fieldNamed(summary, f.Field).Type)
	return opposite, err == nil
}

// SameAs is a filter for lines that have the same value in a field as this line. It
// gives false if the line has nothing there to filter on.
func SameAs(line Line, name string, summary schema.Summary) (Filter, bool) {
	for _, r := range roles {
		if r.in(summary.NamesIn(line.File)) == name {
			name = r.name
		}
	}
	field, value := fieldNamed(summary, name), ValueOf(summary, name)(line)
	op := opsFor(field.Type)[0]
	if field.Type == schema.Time || value == nil {
		return Filter{}, false
	}
	if items, isList := value.([]any); isList {
		at := slices.IndexFunc(items, isSingle)
		if at < 0 {
			return Filter{}, false
		}
		value = items[at]
	}
	text := Show(value)
	return Filter{Field: name, Op: op, Value: text}, text != ""
}

// isSingle is false for a list, an object and null.
func isSingle(value any) bool {
	switch value.(type) {
	case nil, []any, map[string]any:
		return false
	}
	return true
}

// Show writes a value as it was logged.
func Show(value any) string {
	switch value := value.(type) {
	case nil:
		return ""
	case string:
		return value
	case json.Number:
		return value.String()
	case bool:
		return strconv.FormatBool(value)
	}
	text, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(text)
}
