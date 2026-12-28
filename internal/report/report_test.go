package report

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

var lines = []string{
	`{"time":"2026-12-27T14:01:00Z","level":"info","msg":"paid","service":"checkout","ms":40,"tags":["gift"]}`,
	`{"time":"2026-12-27T14:02:00Z","level":"error","msg":"timeout <retry>","service":"checkout","ms":3000}`,
	`{"time":"2026-12-27T14:07:00Z","level":"error","msg":"timeout","service":"search","ms":2000}`,
	`{"time":"2026-12-27T14:08:00Z","level":"error","msg":"no stock","service":"checkout"}`,
}

func TestGivesTheLinesThatMatch(t *testing.T) {
	cases := []struct {
		name string
		ask  Question
		want []string
	}{
		{"all of them, the newest first", Question{}, []string{lines[3], lines[2], lines[1], lines[0]}},
		{"those that match every filter", Question{Queries: []string{"level>=error", "service=checkout"}}, []string{lines[3], lines[1]}},
		{"the oldest first", Question{Ascending: true, Limit: 1}, []string{lines[0]}},
		{"sorted by a field", Question{Sort: "ms", Limit: 2}, []string{lines[1], lines[2]}},
		{"none", Question{Queries: []string{"zebra"}}, nil},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, answer(t, tt.ask)) })
	}
}

func TestGivesOnlyTheSelectedFields(t *testing.T) {
	// 🎬 Given lines of which some do not have every field
	// ⚡ When someone selects fields, by the names in the log or by what they are
	got := answer(t, Question{Select: []string{"service", "message", "ms", "tags"}, Ascending: true})

	// 🎯 Then every line has those fields, in that order, as they were logged
	assert.Equal(t, []string{
		`{"service":"checkout","message":"paid","ms":40,"tags":["gift"]}`,
		`{"service":"checkout","message":"timeout <retry>","ms":3000,"tags":null}`,
		`{"service":"search","message":"timeout","ms":2000,"tags":null}`,
		`{"service":"checkout","message":"no stock","ms":null,"tags":null}`,
	}, got)
}

func TestCountsLines(t *testing.T) {
	cases := []struct {
		name string
		ask  Question
		want []string
	}{
		{"per value, the most common first", Question{CountBy: []string{"service"}}, []string{
			`{"service":"checkout","lines":3}`, `{"service":"search","lines":1}`,
		}},
		{"per combination of values", Question{CountBy: []string{"service", "level"}, Limit: 1}, []string{
			`{"service":"checkout","level":"error","lines":2}`,
		}},
		{"per period, in order", Question{Every: 5 * time.Minute, Queries: []string{"level=error"}}, []string{
			`{"time":"2026-12-27T14:00:00Z","lines":1}`, `{"time":"2026-12-27T14:05:00Z","lines":2}`,
		}},
		{"per period and value", Question{Every: time.Hour, CountBy: []string{"service"}}, []string{
			`{"time":"2026-12-27T14:00:00Z","service":"checkout","lines":3}`,
			`{"time":"2026-12-27T14:00:00Z","service":"search","lines":1}`,
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, answer(t, tt.ask)) })
	}
}

func TestCountsTheSameLevelOnce(t *testing.T) {
	// 🎬 Given files that write a level in their own way
	s := schema.New()
	log := query.Log{Now: time.Now()}
	for file, line := range map[string]string{"a.log": `{"level":"error"}`, "b.log": `{"severity":"ERROR"}`} {
		for range 3 {
			record, _ := s.File(file).Add([]byte(line))
			log.Lines = append(log.Lines, query.Line{File: file, Record: record})
		}
	}
	log.Summary = s.Summary(10)

	// ⚡ When someone counts lines per level
	got, err := Answer(log, make([]string, len(log.Lines)), Question{CountBy: []string{"level"}})

	// 🎯 Then they are counted together
	require.NoError(t, err)
	assert.Equal(t, []string{`{"level":"error","lines":6}`}, got)

	// 🎯 And also when the fields are described
	fields, err := Answer(log, nil, Question{Fields: true})
	require.NoError(t, err)
	assert.Contains(t, fields, `{"name":"level","type":"level","lines":6,"values":[{"text":"error","lines":6}]}`)
}

func TestDescribesTheFields(t *testing.T) {
	assert.Equal(t, []string{
		`{"name":"time","type":"time","lines":4}`,
		`{"name":"level","type":"level","lines":4,"values":[{"text":"error","lines":3},{"text":"info","lines":1}]}`,
		`{"name":"message","type":"text","lines":4,"values":[{"text":"paid","lines":1},{"text":"timeout <retry>","lines":1},{"text":"timeout","lines":1},{"text":"no stock","lines":1}]}`,
		`{"name":"service","type":"text","lines":4,"values":[{"text":"checkout","lines":3},{"text":"search","lines":1}]}`,
		`{"name":"ms","type":"number","lines":3,"lowest":40,"highest":3000}`,
		`{"name":"tags","type":"list","lines":1,"values":[{"text":"gift","lines":1}]}`,
	}, answer(t, Question{Fields: true}))
}

func TestSaysWhatIsWrongWithAQuestion(t *testing.T) {
	cases := []struct {
		name    string
		ask     Question
		message string
	}{
		{"a filter on a field that is not there", Question{Queries: []string{"servce=checkout"}}, `no field called "servce", see --fields, or put quotes around the filter to search for it as text`},
		{"a value that does not fit", Question{Queries: []string{"ms>slow"}}, "ms needs a number, such as 30"},
		{"selecting a field that is not there", Question{Select: []string{"servce"}}, `no field called "servce", see --fields`},
		{"sorting by one", Question{Sort: "servce"}, `no field called "servce", see --fields`},
		{"counting by one", Question{CountBy: []string{"servce"}}, `no field called "servce", see --fields`},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			log, texts := sample()
			_, err := Answer(log, texts, tt.ask)
			assert.EqualError(t, err, tt.message)
		})
	}

	t.Run("quotes search for text that looks like a filter", func(t *testing.T) {
		assert.Empty(t, answer(t, Question{Queries: []string{`"servce=checkout"`}}))
	})
}

func sample() (query.Log, []string) {
	s := schema.New()
	log := query.Log{Now: time.Date(2026, 12, 27, 17, 0, 0, 0, time.UTC)}
	for _, line := range lines {
		record, _ := s.Add([]byte(line))
		log.Lines = append(log.Lines, query.Line{Record: record})
	}
	log.Summary = s.Summary(10)
	return log, lines
}

func answer(t *testing.T, ask Question) []string {
	t.Helper()
	log, texts := sample()
	got, err := Answer(log, texts, ask)
	require.NoError(t, err)
	return got
}
