package source

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"structured-logs-tui/internal/logs"
)

func TestFollowsAFile(t *testing.T) {
	t.Run("new lines arrive", func(t *testing.T) {
		// 🎬 Given an open log file, whose lines have all arrived in order
		path := logFile(t, `{"msg":"one"}`+"\n"+`{"msg":"two"}`+"\n")
		stream, err := Follow(t.Context(), path)
		require.NoError(t, err)
		require.Equal(t, received{messages("one", "two"), 2}, receive(t, stream, 2))

		// ⚡ When the app that writes it adds more lines
		add(t, path, `{"msg":"three"}`+"\n"+`{"msg":"four"}`+"\n")

		// 🎯 Then only the new lines arrive, and the summary covers old and new
		assert.Equal(t, received{messages("three", "four"), 4}, receive(t, stream, 2))
	})

	t.Run("a half-written line waits for the rest", func(t *testing.T) {
		// 🎬 Given an open log file in which the app has written only half of a line
		path := logFile(t, `{"msg":"one"}`+"\n"+`{"msg":"t`)
		stream, err := Follow(t.Context(), path)
		require.NoError(t, err)
		require.Equal(t, received{messages("one"), 1}, receive(t, stream, 1))
		requireNothingYet(t, stream)

		// ⚡ When the app writes the other half
		add(t, path, `wo"}`+"\n")

		// 🎯 Then the line arrives once, in one piece
		assert.Equal(t, received{messages("two"), 2}, receive(t, stream, 1))
		requireNothingYet(t, stream)
	})

	t.Run("a file that starts over is still followed", func(t *testing.T) {
		// 🎬 Given an open log file
		path := logFile(t, `{"msg":"first run"}`+"\n"+`{"msg":"still the first run"}`+"\n")
		stream, err := Follow(t.Context(), path)
		require.NoError(t, err)
		receive(t, stream, 2)

		// ⚡ When the app restarts and starts the file again from empty
		require.NoError(t, os.WriteFile(path, []byte(`{"msg":"second run"}`+"\n"), 0o600))

		// 🎯 Then the lines of the new run arrive too
		assert.Equal(t, received{messages("second run"), 3}, receive(t, stream, 1))
	})
}

func TestReadsAPipe(t *testing.T) {
	// 🎬 Given a program that keeps running and pipes its log to us
	output, program, err := os.Pipe()
	require.NoError(t, err)
	stream := Read(t.Context(), output)

	// ⚡ When it writes a line, and later stops
	_, err = io.WriteString(program, `{"msg":"one"}`+"\n")
	require.NoError(t, err)
	whileRunning := receive(t, stream, 1)
	require.NoError(t, program.Close())

	// 🎯 Then the line arrives while the program is still running,
	//    and we are told when there is nothing more to come
	assert.Equal(t, received{messages("one"), 1}, whileRunning)
	requireEnded(t, stream)
	assert.NoError(t, stream.Err())
}

func TestManyLinesArriveTogether(t *testing.T) {
	// 🎬 Given a log file with many thousands of lines
	const lines = 20_000
	path := logFile(t, strings.Repeat(`{"msg":"one of many"}`+"\n", lines))

	// ⚡ When it is opened
	stream, err := Follow(t.Context(), path)
	require.NoError(t, err)
	var sizes []int
	for total := 0; total < lines; {
		update := next(t, stream)
		sizes = append(sizes, len(update.Records))
		total += len(update.Records)
	}

	// 🎯 Then the first lines arrive before the whole file is read,
	//    and there are far fewer updates than lines, so the screen can keep up
	assert.Less(t, sizes[0], lines)
	assert.Less(t, len(sizes), lines/100)
}

func TestAcceptsLogs(t *testing.T) {
	cases := []struct {
		name    string
		content string
		added   string // after the file is opened
		records []logs.Record
	}{
		{
			// 🎬 Given a log that starts with some plain text, such as a startup notice
			// ⚡ When it is opened
			// 🎯 Then it is accepted, and its JSON lines arrive
			name:    "text before the first JSON line",
			content: "Loading settings...\nListening on port 8080\n" + `{"msg":"one"}` + "\n",
			records: messages("one"),
		},
		{
			// 🎬 Given JSON lines without a time, level or message
			// ⚡ When they are opened
			// 🎯 Then they are accepted like any other log
			name:    "no time, level or message",
			content: `{"city":"Leiden"}` + "\n",
			records: []logs.Record{{Fields: map[string]any{"city": "Leiden"}}},
		},
		{
			// 🎬 Given a log file that is still empty, because the app has not logged yet
			// ⚡ When it is opened and the app logs its first line
			// 🎯 Then the file is accepted, and the line arrives
			name:    "nothing logged yet",
			added:   `{"msg":"one"}` + "\n",
			records: messages("one"),
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			path := logFile(t, tt.content)

			stream, err := Follow(t.Context(), path)
			require.NoError(t, err)
			add(t, path, tt.added)

			assert.Equal(t, received{tt.records, 1}, receive(t, stream, 1))
		})
	}
}

func TestRefusesWhatIsNotALog(t *testing.T) {
	// 🎬 Given a text file without any JSON lines
	path := logFile(t, "Shopping list\n- milk\n- bread\n")

	// ⚡ When it is opened
	_, err := Follow(t.Context(), path)

	// 🎯 Then it is refused, with a message that says what was expected
	require.ErrorIs(t, err, ErrNotALog)
	assert.EqualError(t, err, path+": no JSON lines found, a log needs one JSON object per line")
}

const patience = 5 * time.Second

// received is what came in, over one or more updates.
type received struct {
	Records    []logs.Record
	LinesSoFar int // in the latest summary
}

func receive(t *testing.T, stream *Stream, records int) received {
	t.Helper()
	var r received
	for len(r.Records) < records {
		update := next(t, stream)
		r.Records = append(r.Records, update.Records...)
		r.LinesSoFar = update.Summary.Lines
	}
	return r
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

func requireNothingYet(t *testing.T, stream *Stream) {
	t.Helper()
	select {
	case update := <-stream.Updates():
		require.Fail(t, "something came in too early", fmt.Sprint(update.Records))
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

func messages(texts ...string) []logs.Record {
	var records []logs.Record
	for _, text := range texts {
		records = append(records, logs.Record{Fields: map[string]any{"msg": text}})
	}
	return records
}

func logFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.log")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func add(t *testing.T, path, content string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = io.WriteString(file, content)
	require.NoError(t, err)
	require.NoError(t, file.Close())
}
