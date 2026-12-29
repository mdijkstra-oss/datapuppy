package schema

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeepsRepeatedTextOnce(t *testing.T) {
	// 🎬 Given a log made of two files, whose lines don't all have the same fields, but do
	//    share some names, at the top level and in nested fields
	schema := New()
	shop := []string{`{"service":"checkout","level":"info","http":{"method":"POST"}}`}
	mail := []string{`{"attempt":3,"http":{"method":"POST"},"service":"checkout"}`}

	// ⚡ When both files are read
	records := append(addAll(schema.File("shop.log"), shop), addAll(schema.File("mail.log"), mail)...)

	// 🎯 Then each name is in memory once for the whole log, and each value only in the
	//    line itself
	assert.Equal(t, map[string]int{"service": 1, "http.method": 1, "level": 1, "attempt": 1}, copiesOfNames(records...))
	assert.Empty(t, valuesOutsideTheirLine(records...))
}

func TestLimitsWhatItRemembers(t *testing.T) {
	const (
		lines = 200_000
		most  = 12 << 20 // bytes
	)
	// 🎬 Given a log in which every line has the same service, but also a new ID and a new,
	//    very long error text
	fieldsOf := func(line int) map[string]any {
		return map[string]any{
			"service": "checkout",
			"id":      fmt.Sprintf("order-%050d", line),
			"error":   fmt.Sprint("failed ", line, strings.Repeat(" at checkout.pay", 64)),
		}
	}
	schema := New()
	before := memoryInUse()

	// ⚡ When far more lines are read than it can remember texts of, and nobody keeps them
	var first, last Record
	complete := 0
	for i := range lines {
		want := fieldsOf(i)
		last, _ = schema.Add(fmt.Appendf(nil, `{"service":%q,"id":%q,"error":%q}`, want["service"], want["id"], want["error"]))
		if i == 0 {
			first = last
		}
		if reflect.DeepEqual(want, maps.Collect(last.All())) {
			complete++
		}
	}
	used := memoryInUse() - before
	runtime.KeepAlive(schema)

	// 🎯 Then only a few megabytes stay in use, every line came through with its own ID and
	//    full error text, and its values are only in the line itself
	assert.Less(t, used, most)
	assert.Equal(t, lines, complete)
	assert.Equal(t, 1, copiesOfNames(first, last)["service"])
	assert.Empty(t, valuesOutsideTheirLine(first, last))
}

func TestReadsALineWithVeryManyFields(t *testing.T) {
	const (
		fields = 5000
		most   = 24 << 20 // bytes
	)
	// 🎬 Given a line that uses IDs as names, such as a count for each user
	counts := map[string]int{}
	for i := range fields {
		counts[fmt.Sprint("user-", i)] = i
	}
	line, err := json.Marshal(counts)
	require.NoError(t, err)
	schema := New()
	before := memoryInUse()

	// ⚡ When it is read
	record, ok := schema.Add(line)
	used := memoryInUse() - before
	runtime.KeepAlive(schema)

	// 🎯 Then all its fields are there, for a few kilobytes each
	require.True(t, ok)
	assert.Len(t, maps.Collect(record.All()), fields)
	assert.Less(t, used, most)
}

// copiesOfNames counts in how many places in memory each name is.
func copiesOfNames(records ...Record) map[string]int {
	places := map[string]map[*byte]bool{}
	for _, record := range records {
		for name := range record.All() {
			if places[name] == nil {
				places[name] = map[*byte]bool{}
			}
			places[name][unsafe.StringData(name)] = true
		}
	}
	copies := map[string]int{}
	for name, at := range places {
		copies[name] = len(at)
	}
	return copies
}

func valuesOutsideTheirLine(records ...Record) []string {
	var outside []string
	for _, record := range records {
		start := uintptr(unsafe.Pointer(unsafe.StringData(record.Text())))
		for _, value := range record.All() {
			text, ok := value.(string)
			if at := uintptr(unsafe.Pointer(unsafe.StringData(text))); ok && (at < start || at >= start+uintptr(len(record.Text()))) {
				outside = append(outside, text)
			}
		}
	}
	return outside
}

func memoryInUse() int {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return int(stats.HeapAlloc)
}
