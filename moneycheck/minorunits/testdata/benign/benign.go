// Package benign converts scaled money with rounding, or does something that
// only looks like the truncating conversion. None of it is reported.
package benign

import (
	"math"

	"github.com/shopspring/decimal"
)

type Other struct{}

func (Other) InexactFloat64() float64 { return 19.99 }

func Rounded(d decimal.Decimal) {
	f := d.InexactFloat64()

	// The sanctioned conversions: round, or truncate on purpose.
	_ = int64(math.Round(f * 100))
	_ = int64(math.RoundToEven(f * 100))
	_ = int64(math.Ceil(f * 100))
	_ = int64(math.Floor(f * 100))
	_ = int64(math.Trunc(f * 100))
	_ = int64((math.Round((f * 100))))

	// Rounded through a local, also after an earlier unrounded assignment.
	r := math.Round(f * 100)
	_ = int64(r)
	c := f * 100
	c = math.Round(c)
	_ = int64(c)
}

func NotTruncated(d decimal.Decimal, sec float64) {
	f := d.InexactFloat64()

	// Converted to a float, not an integer.
	_ = float32(f * 100)

	// Not a power of ten.
	_ = int64(f * 50)
	_ = int64(f / 100)
	_ = int64(f + 100)

	// The millisecond look-alike: seconds of unknown origin.
	_ = int(sec * 1000)

	// Constants are exact.
	_ = int64(19.99 * 100)
	const rate = 0.25
	_ = int64(rate * 100)

	// A same-named method on another type is not a decimal.
	_ = int64(Other{}.InexactFloat64() * 100)
}
