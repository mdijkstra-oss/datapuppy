package source

import (
	"bufio"
	"context"
	"errors"
	"io"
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
	files    []*openFile
	started  bool // everything that was there at first has been read
}

// openFile stays the same log when the file is renamed.
type openFile struct {
	name     string
	file     *os.File
	reader   *bufio.Reader
	position int64
	unended  string // the start of a line that is still being written
	seen     judge
	skip     bool
}

func newFollower(path string, isFolder, once bool) (*follower, error) {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	return &follower{path: path, isFolder: isFolder, once: once}, nil
}

func (f *follower) close() {
	for _, file := range f.files {
		_ = file.file.Close()
	}
}

func (f *follower) follow(ctx context.Context, lines chan<- textLine) error {
	for {
		gone, err := f.openNew()
		if err != nil {
			return err
		}
		if err := f.readNew(ctx, lines); err != nil {
			return err
		}
		f.started = true
		if f.once {
			return nil
		}

		// In a folder, a file that seems gone may be halfway a rename, so it stays open.
		// A single file stays open until there is a new one, as the app may still write to it.
		wasReplaced := !f.isFolder && len(f.files) > len(gone)
		if wasReplaced {
			f.drop(gone)
		}
		if err := wait(ctx, lookEvery); err != nil {
			return err
		}
	}
}

func (f *follower) drop(files []*openFile) {
	for _, file := range files {
		_ = file.file.Close()
	}
	f.files = slices.DeleteFunc(f.files, func(file *openFile) bool { return slices.Contains(files, file) })
}

// openNew opens the files that are not open yet, and gives the open ones that
// are no longer there.
func (f *follower) openNew() (gone []*openFile, err error) {
	paths, err := f.paths()
	if err != nil {
		return nil, err
	}
	gone = slices.Clone(f.files)
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		isSame := func(file *openFile) bool {
			opened, err := file.file.Stat()
			return err == nil && os.SameFile(opened, info)
		}
		if slices.ContainsFunc(f.files, isSame) {
			gone = slices.DeleteFunc(gone, isSame)
			continue
		}
		file, err := os.Open(path)
		if err != nil {
			continue
		}
		f.files = append(f.files, &openFile{name: filepath.Base(path), file: file, reader: bufio.NewReader(file)})
	}
	return gone, nil
}

func (f *follower) paths() ([]string, error) {
	if !f.isFolder {
		return []string{f.path}, nil
	}
	entries, err := os.ReadDir(f.path)
	var paths []string
	for _, entry := range entries {
		paths = append(paths, filepath.Join(f.path, entry.Name()))
	}
	return paths, err
}

func (f *follower) readNew(ctx context.Context, lines chan<- textLine) error {
	for _, file := range f.files {
		if file.skip {
			continue
		}
		err := file.readNew(ctx, lines, !f.started)
		if errors.Is(err, ErrNotALog) && f.isFolder {
			file.skip = true
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (f *openFile) readNew(ctx context.Context, lines chan<- textLine, old bool) error {
	info, err := f.file.Stat()
	if err != nil {
		return err
	}
	startedOver := info.Size() < f.position
	if startedOver {
		if _, err := f.file.Seek(0, io.SeekStart); err != nil {
			return err
		}
		f.reader.Reset(f.file)
		f.position, f.unended = 0, ""
	}

	passOn := func(text string) error {
		if err := f.seen.look(text); err != nil {
			return err
		}
		return send(ctx, lines, textLine{file: f.name, text: text, old: old})
	}
	unended, size, err := readLines(f.reader, f.unended, passOn)
	f.unended = unended
	f.position += size
	// The last line can be whole without a line end, which may never come.
	if err == nil && size > 0 && isWhole(unended) {
		f.unended = ""
		return passOn(unended)
	}
	return err
}

func isWhole(line string) bool {
	_, ok := schema.New().Add([]byte(line))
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
