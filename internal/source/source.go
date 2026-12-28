// Package source reads a log from a file, a folder or a pipe and passes on what
// comes in.
package source

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

var ErrNotALog = errors.New("no JSON lines found, a log needs one JSON object per line")

// Stream passes on a log while it is being written.
type Stream struct {
	updates chan Update
	err     error
}

type Update struct {
	Lines   []Line         // what came in since the last update
	Texts   []string       // those lines as they were written
	Summary schema.Summary // of everything so far, and explains the lines
	Layout  schema.Layout
	Old     bool // the lines were already there when the log was opened
}

type Line struct {
	File   string // its name, empty for a pipe
	Record schema.Record
}

// Updates is closed when nothing more will come. Err then says why.
func (s *Stream) Updates() <-chan Update { return s.updates }

// Err is nil if the log simply ended.
func (s *Stream) Err() error { return s.err }

// Follow reads a file, or every log in a folder as one log, and keeps waiting
// for more until ctx ends. It returns ErrNotALog for a file that has text but
// no JSON object in its first 100 lines. In a folder, such files are skipped.
func Follow(ctx context.Context, path string) (*Stream, error) { return open(ctx, path, false) }

// ReadAll is like Follow, but ends after what is there now.
func ReadAll(ctx context.Context, path string) (*Stream, error) { return open(ctx, path, true) }

func open(ctx context.Context, path string, once bool) (*Stream, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	isPipe := !info.IsDir() && !info.Mode().IsRegular()
	if isPipe {
		return Read(ctx, file), nil
	}

	defer func() { _ = file.Close() }()
	if !info.IsDir() {
		if err := checkStart(file); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	f, err := newFollower(path, info.IsDir(), once)
	if err != nil {
		return nil, err
	}
	return start(ctx, func(ctx context.Context, lines chan<- textLine) error {
		defer f.close()
		return f.follow(ctx, lines)
	}), nil
}

func checkStart(r io.Reader) error {
	reader := bufio.NewReader(r)
	var seen judge
	for !seen.isLog {
		text, err := reader.ReadString('\n')
		if errors.Is(err, io.EOF) {
			return seen.atEnd()
		}
		if err != nil {
			return err
		}
		if err := seen.look(text); err != nil {
			return err
		}
	}
	return nil
}

// Read reads until r or ctx ends.
func Read(ctx context.Context, r io.Reader) *Stream {
	return start(ctx, func(ctx context.Context, lines chan<- textLine) error {
		var seen judge
		passOn := func(text string) error {
			if err := seen.look(text); err != nil {
				return err
			}
			return send(ctx, lines, textLine{text: text})
		}
		unended, _, err := readLines(bufio.NewReader(r), "", passOn)
		if err == nil && unended != "" {
			err = passOn(unended)
		}
		if err != nil {
			return err
		}
		return seen.atEnd()
	})
}

// readLines passes on every ended line until there is nothing more to read. It
// takes and gives back the start of a line that has not ended yet.
func readLines(r *bufio.Reader, unended string, passOn func(string) error) (string, int64, error) {
	var size int64
	for {
		text, err := r.ReadString('\n')
		size += int64(len(text))
		unended += text
		if errors.Is(err, io.EOF) {
			return unended, size, nil
		}
		if err == nil {
			err = passOn(unended)
		}
		if err != nil {
			return "", size, err
		}
		unended = ""
	}
}

const linesToJudge = 100

// judge decides from its first lines whether something is a log.
type judge struct {
	lines int
	isLog bool
}

func (j *judge) look(text string) error {
	if j.isLog {
		return nil
	}
	j.lines++
	_, j.isLog = schema.New().Add([]byte(text))
	if j.lines >= linesToJudge {
		return j.atEnd()
	}
	return nil
}

func (j *judge) atEnd() error {
	if j.lines > 0 && !j.isLog {
		return ErrNotALog
	}
	return nil
}
