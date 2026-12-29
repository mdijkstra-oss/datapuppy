package main

import (
	"context"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/source"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/viewer"
)

// These run with `make bench`, on the log in BENCH_LOG. Look at both after a change,
// because work that is left out of loading can come back in the filters.

// BenchmarkLoad is the time until every line is in, and the memory that the app then
// needs to keep the log open.
func BenchmarkLoad(b *testing.B) {
	lines := linesInLog(b)
	for b.Loop() {
		b.StopTimer()
		before := memoryInUse()
		b.StartTimer()
		log := load(b, lines)
		b.StopTimer()
		b.ReportMetric(float64(memoryInUse()-before)/1e6, "MB-held")
		log.close()
		b.StartTimer()
	}
}

// BenchmarkAcceptFilter is the time that enter takes for a word in any field, which
// searches, sorts and makes the chart again.
func BenchmarkAcceptFilter(b *testing.B) {
	log := load(b, linesInLog(b))
	defer log.close()
	log.press('/', "/")
	for b.Loop() {
		b.StopTimer()
		for _, letter := range "timeout" {
			log.press(letter, string(letter))
		}
		b.StartTimer()
		log.press(tea.KeyEnter, "")
		b.StopTimer()
		require.True(b, strings.Contains(log.app.View().Content, "“timeout”"), "there is no tab with this filter")
		log.press(tea.KeyLeft, "")
		log.press(tea.KeyBackspace, "")
		b.StartTimer()
	}
}

// openLog is a log in the real app, without a terminal around it.
type openLog struct {
	app    *viewer.Model
	stream *source.Stream
	stop   context.CancelFunc
}

// load follows the log as the app does, until this many lines are in.
func load(b *testing.B, lines int) openLog {
	b.Helper()
	ctx, stop := context.WithCancel(b.Context())
	stream, err := source.Follow(ctx, os.Getenv("BENCH_LOG"))
	require.NoError(b, err)
	log := openLog{viewer.New("bench", time.Now), stream, stop}
	log.app.Update(tea.WindowSizeMsg{Width: 150, Height: 42})
	for lines > 0 {
		update, more := <-stream.Updates()
		require.True(b, more, "the log ended early: %v", stream.Err())
		log.app.Update(viewer.ArrivedMsg{Arrival: arrivalOf(update)})
		lines -= len(update.Lines)
	}
	return log
}

func (l openLog) press(key rune, text string) { l.app.Update(tea.KeyPressMsg{Code: key, Text: text}) }

// close also keeps the log in memory until here.
func (l openLog) close() {
	l.stop()
	for range l.stream.Updates() { // until it has stopped
	}
	runtime.KeepAlive(l.app)
}

func linesInLog(b *testing.B) int {
	b.Helper()
	if os.Getenv("BENCH_LOG") == "" {
		b.Skip("run this with `make bench`")
	}
	lines, err := countLines()
	require.NoError(b, err)
	return lines
}

// countLines leaves out what the app leaves out, such as lines that came in before.
var countLines = sync.OnceValues(func() (lines int, err error) {
	stream, err := source.ReadAll(context.Background(), os.Getenv("BENCH_LOG"))
	if err != nil {
		return 0, err
	}
	for update := range stream.Updates() {
		lines += len(update.Lines)
	}
	return lines, stream.Err()
})

// memoryInUse cleans up first, so that only what is still needed counts.
func memoryInUse() uint64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}
