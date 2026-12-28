package tabs

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

const (
	info  = `{"level":"info","msg":"order placed","service":"checkout"}`
	debug = `{"level":"debug","msg":"cache read","service":"search"}`
	fail  = `{"level":"error","msg":"no stock","service":"checkout"}`
)

func TestShowsWhatIsNewInOtherTabs(t *testing.T) {
	// 🎬 Given a log with an open tab and another one with only errors
	log := open(t, info, fail)
	log.tabs.Create()
	log.filter("level=error")
	log.tabs.Switch(0)

	// ⚡ When a normal line and an error arrive
	log.add(info, fail)

	// 🎯 Then the other tab counts only the error as unread, and says it is bad,
	//    until it is opened
	errors := log.tabs.All()[1]
	assert.Equal(t, 1, errors.Unread)
	assert.True(t, errors.Bad)
	assert.Zero(t, log.tabs.Open().Unread)
	log.tabs.Switch(1)
	assert.Zero(t, errors.Unread)
	assert.Len(t, errors.Places, 2)
}

func TestLinesFromBeforeAreNotNew(t *testing.T) {
	// 🎬 Given two tabs on a log that is still being read
	log := open(t, info)
	log.tabs.Create()

	// ⚡ When older lines of that log come in
	log.arrive(true, fail, fail)

	// 🎯 Then no tab has anything unread
	assert.Zero(t, log.tabs.All()[0].Unread)
}

func TestKeepsYourPlace(t *testing.T) {
	t.Run("at the top", func(t *testing.T) {
		// 🎬 Given someone who looks at the newest line
		log := open(t, info, debug)

		// ⚡ When a line arrives
		log.add(fail)

		// 🎯 Then that one is selected
		assert.Equal(t, fail, log.tabs.Text())
		assert.Zero(t, log.tabs.Open().Above)
	})

	t.Run("anywhere else", func(t *testing.T) {
		// 🎬 Given someone who selected an older line
		log := open(t, info, debug)
		log.tabs.Select(1)

		// ⚡ When two lines arrive
		log.add(fail, debug)

		// 🎯 Then the same line stays selected, and the new ones above it are counted
		//    until they go back to the top
		assert.Equal(t, info, log.tabs.Text())
		assert.Equal(t, 2, log.tabs.Open().Above)
		log.tabs.Select(0)
		assert.Zero(t, log.tabs.Open().Above)
	})

	t.Run("with the oldest line first", func(t *testing.T) {
		// 🎬 Given someone who sorted the oldest line first
		log := open(t, info, debug)
		log.tabs.SortBy("time")

		// ⚡ When two lines arrive
		log.add(fail, debug)

		// 🎯 Then those are counted as below, until they go to the bottom
		assert.Zero(t, log.tabs.Open().Above)
		assert.Equal(t, 2, log.tabs.Open().Below)
		log.tabs.Select(3)
		assert.Zero(t, log.tabs.Open().Below)
	})
}

func TestPauses(t *testing.T) {
	// 🎬 Given a log that is paused
	log := open(t, info)
	log.tabs.Pause()

	// ⚡ When lines arrive, and it goes on later
	log.add(debug, fail)
	waiting, shown := log.tabs.Waiting(), len(log.tabs.Open().Places)
	log.tabs.Pause()

	// 🎯 Then they waited and were counted, and are all added in the end
	assert.Equal(t, 2, waiting)
	assert.Equal(t, 1, shown)
	assert.Zero(t, log.tabs.Waiting())
	assert.Len(t, log.tabs.Open().Places, 3)
}

func TestNamesATabAfterItsFilters(t *testing.T) {
	cases := map[string][]string{
		"Everything": nil,
		"Errors":     {"level=error"},
		"checkout · level ≥ warn · “placed”": {"service=checkout", "level>=warn", "placed"},
	}
	for name, filters := range cases {
		t.Run(name, func(t *testing.T) {
			// 🎬 Given a tab without a name
			log := open(t, info, fail)

			// ⚡ When it has these filters
			log.filter(filters...)

			// 🎯 Then they say what it is called, until someone gives it a name
			assert.Equal(t, name, log.tabs.Open().Title())
			log.tabs.Rename("Mine")
			assert.Equal(t, "Mine", log.tabs.Open().Title())
		})
	}
}

func TestSortsInThreeSteps(t *testing.T) {
	// 🎬 Given an unsorted tab
	log := open(t, info, fail, debug)

	// ⚡ When someone sorts by the level three times
	var first []string
	for range 3 {
		log.tabs.SortBy("level")
		first = append(first, log.tabs.Text())
	}

	// 🎯 Then the worst comes first, then the least bad, and then the newest again
	assert.Equal(t, []string{fail, debug, debug}, first)
	assert.Empty(t, log.tabs.Open().Query.Sort)
}

func TestChangesFilters(t *testing.T) {
	// 🎬 Given a tab with a filter
	log := open(t, info, fail, debug)
	log.filter("service=checkout")

	// ⚡ When it is added again, then flipped, and then removed
	log.filter("service=checkout")
	once := len(log.tabs.Open().Query.Filters)
	log.tabs.Flip(0)
	flipped := log.tabs.Text()
	log.tabs.RemoveFilter(0)

	// 🎯 Then it was there only once, flipping showed the other lines, and
	//    removing it shows everything
	assert.Equal(t, 1, once)
	assert.Equal(t, debug, flipped)
	assert.Len(t, log.tabs.Open().Places, 3)
}

func TestOnePeriodAtATime(t *testing.T) {
	// 🎬 Given a tab that is filtered on a time
	log := open(t, `{"time":"2026-12-27T14:00:00Z","level":"info"}`, `{"time":"2026-12-27T15:00:00Z","level":"info"}`)
	log.filter("time last 1h", "level=info")

	// ⚡ When someone zooms in on a period
	from := time.Date(2026, 12, 27, 13, 30, 0, 0, time.UTC)
	log.tabs.Zoom(from, from.Add(time.Hour))

	// 🎯 Then that replaces the earlier time, and keeps the other filter
	assert.Len(t, log.tabs.Open().Query.Filters, 2)
	assert.Len(t, log.tabs.Open().Places, 1)
}

func TestChoosesColumns(t *testing.T) {
	// 🎬 Given a tab whose columns nobody changed
	line := `{"service":"checkout","status":200,"region":"eu","trace":"a"}`
	log := open(t, line, strings.NewReplacer("checkout", "auth", "200", "500", "eu", "us", `"a"`, `"b"`).Replace(line))
	usual := log.tabs.Open().Columns

	// ⚡ When someone hides a column, and then filters on a field without one
	log.tabs.ToggleColumn(usual[0])
	hidden := log.tabs.Open().Columns
	log.filter(usual[0] + "=checkout")

	// 🎯 Then only that column goes away, and the filter brings it back in front
	require.NotEmpty(t, usual)
	assert.Equal(t, usual[1:], hidden)
	assert.Equal(t, usual, log.tabs.Open().Columns)
}

type testLog struct {
	t      *testing.T
	tabs   *Tabs
	schema *schema.Schema
}

func open(t *testing.T, lines ...string) testLog {
	t.Helper()
	log := testLog{t, New(time.Date(2026, 12, 27, 15, 30, 0, 0, time.UTC)), schema.New()}
	log.arrive(true, lines...)
	return log
}

func (l testLog) add(lines ...string) { l.arrive(false, lines...) }

func (l testLog) arrive(old bool, lines ...string) {
	l.t.Helper()
	a := Arrival{Old: old, Texts: lines}
	for _, line := range lines {
		record, ok := l.schema.File("app.log").Add([]byte(line))
		require.True(l.t, ok)
		a.Lines = append(a.Lines, query.Line{File: "app.log", Record: record})
	}
	a.Summary, a.Layout = l.schema.Summary(10), l.schema.Layout()
	l.tabs.Add(a)
	if !l.tabs.Paused() {
		l.tabs.Refresh()
	}
}

func (l testLog) filter(texts ...string) {
	l.t.Helper()
	for _, text := range texts {
		f, err := query.Read(text, l.tabs.Summary(), l.tabs.Now())
		require.NoError(l.t, err)
		l.tabs.Filter(f, len(l.tabs.Open().Query.Filters))
	}
}
