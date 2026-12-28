package source

import (
	"bufio"
	"errors"
	"hash/maphash"
	"io"
	"sort"
)

// blockSize is about a thousand lines.
const blockSize = 200_000

type hash [2]uint64

// known remembers which lines were passed on, whatever file they came from, and
// which blocks of lines, to find what is new in a file without reading all of it.
type known struct {
	seeds  [2]maphash.Seed
	lines  map[hash]struct{}
	blocks map[hash]struct{}
}

func newKnown() *known {
	return &known{
		seeds: [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()},
		lines: map[hash]struct{}{}, blocks: map[hash]struct{}{},
	}
}

func (k *known) hash(text []byte) hash {
	return hash{maphash.Bytes(k.seeds[0], text), maphash.Bytes(k.seeds[1], text)}
}

// addLine returns false if the line was known already.
func (k *known) addLine(line []byte) bool {
	before := len(k.lines)
	k.lines[k.hash(line)] = struct{}{}
	return len(k.lines) > before
}

func (k *known) addBlock(block []byte) {
	// A very long line leaves empty blocks, which say nothing about what is above them.
	if len(block) > 0 {
		k.blocks[k.hash(block)] = struct{}{}
	}
}

// firstUnknown halves the blocks until it finds the first one that is not known.
func (k *known) firstUnknown(b blocks) (int, error) {
	var failed error
	first := sort.Search(b.count(), func(at int) bool {
		block, err := b.read(at)
		failed = errors.Join(failed, err)
		_, isKnown := k.blocks[k.hash(block)]
		return !isKnown
	})
	return first, failed
}

// blocks divides a file into parts of about blockSize that end where a line ends,
// so that each can be read without the ones before it.
type blocks struct {
	file io.ReaderAt
	size int64
}

func (b blocks) count() int { return int((b.size + blockSize - 1) / blockSize) }

func (b blocks) read(at int) ([]byte, error) {
	start, err := b.start(at)
	if err != nil {
		return nil, err
	}
	end, err := b.start(at + 1)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.NewSectionReader(b.file, start, end-start))
}

// start is where the first line starts that is not in the block before it.
func (b blocks) start(at int) (int64, error) {
	if at == 0 {
		return 0, nil
	}
	before := min(int64(at)*blockSize, b.size) - 1
	rest := bufio.NewReader(io.NewSectionReader(b.file, before, b.size-before))
	line, err := rest.ReadBytes('\n')
	if errors.Is(err, io.EOF) {
		return b.size, nil
	}
	return before + int64(len(line)), err
}
