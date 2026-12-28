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
	"strings"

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

	CantRead []string // the files that can't be read now, each with the reason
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
// for more until ctx ends. A line that came in before is left out, whatever file
// it is in. It returns ErrNotALog for a file that has text but
// no JSON object in its first 100 lines. In a folder, such files are skipped.
// A file that can't be read is reported in the updates, and tried again.
func Follow(ctx context.Context, path string) (*Stream, error) { return open(ctx, path, false) }

// ReadAll is like Follow, but ends after what is there now, or when its only file
// can't be read.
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
	return start(ctx, newFollower(path, info.IsDir(), once).follow), nil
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

// Read reads until r or ctx ends, and also leaves out lines that came in before.
func Read(ctx context.Context, r io.Reader) *Stream {
	return start(ctx, func(ctx context.Context, lines chan<- textLine) error {
		var seen judge
		known, reader := newKnown(), bufio.NewReader(r)
		for {
			text, readErr := reader.ReadString('\n')
			if text != "" {
				if err := passOn(ctx, lines, known, &seen, textLine{text: text}); err != nil {
					return err
				}
			}
			if errors.Is(readErr, io.EOF) {
				return seen.atEnd()
			}
			if readErr != nil {
				return readErr
			}
		}
	})
}

// passOn sends a line, unless it is known already.
func passOn(ctx context.Context, lines chan<- textLine, known *known, seen *judge, line textLine) error {
	if err := seen.look(line.text); err != nil {
		return err
	}
	line.text = strings.TrimRight(line.text, "\r\n")
	if !known.addLine([]byte(line.text)) {
		return nil
	}
	return send(ctx, lines, line)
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
