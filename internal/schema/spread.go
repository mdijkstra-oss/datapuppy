package schema

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/caio/go-tdigest/v4"
)

// Spread is how numbers are spread. It is approximate for a number with very many
// different values, except for the lowest and highest one.
type Spread struct {
	digest *tdigest.TDigest // nil if exact has every value
	exact  []numberOnLines
	lines  int
}

type numberOnLines struct {
	number float64
	lines  int
}

// At is the value below which this part of the lines falls: 0 gives the lowest
// value, 0.5 the middle one and 1 the highest.
func (s *Spread) At(part float64) float64 {
	if s.digest != nil {
		return s.digest.Quantile(part)
	}
	before := int(math.Round(part * float64(s.lines-1)))
	for _, n := range s.exact {
		if before < n.lines {
			return n.number
		}
		before -= n.lines
	}
	return 0
}

func (f *field) spread() *Spread {
	if f.digest != nil {
		return &Spread{digest: f.digest.Clone()}
	}
	s := &Spread{exact: numbersIn(f.texts)}
	for _, n := range s.exact {
		s.lines += n.lines
	}
	slices.SortFunc(s.exact, func(a, b numberOnLines) int { return cmp.Compare(a.number, b.number) })
	return s
}

func numbersIn(texts *tally) []numberOnLines {
	var numbers []numberOnLines
	for _, count := range texts.counts {
		number, err := strconv.ParseFloat(count.text, 64)
		isReal := err == nil && !math.IsNaN(number) && !math.IsInf(number, 0)
		if isReal {
			numbers = append(numbers, numberOnLines{number, count.lines})
		}
	}
	return numbers
}

// learnNumber starts a digest when the tally is about to forget values. Before
// that the tally is exact, and a digest for every field takes a lot of memory.
func (f *field) learnNumber(number float64, text string) {
	if f.digest == nil {
		if !f.texts.isFullFor(text) {
			return
		}
		f.digest = newDigest()
		for _, n := range numbersIn(f.texts) {
			_ = f.digest.AddWeighted(n.number, uint64(n.lines))
		}
	}
	_ = f.digest.Add(number)
}

func newDigest() *tdigest.TDigest {
	digest, err := tdigest.New(tdigest.Compression(200), tdigest.LocalRandomNumberGenerator(1))
	if err != nil {
		panic(err)
	}
	return digest
}

// Bars counts the lines in equal steps from the lowest to the highest value.
func (s *Spread) Bars(count int) []int {
	bars := make([]int, max(0, count))
	low, high := s.At(0), s.At(1)
	if count < 1 {
		return bars
	}
	add := func(number float64, lines int) {
		place := 0
		// Halves, because the whole distance can be too large for a float64.
		if width := high/2 - low/2; width > 0 {
			place = min(count-1, int((number/2-low/2)/width*float64(count)))
		}
		bars[place] += lines
	}
	if s.digest == nil {
		for _, n := range s.exact {
			add(n.number, n.lines)
		}
		return bars
	}
	const samples = 2000
	for i := range samples {
		add(s.At((float64(i)+.5)/samples), 1)
	}
	return bars
}
