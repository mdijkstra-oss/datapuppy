package schema

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKnowsHowNumbersAreSpread(t *testing.T) {
	// 🎬 Given a number with so many different values that not all of them are kept, a few
	//    of them far higher than the rest
	const lines = 20_000
	sorted := make([]float64, lines)
	for i := range sorted {
		sorted[i] = float64(i + 1)
		if i >= lines*99/100 {
			sorted[i] *= 1000
		}
	}
	schema := New()
	for _, i := range rand.New(rand.NewPCG(1, 2)).Perm(lines) {
		schema.Add(fmt.Appendf(nil, `{"took":%.0f}`, sorted[i]))
	}

	// ⚡ When someone asks below which value a part of the lines falls, such as half of them
	spread := schema.Summary(2).Fields[0].Spread

	// 🎯 Then the lowest and highest value are exact, and for any part in between the answer
	//    is off by at most one in a hundred lines
	assert.Equal(t, sorted[0], spread.At(0))
	assert.Equal(t, sorted[lines-1], spread.At(1))
	for _, part := range []float64{0.01, 0.1, 0.25, 0.5, 0.75, 0.9, 0.99} {
		below, _ := slices.BinarySearch(sorted, spread.At(part))
		assert.InDelta(t, part*lines, below, lines/100, "below which value is %v of the lines", part)
	}
}

func TestSpreadCopesWithAnyNumber(t *testing.T) {
	notNumbers := []string{`"NaN"`, `"Infinity"`, `"-inf"`}
	cases := []struct {
		name   string
		values []string
		want   shape
		margin float64 // how far off each bar may be
	}{
		{
			// 🎬 Given durations from 1 to 30, and a few that were logged as "NaN",
			//    "Infinity" or "-inf"
			// ⚡ When someone asks how they are spread
			// 🎯 Then only the real durations count
			name:   "words for numbers that do not exist",
			values: slices.Concat(notNumbers, upTo(30)),
			want:   shape{Lowest: 1, Highest: 30, Bars: []int{10, 10, 10}},
		},
		{
			// 🎬 Given the same words, and so many durations that not all of them are kept
			// ⚡ When someone asks how they are spread
			// 🎯 Then only the real durations count, and the chart is about right
			name:   "the same words among very many numbers",
			values: slices.Concat(notNumbers, upTo(3000)),
			want:   shape{Lowest: 1, Highest: 3000, Bars: []int{667, 667, 667}},
			margin: 20,
		},
		{
			// 🎬 Given the lowest and the highest number a computer can hold, and 0
			// ⚡ When someone asks how they are spread
			// 🎯 Then there is one at the start, one in the middle and one at the end
			name:   "numbers extremely far apart",
			values: []string{"-1.7976931348623157e308", "0", "1.7976931348623157e308"},
			want:   shape{Lowest: -math.MaxFloat64, Highest: math.MaxFloat64, Bars: []int{1, 1, 1}},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			schema := New()
			for _, value := range tt.values {
				schema.Add([]byte(`{"took":` + value + `}`))
			}

			spread := schema.Summary(2).Fields[0].Spread
			require.NotNil(t, spread)
			got := shape{Lowest: spread.At(0), Highest: spread.At(1), Bars: spread.Bars(len(tt.want.Bars))}

			assert.InDeltaSlice(t, tt.want.Bars, got.Bars, tt.margin)
			got.Bars = tt.want.Bars
			assert.Equal(t, tt.want, got)
		})
	}
}

// shape is what someone sees of how numbers are spread.
type shape struct {
	Lowest, Highest float64
	Bars            []int
}

func upTo(highest int) []string {
	var numbers []string
	for i := range highest {
		numbers = append(numbers, strconv.Itoa(i+1))
	}
	return numbers
}
