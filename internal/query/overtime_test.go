package query

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCountsLinesOverTime(t *testing.T) {
	// 🎬 Given lines that arrived out of order, some of them errors or fatal errors, one
	//    without a time, and a filter that leaves out some lines, such as the first and last
	log := logOf(t,
		`{"time":"2026-12-27T14:10:00Z","level":"fatal","service":"checkout"}`,
		`{"time":"2026-12-27T14:05:00Z","level":"info","service":"checkout"}`,
		`{"time":"2026-12-27T15:00:00Z","level":"info","service":"checkout"}`,
		`{"time":"2026-12-27T14:40:00Z","level":"error","service":"checkout"}`,
		`{"time":"2026-12-27T14:00:00Z","level":"error","service":"auth"}`,
		`{"level":"error","service":"checkout"}`,
		`{"time":"2026-12-27T15:00:00Z","level":"error","service":"auth"}`,
	)
	filters := typed(t, log, "service=checkout")

	// ⚡ When the lines are counted over time, and again after adding a filter on a time range
	at := func(minute int) time.Time { return time.Date(2026, 12, 27, 14, minute, 0, 0, time.UTC) }
	zoomed := append(typed(t, log, "service=checkout"), InPeriod(at(0), at(20)))
	whole := OverTime(log, filters, 4)
	period := OverTime(log, zoomed, 4)

	// 🎯 Then the whole log, and the second time only that range, is divided into equal parts.
	//    Each has its number of matching lines and how many of those are errors or worse,
	//    and quiet parts have none. Asking for the time range of a part gives exactly the
	//    lines it counted, also for the last part
	assert.Equal(t, []counted{{2, 1}, {0, 0}, {1, 1}, {1, 0}}, countsOf(whole))
	assert.Equal(t, []counted{{0, 0}, {1, 0}, {1, 1}, {0, 0}}, countsOf(period))
	for _, part := range whole {
		assert.Equal(t, part.Lines, Count(log, append(typed(t, log, "service=checkout"), InPeriod(part.From, part.To))))
	}
}

type counted struct{ lines, errors int }

func countsOf(parts []Part) []counted {
	var counts []counted
	for _, part := range parts {
		counts = append(counts, counted{part.Lines, part.Errors})
	}
	return counts
}
