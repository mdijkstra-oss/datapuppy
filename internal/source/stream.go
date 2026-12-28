package source

import (
	"context"
	"strings"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

const (
	linesAtOnce  = 1000
	collectFor   = 50 * time.Millisecond
	valuesToShow = 10
)

type textLine struct {
	file string
	text string
	old  bool // it was there when the log was opened

	isReport bool // not a line, but which files can't be read now
	cantRead []string
}

func start(ctx context.Context, read func(ctx context.Context, lines chan<- textLine) error) *Stream {
	s := &Stream{updates: make(chan Update)}
	lines := make(chan textLine, linesAtOnce)
	var readErr error
	go func() {
		defer close(lines)
		readErr = read(ctx, lines)
	}()
	go func() {
		defer close(s.updates)
		if s.err = s.passOn(ctx, lines); s.err == nil {
			s.err = readErr
		}
	}()
	return s
}

// passOn collects lines that arrive close together into one update.
func (s *Stream) passOn(ctx context.Context, lines <-chan textLine) error {
	recent := batch{schema: schema.New()}
	for {
		var err error
		select {
		case line, more := <-lines:
			if !more {
				return recent.send(ctx, s.updates)
			}
			if line.old != recent.old {
				err = recent.send(ctx, s.updates)
			}
			recent.add(line)
			if err == nil && len(recent.lines) == linesAtOnce {
				err = recent.send(ctx, s.updates)
			}
		case <-recent.due:
			err = recent.send(ctx, s.updates)
		case <-ctx.Done():
			err = ctx.Err()
		}
		if err != nil {
			return err
		}
	}
}

// batch holds the lines that came in since the last update.
type batch struct {
	schema *schema.Schema // of everything so far
	lines  []Line
	texts  []string
	old    bool
	due    <-chan time.Time // nil if there is nothing to send

	cantRead []string
}

func (b *batch) add(line textLine) {
	if line.isReport {
		b.cantRead = line.cantRead
		b.expect(line.old)
		return
	}
	record, ok := b.schema.File(line.file).Add([]byte(line.text))
	if !ok {
		return
	}
	b.expect(line.old)
	b.lines = append(b.lines, Line{File: line.file, Record: record})
	b.texts = append(b.texts, strings.TrimSpace(line.text))
}

func (b *batch) expect(old bool) {
	if b.due == nil {
		b.due = time.After(collectFor)
	}
	b.old = old
}

func (b *batch) send(ctx context.Context, updates chan<- Update) error {
	if b.due == nil {
		return nil
	}
	update := Update{
		Lines: b.lines, Texts: b.texts, Old: b.old,
		Summary: b.schema.Summary(valuesToShow), Layout: b.schema.Layout(),
		CantRead: b.cantRead,
	}
	b.lines, b.texts, b.due = nil, nil, nil
	return send(ctx, updates, update)
}

func send[T any](ctx context.Context, to chan<- T, value T) error {
	select {
	case to <- value:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
