package source

import (
	"context"
	"runtime"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

const (
	linesAtFirst = 1000 // in the first update, so that there soon is something to see
	collectFor   = 50 * time.Millisecond
	valuesToShow = 10
)

// block is lines that were read at once.
type block struct {
	file  string
	lines []string
	old   bool // they were there when the log was opened

	isReport bool // no lines, but which files can't be read now
	cantRead []string
}

// parsed is a block of which the records come later, when done is closed.
type parsed struct {
	block
	records []schema.Record
	done    chan struct{}
}

func start(ctx context.Context, read func(ctx context.Context, blocks chan<- block) error) *Stream {
	s := &Stream{updates: make(chan Update)}
	blocks, log := make(chan block), schema.New()
	var readErr error
	go func() {
		defer close(blocks)
		readErr = read(ctx, blocks)
	}()
	go func() {
		defer close(s.updates)
		if s.err = s.passOn(ctx, log, parse(ctx, log, blocks)); s.err == nil {
			s.err = readErr
		}
	}()
	return s
}

// parse works on several blocks at once, and passes them on in the order they came.
func parse(ctx context.Context, log *schema.Schema, blocks <-chan block) <-chan *parsed {
	atOnce := runtime.GOMAXPROCS(0)
	all, free := make(chan *parsed, atOnce), make(chan *schema.Parser, atOnce)
	for range atOnce {
		free <- log.Parser()
	}
	go func() {
		defer close(all)
		for b := range blocks {
			p, parser := &parsed{block: b, done: make(chan struct{})}, <-free
			go func() {
				defer close(p.done)
				p.records = parser.Parse(p.lines)
				free <- parser
			}()
			if send(ctx, all, p) != nil {
				return
			}
		}
	}()
	return all
}

// passOn collects lines that arrive close together into one update.
func (s *Stream) passOn(ctx context.Context, log *schema.Schema, blocks <-chan *parsed) error {
	recent := batch{schema: log}
	for {
		var err error
		select {
		case b, more := <-blocks:
			if !more {
				return recent.send(ctx, s.updates)
			}
			if b.old != recent.old {
				err = recent.send(ctx, s.updates)
			}
			<-b.done
			recent.add(b)
			if isFirst := !recent.sent; err == nil && isFirst && len(recent.lines) >= linesAtFirst {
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
	old    bool
	due    <-chan time.Time // nil if there is nothing to send
	sent   bool             // there was an update before

	cantRead []string
}

func (b *batch) add(p *parsed) {
	if p.isReport {
		b.cantRead = p.cantRead
		b.expect(p.old)
		return
	}
	if len(p.records) == 0 {
		return
	}
	b.schema.File(p.file).Learn(p.records)
	b.expect(p.old)
	for _, record := range p.records {
		b.lines = append(b.lines, Line{File: p.file, Record: record})
	}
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
		Lines: b.lines, Old: b.old,
		Summary: b.schema.Summary(valuesToShow), Layout: b.schema.Layout(),
		CantRead: b.cantRead,
	}
	b.lines, b.due, b.sent = nil, nil, true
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
