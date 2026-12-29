package source

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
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

	t.Run("a whole last line without a line end arrives", func(t *testing.T) {
		// 🎬 Given a log file that does not end with a line end
		path := logFile(t, `{"msg":"one"}`+"\n"+`{"msg":"two"}`)

		// ⚡ When it is opened, and the app goes on writing
		stream, err := Follow(t.Context(), path)
		require.NoError(t, err)
		atFirst := receive(t, stream, 2)
		add(t, path, "\n"+`{"msg":"three"}`+"\n")

		// 🎯 Then the last line arrives too, and only once
		assert.Equal(t, received{messages("one", "two"), 2}, atFirst)
		assert.Equal(t, received{messages("three"), 3}, receive(t, stream, 1))
	})
}

func TestReadsWhatIsThere(t *testing.T) {
	// 🎬 Given a folder with two logs, and a file that is not a log
	folder := t.TempDir()
	write(t, folder, "a.log", `{"msg":"one"}`+"\n")
	write(t, folder, "b.log", `{"msg":"two"}`)
	write(t, folder, "notes.txt", strings.Repeat("no log\n", 200))

	// ⚡ When it is read without following it
	stream, err := ReadAll(t.Context(), folder)
	require.NoError(t, err)
	got := receive(t, stream, 2)

	// 🎯 Then all lines arrive, and the stream ends
	assert.Equal(t, received{messages("one", "two"), 2}, got)
	_, more := <-stream.Updates()
	assert.False(t, more)
	assert.NoError(t, stream.Err())
}

func TestFollowsAFolder(t *testing.T) {
	t.Run("several logs arrive as one", func(t *testing.T) {
		// 🎬 Given a folder with the logs of two services that name their time, level and
		//    message differently, and a text file
		folder := t.TempDir()
		write(t, folder, "api.log", `{"ts":1798383601,"level":30,"msg":"page shown","path":"/cart"}`+"\n")
		write(t, folder, "mail.log", `{"timestamp":"2026-12-27T15:00:02Z","severity":"ERROR","message":"mail failed","attempt":3}`+"\n")
		write(t, folder, "notes.txt", "- milk\n- bread\n")

		// ⚡ When the folder is opened
		stream, err := Follow(t.Context(), folder)
		require.NoError(t, err)
		lines, last := receiveLines(t, stream, 2)

		// 🎯 Then the lines of both arrive as one log, each with its own time, level,
		//    message and file name, and the text file is skipped
		assert.Equal(t, []Line{
			{File: "api.log", Record: schema.Record{Fields: map[string]any{
				"ts": json.Number("1798383601"), "level": json.Number("30"), "msg": "page shown", "path": "/cart",
			}}},
			{File: "mail.log", Record: schema.Record{Fields: map[string]any{
				"timestamp": "2026-12-27T15:00:02Z", "severity": "ERROR", "message": "mail failed", "attempt": json.Number("3"),
			}}},
		}, lines)
		assert.Equal(t, []schema.Explained{
			{Time: time.Date(2026, 12, 27, 15, 0, 1, 0, time.UTC), Level: "30", Severity: schema.Info, Message: "page shown"},
			{Time: time.Date(2026, 12, 27, 15, 0, 2, 0, time.UTC), Level: "ERROR", Severity: schema.Error, Message: "mail failed"},
		}, explain(last.Summary, lines))
		assert.Equal(t, []string{"path", "attempt"}, last.Summary.Columns)
		requireNothingYet(t, stream)
	})

	t.Run("a log that appears later is followed too", func(t *testing.T) {
		// 🎬 Given an open folder without any logs yet
		folder := t.TempDir()
		stream, err := Follow(t.Context(), folder)
		require.NoError(t, err)
		requireNothingYet(t, stream)

		// ⚡ When a service starts and creates its log there
		path := write(t, folder, "api.log", `{"msg":"one"}`+"\n")
		first := receive(t, stream, 1)
		add(t, path, `{"msg":"two"}`+"\n")

		// 🎯 Then that log is followed too
		assert.Equal(t, received{messages("one"), 1}, first)
		assert.Equal(t, received{messages("two"), 2}, receive(t, stream, 1))
	})
}

func TestLetsOthersDeleteALog(t *testing.T) {
	// 🎬 Given an open folder with a log that has been read
	folder := t.TempDir()
	path := write(t, folder, "app.log", says("one"))
	stream, err := Follow(t.Context(), folder)
	require.NoError(t, err)
	receive(t, stream, 1)

	// ⚡ When another program deletes the log, and starts a new one
	require.NoError(t, os.Remove(path))
	write(t, folder, "app.log", says("two"))

	// 🎯 Then we are not in its way, and the new line arrives
	assert.Equal(t, received{messages("two"), 2}, receive(t, stream, 1))
}

func TestSaysWhichFileCantBeRead(t *testing.T) {
	// 🎬 Given an open folder with a log that we may not read, and one that we may
	folder := t.TempDir()
	secret := write(t, folder, "a.log", says("secret"))
	path := write(t, folder, "b.log", says("one"))
	var mayRead atomic.Bool
	follower := newFollower(folder, true, false)
	follower.open = func(path string) (*os.File, error) {
		if path == secret && !mayRead.Load() {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrPermission}
		}
		return os.Open(path)
	}
	stream := start(t.Context(), follower.follow)

	// ⚡ When it is read, and the other log grows
	receive(t, stream, 1)
	add(t, path, says("two"))
	lines, last := receiveLines(t, stream, 1)

	// 🎯 Then the new line arrives, and we are told which file can't be read and why
	assert.Equal(t, from("b.log", "two"), lines)
	assert.Equal(t, []string{"a.log: permission denied"}, last.CantRead)

	// ⚡ When we may read it after all
	mayRead.Store(true)

	// 🎯 Then its lines arrive, and nothing is reported any more
	lines, last = receiveLines(t, stream, 1)
	assert.Equal(t, from("a.log", "secret"), lines)
	for len(last.CantRead) > 0 {
		last = next(t, stream)
	}
}

func TestShowsEachLineOnce(t *testing.T) {
	const (
		paid   = `{"time":"2026-12-27T14:00:00Z","msg":"paid"}` + "\n"
		failed = `{"time":"2026-12-27T14:00:01Z","msg":"failed"}` + "\n"
		many   = 20_000
	)
	cases := []struct {
		name    string
		open    string // in the folder, or empty for the folder itself
		given   func(t *testing.T, folder string)
		first   int // how many lines arrive at first
		happens func(t *testing.T, folder string)
		arrives []Line
	}{
		{
			// 🎬 Given an open log
			// ⚡ When the app restarts and starts it again from empty
			// 🎯 Then the lines of the new run arrive
			name: "a log that starts over", open: "app.log", first: 2,
			given: func(t *testing.T, folder string) {
				write(t, folder, "app.log", says("first run", "still the first run"))
			},
			happens: func(t *testing.T, folder string) { write(t, folder, "app.log", says("second run")) },
			arrives: from("app.log", "second run"),
		},
		{
			// 🎬 Given an open log
			// ⚡ When the app restarts, empties it, and at once writes more than was in it before
			// 🎯 Then all lines of the new run arrive, from the first one on
			name: "a log that starts over and is soon larger", open: "app.log", first: 1,
			given:   func(t *testing.T, folder string) { write(t, folder, "app.log", says("first run")) },
			happens: func(t *testing.T, folder string) { write(t, folder, "app.log", says("second run", "more")) },
			arrives: from("app.log", "second run", "more"),
		},
		{
			// 🎬 Given an open log
			// ⚡ When it is replaced by a new file with the same name
			// 🎯 Then the lines of the new file arrive
			name: "a log that is replaced", open: "app.log", first: 1,
			given:   func(t *testing.T, folder string) { write(t, folder, "app.log", says("old file")) },
			happens: func(t *testing.T, folder string) { replace(t, filepath.Join(folder, "app.log"), says("new file")) },
			arrives: from("app.log", "new file"),
		},
		{
			// 🎬 Given an open folder with a log
			// ⚡ When the log is renamed to keep it, and a new one starts under the old name
			// 🎯 Then only the new lines arrive, and the old ones don't come in again
			name: "a log that is renamed in an open folder", first: 1,
			given:   func(t *testing.T, folder string) { write(t, folder, "api.log", says("old")) },
			happens: func(t *testing.T, folder string) { replace(t, filepath.Join(folder, "api.log"), says("new")) },
			arrives: from("api.log", "new"),
		},
		{
			// 🎬 Given an open log that is really a link to the log of today
			// ⚡ When the link is pointed at the log of tomorrow
			// 🎯 Then the lines of tomorrow arrive, under the name of the link
			name: "a link that moves on to another log", open: "current.log", first: 1,
			given: func(t *testing.T, folder string) {
				write(t, folder, "today.log", says("today"))
				write(t, folder, "tomorrow.log", says("tomorrow"))
				link(t, folder, "current.log", "today.log")
			},
			happens: func(t *testing.T, folder string) { link(t, folder, "current.log", "tomorrow.log") },
			arrives: from("current.log", "tomorrow"),
		},
		{
			// 🎬 Given an open folder with a log of only the errors
			// ⚡ When a log of everything appears, with that same error in between, and
			//    another line that is in it twice
			// 🎯 Then only the lines that are not known yet arrive, each once
			name: "a log with some of the same lines", first: 1,
			given:   func(t *testing.T, folder string) { write(t, folder, "error.log", failed) },
			happens: func(t *testing.T, folder string) { write(t, folder, "all.log", paid+failed+paid+says("sent")) },
			arrives: []Line{
				{File: "all.log", Record: schema.Record{Fields: map[string]any{"time": "2026-12-27T14:00:00Z", "msg": "paid"}}},
				{File: "all.log", Record: messages("sent")[0]},
			},
		},
		{
			// 🎬 Given an open folder with a log of many thousands of lines, one of them huge
			// ⚡ When it is copied, and the copy gets one more line
			// 🎯 Then only that line arrives
			name: "a copy of a long log", first: 2*many + 1,
			given: func(t *testing.T, folder string) {
				huge := says(strings.Repeat("huge ", 200_000))
				write(t, folder, "app.log", manyLines(many, "early")+huge+manyLines(many, "late"))
			},
			happens: func(t *testing.T, folder string) {
				content, err := os.ReadFile(filepath.Join(folder, "app.log"))
				require.NoError(t, err)
				write(t, folder, "copy.log", string(content)+says("one more"))
			},
			arrives: from("copy.log", "one more"),
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			folder := t.TempDir()
			tt.given(t, folder)
			stream, err := Follow(t.Context(), filepath.Join(folder, tt.open))
			require.NoError(t, err)
			receiveLines(t, stream, tt.first)

			tt.happens(t, folder)
			lines, _ := receiveLines(t, stream, len(tt.arrives))

			assert.Equal(t, tt.arrives, lines)
			requireNothingYet(t, stream)
		})
	}
}

func TestKeepsUpWithThousandsOfLogs(t *testing.T) {
	// 🎬 Given an open folder with thousands of logs
	const logs = 2000
	folder := t.TempDir()
	var path string
	for i := range logs {
		path = write(t, folder, fmt.Sprintf("%d.log", i), says(fmt.Sprint("start ", i)))
	}
	stream, err := Follow(t.Context(), folder)
	require.NoError(t, err)
	receive(t, stream, logs)

	// ⚡ When an app adds a line to one of them, and another once that has arrived
	add(t, path, says("one"))
	receive(t, stream, 1)
	added := time.Now()
	add(t, path, says("two"))
	receive(t, stream, 1)

	// 🎯 Then the second one arrives within a second
	assert.Less(t, time.Since(added), time.Second)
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

func TestShowsEachLineOfAPipeOnce(t *testing.T) {
	// 🎬 Given a program that pipes the same line to us twice
	output := strings.NewReader(says("one", "one", "two"))

	// ⚡ When it is read
	stream := Read(t.Context(), output)

	// 🎯 Then that line arrives once
	assert.Equal(t, received{messages("one", "two"), 2}, receive(t, stream, 2))
	requireEnded(t, stream)
}

func TestExplainsEarlierLinesOnceMoreIsKnown(t *testing.T) {
	// 🎬 Given a log that starts with lines without a message, so that the first real
	//    line can't be explained yet
	path := logFile(t, `{"port":1}`+"\n"+`{"port":2}`+"\n"+`{"level":"error","msg":"no database"}`+"\n")
	stream, err := Follow(t.Context(), path)
	require.NoError(t, err)
	early, first := receiveLines(t, stream, 3)
	require.Equal(t, schema.Explained{}, explain(first.Summary, early)[2])

	// ⚡ When more normal lines arrive
	for attempt := range 3 {
		add(t, path, fmt.Sprintf(`{"level":"info","msg":"retrying","attempt":%d}`+"\n", attempt))
	}
	_, last := receiveLines(t, stream, 3)

	// 🎯 Then that earlier line has its level and message after all
	assert.Equal(t, schema.Explained{Level: "error", Severity: schema.Error, Message: "no database"}, explain(last.Summary, early)[2])
}

func TestManyLinesArriveTogether(t *testing.T) {
	// 🎬 Given a log file with many thousands of lines
	const lines = 20_000
	path := logFile(t, manyLines(lines, "one of many"))

	// ⚡ When it is opened
	stream, err := Follow(t.Context(), path)
	require.NoError(t, err)
	var sizes []int
	for total := 0; total < lines; {
		update := next(t, stream)
		sizes = append(sizes, len(update.Lines))
		total += len(update.Lines)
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
		records []schema.Record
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
			records: []schema.Record{{Fields: map[string]any{"city": "Leiden"}}},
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
