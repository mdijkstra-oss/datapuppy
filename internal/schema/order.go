package schema

import (
	"cmp"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Order compares records by this field, for slices.SortStableFunc. Values that
// do not fit the type and then missing ones come last in both directions.
func (f Field) Order(descending bool) func(a, b Record) int {
	inOrder := f.Type.Order(descending)
	return func(a, b Record) int { return inOrder(a.Fields[f.Name], b.Fields[f.Name]) }
}

// Order is like Field.Order, for the values themselves.
func (t Type) Order(descending bool) func(x, y any) int {
	return func(x, y any) int {
		order, xFits, yFits := compareAs(t, x, y)
		if !xFits || !yFits {
			return cmp.Compare(placeAtEnd(x, xFits), placeAtEnd(y, yFits))
		}
		if descending {
			return -order
		}
		return order
	}
}

// Compare returns false if one of the values does not fit the type.
func (t Type) Compare(x, y any) (order int, ok bool) {
	order, xFits, yFits := compareAs(t, x, y)
	return order, xFits && yFits
}

func placeAtEnd(value any, fits bool) int {
	switch {
	case fits:
		return 0
	case value != nil:
		return 1
	}
	return 2
}

func compareAs(t Type, x, y any) (order int, xFits, yFits bool) {
	switch t {
	case Number:
		return compareRead(x, y, readAs[json.Number], compareNumbers)
	case Time:
		return compareRead(x, y, ParseTime, time.Time.Compare)
	case Level:
		return compareRead(x, y, readSeverity, cmp.Compare[Severity])
	case Bool:
		return compareRead(x, y, readAs[bool], compareBools)
	case List:
		return compareRead(x, y, readAs[[]any], func(a, b []any) int { return cmp.Compare(len(a), len(b)) })
	default:
		return compareRead(x, y, textOf, func(a, b string) int {
			return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
		})
	}
}

func compareRead[T any](x, y any, read func(any) (T, bool), compare func(a, b T) int) (order int, xFits, yFits bool) {
	a, xFits := read(x)
	b, yFits := read(y)
	if xFits && yFits {
		order = compare(a, b)
	}
	return order, xFits, yFits
}

func readAs[T any](value any) (T, bool) {
	read, ok := value.(T)
	return read, ok
}

func compareBools(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

func compareNumbers(a, b json.Number) int {
	x, errX := a.Int64()
	y, errY := b.Int64()
	if errX == nil && errY == nil {
		return cmp.Compare(x, y)
	}
	unsignedX, errX := strconv.ParseUint(a.String(), 10, 64)
	unsignedY, errY := strconv.ParseUint(b.String(), 10, 64)
	if errX == nil && errY == nil {
		return cmp.Compare(unsignedX, unsignedY)
	}
	floatX, _ := a.Float64()
	floatY, _ := b.Float64()
	return cmp.Compare(floatX, floatY)
}

func readSeverity(value any) (Severity, bool) {
	severity := ParseSeverity(value)
	return severity, severity != Unknown
}
