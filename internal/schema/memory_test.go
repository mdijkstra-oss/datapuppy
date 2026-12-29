package schema

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

func TestKeepsRepeatedTextOnce(t *testing.T) {
	// 🎬 Given a log made of two files, whose lines don't all have the same fields, but do
	//    share some names and short texts, at the top level and in nested fields
	schema := New()
	shop := []string{`{"service":"checkout","level":"info","http":{"method":"POST"}}`}
	mail := []string{`{"attempt":3,"http":{"method":"POST"},"service":"checkout"}`}

	// ⚡ When both files are read
	records := append(addAll(schema.File("shop.log"), shop), addAll(schema.File("mail.log"), mail)...)

	// 🎯 Then each name and short text they share is in memory once for the whole log
	assert.Equal(t, map[string]int{
		"service": 1, "checkout": 1, "http.method": 1, "POST": 1, "level": 1, "info": 1, "attempt": 1,
	}, copiesOf(records...))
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
		if reflect.DeepEqual(want, last.Fields) {
			complete++
		}
	}
	used := memoryInUse() - before
	runtime.KeepAlive(schema)

	// 🎯 Then only a few megabytes stay in use, every line came through with its own ID and
	//    full error text, and the service is still in memory once
	assert.Less(t, used, most)
	assert.Equal(t, lines, complete)
	assert.Equal(t, 1, copiesOf(first, last)["checkout"])
}

// copiesOf counts in how many places in memory each name and text is.
func copiesOf(records ...Record) map[string]int {
	places := map[string]map[*byte]bool{}
	add := func(text string) {
		if places[text] == nil {
			places[text] = map[*byte]bool{}
		}
		places[text][unsafe.StringData(text)] = true
	}
	for _, record := range records {
		for name, value := range record.Fields {
			add(name)
			if text, ok := value.(string); ok {
				add(text)
			}
		}
	}
	copies := map[string]int{}
	for text, at := range places {
		copies[text] = len(at)
	}
	return copies
}

func memoryInUse() int {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return int(stats.HeapAlloc)
}
