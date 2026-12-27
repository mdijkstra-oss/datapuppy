package schema

import (
	"bytes"
	"encoding/json"
)

// flatten gives the values of a JSON object by full name, and the names in the
// order they were written. A null counts as not being there.
func flatten(line []byte) (names []string, values map[string]any, ok bool) {
	if !json.Valid(line) {
		return nil, nil, false
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.UseNumber()
	if start, _ := decoder.Token(); start != json.Delim('{') {
		return nil, nil, false
	}

	f := flattener{decoder: decoder, values: map[string]any{}}
	f.readObject("")
	return f.names, f.values, true
}

type flattener struct {
	decoder *json.Decoder
	names   []string
	values  map[string]any
}

// readObject ignores errors, because the line is known to be valid.
func (f *flattener) readObject(prefix string) {
	for f.decoder.More() {
		key, _ := f.decoder.Token()
		name := prefix + key.(string)
		value, _ := f.decoder.Token()
		switch value {
		case nil:
			continue
		case json.Delim('{'):
			f.readObject(name + ".")
			continue
		case json.Delim('['):
			value = readList(f.decoder)
		}
		if _, seen := f.values[name]; !seen {
			f.names = append(f.names, name)
		}
		f.values[name] = value
	}
	_, _ = f.decoder.Token()
}

func readList(decoder *json.Decoder) []any {
	items := []any{}
	for decoder.More() {
		var item any
		_ = decoder.Decode(&item)
		items = append(items, item)
	}
	_, _ = decoder.Token()
	return items
}
