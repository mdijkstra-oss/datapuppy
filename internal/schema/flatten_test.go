package schema

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var oddLines = []string{
	`{}`, ` { "a" : 1 , "b" : [ 1 , "]" , { "c" : "}" } ] , "d" : { } } `, "{\t\"a\"\r:\ttrue\t}",
	`{"a":"","b":"\"","c":"\\","d":"\\\"","e":"line\nend","f":"\u00e9\ud83d\ude00","g":"é😀"}`,
	`{"a":-1.5e+10,"b":0,"c":12345678901234567890123,"d":false,"e":null,"f":[]}`,
	`{"a":1,"a":2,"a":null}`, `{"a":null,"a":1}`, `{"a":{"b":1},"a":{"c":2},"a.b":3}`, `{"a":1,"a":{"b":2}}`,
	`{"":1,"a":{"":2,"b":{"":{"c":3}}}}`, `{"\u0061":1,"a\"b":{"c\\":2}}`, `{"a":[[["x"]],{"b":[null,true,1.50]}]}`,
	"{\"a\":\"\xff\",\"\xfe\":[\"\xfd\"]}", "{\"a\":\"\u2028\",\"b\":\"\\/\"}",
	`{"":1}`, `{}`, ``, ` `, "{}\v", `1`, `"a"`, `[{"a":1}]`, `{`, `{"a"}`, `{"a":1,}`, `{"a":01}`, `{"a":1} x`, `{"a":1}{"b":2}`, `{"a":"` + "\n" + `"}`, `{'a':1}`,
}

func TestReadsAllThatJSONAllows(t *testing.T) {
	schema := New()
	long := strings.Repeat("long ", 20_000)
	lines := append(slices.Clone(oddLines), `{"a":"`+long+`","b":2,"c":{"d":"`+long+`","e":[3]}}`)
	for _, line := range slices.Concat(lines, lines) { // twice, because it remembers names
		requireSameAsJSON(t, schema, line)
	}
}

func FuzzReadsAllThatJSONAllows(f *testing.F) {
	for _, line := range oddLines {
		f.Add(line, line)
	}
	f.Fuzz(func(t *testing.T, first, second string) {
		schema := New() // so that the second can follow the steps of the first
		requireSameAsJSON(t, schema, first)
		requireSameAsJSON(t, schema, second)
		requireSameAsJSON(t, schema, first)
	})
}

func requireSameAsJSON(t *testing.T, schema *Schema, line string) {
	t.Helper()
	want, isObject := readWithJSON([]byte(line))
	record, ok := schema.Add([]byte(line))
	assert.Equal(t, isObject, ok, "is it an object: %q", line)
	assert.Equal(t, want, maps.Collect(record.All()), "%q", line)
}

// readWithJSON is slow and simple. It reads part by part, because a map would lose
// names that are there twice.
func readWithJSON(line []byte) (map[string]any, bool) {
	values := map[string]any{}
	if text := bytes.TrimSpace(line); !json.Valid(line) || text[0] != '{' {
		return values, false
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.UseNumber()
	_, _ = decoder.Token()
	readObject(decoder, "", values)
	return values, true
}

func readObject(decoder *json.Decoder, in string, values map[string]any) {
	for decoder.More() {
		key, _ := decoder.Token()
		name := in + key.(string)
		var raw json.RawMessage
		_ = decoder.Decode(&raw)
		inner := json.NewDecoder(bytes.NewReader(raw))
		inner.UseNumber()
		if raw[0] == '{' {
			_, _ = inner.Token()
			readObject(inner, name+".", values)
			continue
		}
		var value any
		if _ = inner.Decode(&value); value != nil {
			values[name] = value
		}
	}
}
