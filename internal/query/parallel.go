package query

import (
	"runtime"
	"slices"
	"sync"
)

// fewLines are done sooner by one core than it takes to divide them.
const fewLines = 2000

// inParts divides this many lines over all cores, and gives the results in order.
func inParts[T any](count int, work func(from, to int) T) []T {
	parts := 1
	if count > fewLines {
		parts = runtime.GOMAXPROCS(0)
	}
	results := make([]T, parts)
	var busy sync.WaitGroup
	for i := range parts {
		busy.Go(func() { results[i] = work(count*i/parts, count*(i+1)/parts) })
	}
	busy.Wait()
	return results
}

// sortStable sorts parts on all cores, and then merges them two by two.
func sortStable[T any](items []T, inOrder func(a, b T) int) []T {
	parts := inParts(len(items), func(from, to int) []T {
		slices.SortStableFunc(items[from:to], inOrder)
		return items[from:to]
	})
	for len(parts) > 1 {
		merged := make([][]T, (len(parts)+1)/2)
		var busy sync.WaitGroup
		for i := range merged {
			busy.Go(func() {
				merged[i] = parts[2*i]
				if 2*i+1 < len(parts) {
					merged[i] = merge(parts[2*i], parts[2*i+1], inOrder)
				}
			})
		}
		busy.Wait()
		parts = merged
	}
	return parts[0]
}

func merge[T any](a, b []T, inOrder func(a, b T) int) []T {
	merged := make([]T, 0, len(a)+len(b))
	for len(a) > 0 && len(b) > 0 {
		if inOrder(a[0], b[0]) <= 0 {
			merged, a = append(merged, a[0]), a[1:]
		} else {
			merged, b = append(merged, b[0]), b[1:]
		}
	}
	return append(append(merged, a...), b...)
}
