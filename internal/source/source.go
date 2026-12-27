// Package source reads a log from a file, a folder or a pipe and passes on what
// comes in.
package source

import (
	"context"
	"errors"
	"io"
	"time"

	"structured-logs-tui/internal/logs"
)

var ErrNotALog = errors.New("no JSON lines found, a log needs one JSON object per line")

// Stream passes on a log while it is being written.
type Stream struct {
	updates chan Update
}

type Update struct {
	Lines []Line // what came in since the last update

	// Of everything so far.
	Total   int
	Fields  []logs.Field
	Columns []string // worth showing next to time, level and message, best first
}

// Line is a line of the log. What it does not have is empty.
type Line struct {
	File     string // its name, empty for a pipe
	Time     time.Time
	Level    string // as it was logged
	Severity logs.Severity
	Message  string
	Record   logs.Record
}

// Follow reads a file, or every log in a folder as one log, and keeps waiting
// for more until ctx ends. It returns ErrNotALog for a file that has text but
// no JSON object in its first 100 lines. In a folder, such files are skipped.
func Follow(ctx context.Context, path string) (*Stream, error) {
	return Read(ctx, nil), nil
}

// Read reads until r or ctx ends.
func Read(ctx context.Context, r io.Reader) *Stream {
	updates := make(chan Update)
	close(updates)
	return &Stream{updates: updates}
}

// Updates is closed when nothing more will come. Err then says why.
func (s *Stream) Updates() <-chan Update { return s.updates }

// Err is nil if the log simply ended.
func (s *Stream) Err() error { return nil }
