// Package traced reaches the scaling through local variables.
package traced

import (
	"math"

	"github.com/shopspring/decimal"
)

func Traced(d decimal.Decimal) {
	x := d.InexactFloat64()
	c := x * 100
	_ = int64(c) // want `int64\(c\) truncates`

	// Through more than one local, and a var declaration.
	var cents = c
	scaled := cents
	_ = int(scaled) // want `int\(scaled\) truncates`

	// A later plain assignment counts as well.
	var later float64
	later = d.InexactFloat64() * 100
	_ = uint64(later) // want `uint64\(later\) truncates`

	// The money value itself through a local.
	f, ok := d.Float64()
	_ = ok
	_ = int64(f * 100) // want `int64\(f \* 100\) truncates`
}

// Cycle has locals assigned from each other; the trace stops.
func Cycle(d decimal.Decimal) {
	a := d.InexactFloat64() * 100
	b := a
	a = b
	_ = int64(a) // want `int64\(a\) truncates`
	_ = int64(b) // want `int64\(b\) truncates`
}

// Accumulated follows op-assignments: x += y assigns x + y.
func Accumulated(items []decimal.Decimal) {
	sum := 0.0
	for _, d := range items {
		sum += d.InexactFloat64()
	}
	_ = int64(sum * 100) // want `int64\(sum \* 100\) truncates`

	scaled := items[0].InexactFloat64()
	scaled *= 100
	_ = int64(scaled) // want `int64\(scaled\) truncates`
}

// RoundedLast trusts a local only when its latest assignment before the use
// is a rounding call: a rounding written earlier is overwritten.
func RoundedLast(d decimal.Decimal, n float64) {
	c := d.InexactFloat64() * 100
	c = math.Round(c)
	_ = int64(c)

	r := math.Round(n * 100)
	r = d.InexactFloat64() * 100
	_ = int64(r) // want `truncates`

	w := math.Floor(n)
	w = d.InexactFloat64() * 100
	_ = int64(w) // want `truncates`
}

// NamedResult traces a named result like a local.
func NamedResult(d decimal.Decimal) (c float64) {
	c = d.InexactFloat64() * 100
	_ = int64(c) // want `truncates`
	return
}
