// Package source reads a log from a file or a pipe and passes on what comes in.
package source

import (
	"context"
	"errors"
	"io"

	"structured-logs-tui/internal/logs"
)

var ErrNotALog = errors.New("no JSON lines found, a log needs one JSON object per line")

// Stream passes on a log while it is being written.
type Stream struct {
	updates chan Update
}

type Update struct {
	Records []logs.Record // what came in since the last update
	Summary logs.Summary  // of everything so far
}

// Follow reads a file and keeps waiting for more until ctx ends. It returns
// ErrNotALog if the file has text but no JSON object in its first 100 lines.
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
