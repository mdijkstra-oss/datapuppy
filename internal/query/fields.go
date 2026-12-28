package query

import (
	"cmp"
	"slices"
	"strings"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

const (
	timeField    = "time"
	levelField   = "level"
	messageField = "message"
)

type role struct {
	name string
	kind schema.Type
	in   func(schema.Names) string // what a file calls it
}

var roles = []role{
	{timeField, schema.Time, func(n schema.Names) string { return n.Time }},
	{levelField, schema.Level, func(n schema.Names) string { return n.Level }},
	{messageField, schema.Text, func(n schema.Names) string { return n.Message }},
}

// roleNamed returns false if no file has this, so that the name can be used for a
// normal field, such as the level of a player.
func roleNamed(summary schema.Summary, name string) (role, bool) {
	for _, r := range roles {
		if r.name == name && len(r.namesIn(summary)) > 0 {
			return r, true
		}
	}
	return role{}, false
}

func (r role) namesIn(summary schema.Summary) []string {
	var names []string
	add := func(n schema.Names) {
		if name := r.in(n); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	add(summary.Names)
	for _, n := range summary.Files {
		add(n)
	}
	return names
}

// Fields gives the time, level and message once, and then all other fields.
func Fields(summary schema.Summary) []schema.Field {
	var fields []schema.Field
	var taken []string
	for _, r := range roles {
		names := r.namesIn(summary)
		if len(names) == 0 {
			continue
		}
		taken = append(taken, names...)
		fields = append(fields, r.combine(summary, names))
	}
	for _, f := range summary.Fields {
		if !slices.Contains(taken, f.Name) && !isPresentRole(summary, f.Name) {
			fields = append(fields, f)
		}
	}
	return fields
}

func isPresentRole(summary schema.Summary, name string) bool {
	_, ok := roleNamed(summary, name)
	return ok
}

// aliasesOf gives the time, level and message again by the names that files use for
// them, such as "msg".
func aliasesOf(summary schema.Summary) []alias {
	var aliases []alias
	for _, r := range roles {
		names := r.namesIn(summary)
		for _, name := range names {
			if name != r.name {
				aliases = append(aliases, alias{name, r.combine(summary, names)})
			}
		}
	}
	return aliases
}

type alias struct {
	name  string
	field schema.Field
}

func (r role) combine(summary schema.Summary, names []string) schema.Field {
	combined := schema.Field{Name: r.name, Type: r.kind}
	for _, f := range summary.Fields {
		if slices.Contains(names, f.Name) {
			combined.Lines += f.Lines
			combined.Top = append(combined.Top, f.Top...)
		}
	}
	slices.SortStableFunc(combined.Top, func(a, b schema.Value) int { return cmp.Compare(b.Lines, a.Lines) })
	return combined
}

// FieldNamed also knows the names that files use for the time, level and message.
func FieldNamed(summary schema.Summary, name string) (schema.Field, bool) {
	field, rest, found := cutField(name, summary)
	return field, found && rest == ""
}

func fieldNamed(summary schema.Summary, name string) schema.Field {
	if r, ok := roleNamed(summary, name); ok {
		return schema.Field{Name: r.name, Type: r.kind}
	}
	for _, f := range summary.Fields {
		if f.Name == name {
			return f
		}
	}
	return schema.Field{Name: name, Type: schema.Text}
}

// ValueOf gives a function that finds the value of a field in a line.
func ValueOf(summary schema.Summary, name string) func(Line) any {
	if r, ok := roleNamed(summary, name); ok {
		return func(line Line) any { return line.Record.Fields[r.in(summary.NamesIn(line.File))] }
	}
	return func(line Line) any { return line.Record.Fields[name] }
}

// Columns are the fields to show next to the time, level and message, best first.
func Columns(summary schema.Summary, filters []Filter) []string {
	var columns []string
	for _, f := range slices.Backward(filters) {
		seen := slices.Contains(columns, f.Field) || slices.Contains(summary.Columns, f.Field)
		if f.Field != "" && !seen && !AlwaysShown(summary, f.Field) {
			columns = append(columns, f.Field)
		}
	}
	return append(columns, summary.Columns...)
}

// AlwaysShown is true for a time, level or message, whatever a file calls it.
func AlwaysShown(summary schema.Summary, name string) bool {
	return slices.ContainsFunc(roles, func(r role) bool {
		return slices.Contains(r.namesIn(summary), name)
	}) || isPresentRole(summary, name)
}

func contains(text, lowerPart string) bool {
	return strings.Contains(strings.ToLower(text), lowerPart)
}
