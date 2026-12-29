package schema

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSortsByWhatTheValuesMean(t *testing.T) {
	missing := recordOf(map[string]any{})
	duration := func(v any) Record { return recordOf(map[string]any{"duration": v}) }
	level := func(v any) Record { return recordOf(map[string]any{"level": v}) }
	at := func(v any) Record { return recordOf(map[string]any{"at": v}) }
	city := func(v any) Record { return recordOf(map[string]any{"city": v}) }

	cases := []struct {
		name     string
		field    Field
		records  []Record
		up, down []Record
	}{
		{
			// 🎬 Given durations, of which one is "N/A" and one is missing
			// ⚡ When the lines are sorted by duration, up and then down
			// 🎯 Then the numbers come first in the asked order, and both times
			//    "N/A" follows and the line without a duration is last
			name:    "odd and missing values stay at the bottom",
			field:   Field{Name: "duration", Type: Number},
			records: []Record{missing, duration(json.Number("40")), duration("N/A"), duration(json.Number("120")), duration(json.Number("9"))},
			up:      []Record{duration(json.Number("9")), duration(json.Number("40")), duration(json.Number("120")), duration("N/A"), missing},
			down:    []Record{duration(json.Number("120")), duration(json.Number("40")), duration(json.Number("9")), duration("N/A"), missing},
		},
		{
			// 🎬 Given lines with different log levels
			// ⚡ When they are sorted by level, up and then down
			// 🎯 Then they go by how serious they are, not by alphabet
			name:    "levels go by seriousness",
			field:   Field{Name: "level", Type: Level},
			records: []Record{level("warn"), level("error"), level("debug"), level("info")},
			up:      []Record{level("debug"), level("info"), level("warn"), level("error")},
			down:    []Record{level("error"), level("warn"), level("info"), level("debug")},
		},
		{
			// 🎬 Given times from places with different clocks
			// ⚡ When the lines are sorted by time, up and then down
			// 🎯 Then they follow the actual moment, not the text
			name:    "times go by the actual moment",
			field:   Field{Name: "at", Type: Time},
			records: []Record{at("2026-12-27T15:00:02Z"), at("2026-12-27T10:00:03-05:00"), at("2026-12-27T16:00:01+01:00")},
			up:      []Record{at("2026-12-27T16:00:01+01:00"), at("2026-12-27T15:00:02Z"), at("2026-12-27T10:00:03-05:00")},
			down:    []Record{at("2026-12-27T10:00:03-05:00"), at("2026-12-27T15:00:02Z"), at("2026-12-27T16:00:01+01:00")},
		},
		{
			// 🎬 Given texts, some with capitals and some without
			// ⚡ When the lines are sorted by that text, up and then down
			// 🎯 Then they go by alphabet, ignoring capitals
			name:    "text ignores capitals",
			field:   Field{Name: "city", Type: Text},
			records: []Record{city("Zwolle"), city("amsterdam"), city("Leiden")},
			up:      []Record{city("amsterdam"), city("Leiden"), city("Zwolle")},
			down:    []Record{city("Zwolle"), city("Leiden"), city("amsterdam")},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			up, down := slices.Clone(tt.records), slices.Clone(tt.records)

			slices.SortStableFunc(up, tt.field.Order(false))
			slices.SortStableFunc(down, tt.field.Order(true))

			assert.Equal(t, tt.up, up)
			assert.Equal(t, tt.down, down)
		})
	}
}

func recordOf(fields map[string]any) Record {
	line, _ := json.Marshal(fields)
	record, _ := New().Add(line)
	return record
}
