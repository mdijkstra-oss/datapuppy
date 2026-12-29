package schema

import (
	"encoding/json"
	"iter"
	"strings"
	"unicode/utf8"
)

// Record is one line. It keeps the text as it was written and where in it each value
// starts, so that a value takes almost no memory of its own. Fields go by their full
// name, such as "http.status".
type Record struct {
	text   string
	form   *form
	starts []uint16 // for each name in form, see startsIn
}

// form is the names that lines have in common, in the order they were written.
type form struct{ names []string }

const longLine = 1 << 16

// startsIn takes two numbers for each value in a long line, and one in all others.
func startsIn(line string) int {
	if len(line) >= longLine {
		return 2
	}
	return 1
}

// Text is the line as it was written.
func (r Record) Text() string { return r.text }

// Value is nil if the line does not have this field. Numbers are json.Number, lists
// are []any.
func (r Record) Value(name string) any {
	for i, known := range r.names() {
		if known == name {
			return r.at(i).decode()
		}
	}
	return nil
}

// All gives every field, in the order they were written.
func (r Record) All() iter.Seq2[string, any] {
	return func(yield func(string, any) bool) {
		for i := range r.names() {
			if !yield(r.form.names[i], r.at(i).decode()) {
				return
			}
		}
	}
}

func (r Record) names() []string {
	if r.form == nil {
		return nil
	}
	return r.form.names
}

func (r Record) at(i int) written {
	start := 0
	if startsIn(r.text) == 1 {
		start = int(r.starts[i])
	} else {
		start = int(r.starts[2*i])<<16 | int(r.starts[2*i+1])
	}
	return written{r.text[start:valueEnd(r.text, start)]}
}

// written is a value as it is in the text.
type written struct{ json string }

func (w written) decode() any {
	switch w.json[0] {
	case '"':
		return w.unquote()
	case '[':
		return w.list()
	case 't':
		return true
	case 'f':
		return false
	}
	return json.Number(w.json)
}

func (w written) unquote() string {
	if inside := w.json[1 : len(w.json)-1]; isPlain(inside) {
		return inside
	}
	var text string
	_ = json.Unmarshal([]byte(w.json), &text) // it is known to be valid
	return text
}

// isPlain is true for text that is written as it is.
func isPlain(text string) bool {
	for i := range len(text) {
		switch {
		case text[i] == '\\':
			return false
		case text[i] >= utf8.RuneSelf:
			return strings.IndexByte(text[i:], '\\') < 0 && utf8.ValidString(text[i:])
		}
	}
	return true
}

func (w written) list() []any {
	decoder := json.NewDecoder(strings.NewReader(w.json))
	decoder.UseNumber()
	var items []any
	_ = decoder.Decode(&items)
	return items
}

// valueEnd is where a value ends that starts here, in a line that is known to be valid.
func valueEnd(line string, at int) int {
	switch line[at] {
	case '"':
		return textEnd(line, at)
	case '[':
		return listEnd(line, at)
	}
	for line[at] > ' ' && line[at] != ',' && line[at] != '}' {
		at++
	}
	return at
}

func textEnd(line string, at int) int {
	for at++; line[at] != '"'; at++ {
		if line[at] == '\\' {
			at++
		}
	}
	return at + 1
}

func listEnd(line string, at int) int {
	for depth := 0; ; at++ {
		switch line[at] {
		case '"':
			at = textEnd(line, at) - 1
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				return at + 1
			}
		}
	}
}
