// Package source reads a log from a file, a folder or a pipe and passes on what
// comes in.
package source

import (
	"bufio"
	"bytes"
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
		text, err := reader.ReadBytes('\n')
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
	return start(ctx, func(ctx context.Context, blocks chan<- block) error {
		var seen judge
		known, reader := newKnown(), bufio.NewReaderSize(r, blockSize)
		for {
			text, readErr := readWaiting(reader)
			lines, err := linesIn(text, known, &seen)
			if err != nil {
				return err
			}
			if err := send(ctx, blocks, block{lines: lines}); err != nil {
				return err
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

// readWaiting waits for a line, and then also gives the whole lines that are there
// already, so that a line never waits for the next one.
func readWaiting(reader *bufio.Reader) ([]byte, error) {
	text, err := reader.ReadBytes('\n')
	if err != nil {
		return text, err
	}
	waiting, _ := reader.Peek(reader.Buffered())
	whole := bytes.LastIndexByte(waiting, '\n') + 1
	text = append(text, waiting[:whole]...)
	_, err = reader.Discard(whole)
	return text, err
}

// linesIn gives the lines in text that are not known yet.
func linesIn(text []byte, known *known, seen *judge) ([]string, error) {
	var fresh []byte
	var ends []int
	for line := range bytes.Lines(text) {
		if err := seen.look(line); err != nil {
			return nil, err
		}
		if line = bytes.TrimRight(line, "\r\n"); known.addLine(line) {
			fresh = append(fresh, line...)
			ends = append(ends, len(fresh))
		}
	}
	// One text for all of them, without the lines that are left out.
	lines, all, from := make([]string, len(ends)), string(fresh), 0
	for i, end := range ends {
		lines[i], from = all[from:end], end
	}
	return lines, nil
}

const linesToJudge = 100

// judge decides from its first lines whether something is a log.
type judge struct {
	lines int
	isLog bool
}

func (j *judge) look(text []byte) error {
	if j.isLog {
		return nil
	}
	j.lines++
	_, j.isLog = schema.New().Add(text)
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
