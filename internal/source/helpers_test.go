package source

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

const patience = 5 * time.Second

// received is what came in, over one or more updates.
type received struct {
	Records []schema.Record
	Total   int // lines so far, in the latest update
}

func receive(t *testing.T, stream *Stream, count int) received {
	t.Helper()
	lines, last := receiveLines(t, stream, count)
	r := received{Total: last.Summary.Lines}
	for _, line := range lines {
		r.Records = append(r.Records, line.Record)
	}
	return r
}

func receiveLines(t *testing.T, stream *Stream, count int) (lines []Line, last Update) {
	t.Helper()
	for len(lines) < count {
		last = next(t, stream)
		lines = append(lines, last.Lines...)
	}
	return lines, last
}

func next(t *testing.T, stream *Stream) Update {
	t.Helper()
	select {
	case update, ok := <-stream.Updates():
		require.True(t, ok, "the stream ended too early")
		return update
	case <-time.After(patience):
		require.Fail(t, "no update came in")
		return Update{}
	}
}

func explain(summary schema.Summary, lines []Line) []schema.Explained {
	var explained []schema.Explained
	for _, line := range lines {
		explained = append(explained, summary.Explain(line.File, line.Record))
	}
	return explained
}

func requireNothingYet(t *testing.T, stream *Stream) {
	t.Helper()
	select {
	case update := <-stream.Updates():
		require.Fail(t, "something came in too early", fmt.Sprint(update.Lines))
	case <-time.After(300 * time.Millisecond):
	}
}

func requireEnded(t *testing.T, stream *Stream) {
	t.Helper()
	select {
	case _, open := <-stream.Updates():
		require.False(t, open, "an update came in after the end")
	case <-time.After(patience):
		require.Fail(t, "the stream did not end")
	}
}

func messages(texts ...string) []schema.Record {
	var records []schema.Record
	for _, text := range texts {
		records = append(records, record(says(text)))
	}
	return records
}

func record(line string) schema.Record {
	record, _ := schema.New().Add([]byte(line))
	return record
}

// says gives a line of JSON for each message.
func says(texts ...string) string {
	var lines strings.Builder
	for _, text := range texts {
		fmt.Fprintf(&lines, `{"msg":%q}`+"\n", text)
	}
	return lines.String()
}

func manyLines(count int, text string) string {
	texts := make([]string, count)
	for i := range texts {
		texts[i] = fmt.Sprint(text, " ", i)
	}
	return says(texts...)
}

func from(file string, texts ...string) []Line {
	var lines []Line
	for _, record := range messages(texts...) {
		lines = append(lines, Line{File: file, Record: record})
	}
	return lines
}

func logFile(t *testing.T, content string) string {
	t.Helper()
	return write(t, t.TempDir(), "app.log", content)
}

func write(t *testing.T, folder, name, content string) string {
	t.Helper()
	path := filepath.Join(folder, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

// replace keeps the old file under another name, like log rotation does.
func replace(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.Rename(path, path+".1"))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

// link points a name at another file in the folder, also if it pointed elsewhere.
func link(t *testing.T, folder, name, target string) {
	t.Helper()
	path := filepath.Join(folder, name)
	if err := os.Remove(path); err != nil {
		require.ErrorIs(t, err, os.ErrNotExist)
	}
	require.NoError(t, os.Symlink(target, path))
}

func add(t *testing.T, path, content string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = io.WriteString(file, content)
	require.NoError(t, err)
	require.NoError(t, file.Close())
}
