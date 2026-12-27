package logs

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

	values = map[string]any{}
	var readObject func(prefix string)
	readObject = func(prefix string) {
		for decoder.More() {
			key, _ := decoder.Token()
			name := prefix + key.(string)
			value, _ := decoder.Token()
			switch value {
			case nil:
				continue
			case json.Delim('{'):
				readObject(name + ".")
				continue
			case json.Delim('['):
				value = readList(decoder)
			}
			if _, seen := values[name]; !seen {
				names = append(names, name)
			}
			values[name] = value
		}
		_, _ = decoder.Token()
	}
	readObject("")
	return names, values, true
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
