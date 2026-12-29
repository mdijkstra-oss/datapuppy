package source

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/mdijkstra-oss/datapuppy/internal/schema"
)

// Looking again and again is simpler than asking the system for changes, and
// misses nothing when a log is replaced.
const lookEvery = 200 * time.Millisecond

// follower reads a log file, or every log in a folder, while they are written.
type follower struct {
	path     string
	isFolder bool
	once     bool // stop after what is there
	open     func(path string) (*os.File, error)
	files    map[string]*lastLook
	known    *known
	started  bool // everything that was there at first has been read
	cantRead []string
}

// lastLook is what a file was like when it was last read.
type lastLook struct {
	size     int64
	modified time.Time
	seen     judge
	failed   error // why it could not be read, or nil
}

func newFollower(path string, isFolder, once bool) *follower {
	return &follower{path: path, isFolder: isFolder, once: once, open: os.Open, known: newKnown()}
}

func (f *follower) follow(ctx context.Context, lines chan<- textLine) error {
	for {
		if err := f.look(ctx, lines); err != nil {
			return err
		}
		if err := f.report(ctx, lines); err != nil {
			return err
		}
		f.started = true
		if f.once {
			return nil
		}
		if err := wait(ctx, lookEvery); err != nil {
			return err
		}
	}
}

// look reads the files that are new or changed since the last time.
func (f *follower) look(ctx context.Context, lines chan<- textLine) error {
	paths, err := f.paths()
	if err != nil {
		return err
	}
	before := f.files
	f.files = make(map[string]*lastLook, len(paths))
	for _, path := range paths {
		file := before[path]
		if file == nil {
			file = &lastLook{}
		}
		err := f.readIfChanged(ctx, path, file, lines)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue // it is gone already, or a link to nothing
		case errors.Is(err, ErrNotALog) && f.isFolder:
			err = nil
		case err != nil && f.mustStop(ctx, err):
			return err
		}
		if file.failed = err; err != nil {
			file.size, file.modified = 0, time.Time{} // so that it is tried again
		}
		f.files[path] = file
	}
	return nil
}

// mustStop is false for a file that can be left out, or tried again later.
func (f *follower) mustStop(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, ErrNotALog) || f.once && !f.isFolder
}

// report passes on which files can't be read, if that changed.
func (f *follower) report(ctx context.Context, lines chan<- textLine) error {
	var cantRead []string
	for _, path := range slices.Sorted(maps.Keys(f.files)) {
		if err := f.files[path].failed; err != nil {
			cantRead = append(cantRead, filepath.Base(path)+": "+reason(err))
		}
	}
	if slices.Equal(cantRead, f.cantRead) {
		return nil
	}
	f.cantRead = cantRead
	return send(ctx, lines, textLine{old: !f.started, isReport: true, cantRead: cantRead})
}

// reason leaves out the path, which is long and already known.
func reason(err error) string {
	var inPath *fs.PathError
	if errors.As(err, &inPath) {
		return inPath.Err.Error()
	}
	return err.Error()
}

func (f *follower) readIfChanged(ctx context.Context, path string, file *lastLook, lines chan<- textLine) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	isSame := info.Size() == file.size && info.ModTime().Equal(file.modified)
	if !info.Mode().IsRegular() || isSame {
		return nil
	}
	return f.read(ctx, path, file, lines)
}

func (f *follower) paths() ([]string, error) {
	if !f.isFolder {
		return []string{f.path}, nil
	}
	entries, err := os.ReadDir(f.path)
	if f.started && errors.Is(err, fs.ErrNotExist) {
		return nil, nil // a link to a folder is away for a moment when it moves on
	}
	var paths []string
	for _, entry := range entries {
		paths = append(paths, filepath.Join(f.path, entry.Name()))
	}
	return paths, err
}

func (f *follower) read(ctx context.Context, path string, file *lastLook, lines chan<- textLine) error {
	opened, err := f.open(path)
	if err != nil {
		return err
	}
	defer func() { _ = opened.Close() }()
	// From before reading, so that what is written meanwhile counts as a change.
	info, err := opened.Stat()
	if err != nil {
		return err
	}
	file.size, file.modified = info.Size(), info.ModTime()

	content := blocks{file: opened, size: info.Size()}
	first, err := f.known.firstUnknown(content)
	if err != nil {
		return err
	}
	file.seen = judge{isLog: file.seen.isLog || first > 0}
	name := filepath.Base(path)
	for at := first; at < content.count(); at++ {
		block, err := content.read(at)
		if err != nil {
			return err
		}
		if err := f.passOnBlock(ctx, block, name, &file.seen, lines); err != nil {
			return err
		}
	}
	return nil
}

func (f *follower) passOnBlock(ctx context.Context, block []byte, name string, seen *judge, lines chan<- textLine) error {
	for line := range bytes.Lines(block) {
		// The last line can be whole without a line end, which may never come.
		if !bytes.HasSuffix(line, []byte("\n")) && !isWhole(line) {
			continue
		}
		if err := passOn(ctx, lines, f.known, seen, textLine{file: name, text: string(line), old: !f.started}); err != nil {
			return err
		}
	}
	f.known.addBlock(block)
	return nil
}

func isWhole(line []byte) bool {
	_, ok := schema.New().Add(line)
	return ok
}

func wait(ctx context.Context, duration time.Duration) error {
	select {
	case <-time.After(duration):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
