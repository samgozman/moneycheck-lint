// Package flagged converts a decimal float scaled to minor units straight to
// an integer. The scaled float can sit just below the whole number, and the
// conversion truncates it.
package flagged

import (
	"math"

	"github.com/shopspring/decimal"
)

type Cents int64

var price = decimal.RequireFromString("19.99")

// A package-level initialiser is checked too.
var total = int64(price.InexactFloat64() * 100) // want `int64\(price\.InexactFloat64\(\) \* 100\) truncates: a money value just below a whole minor unit loses one; wrap it in math\.Round`

func Convert(d decimal.Decimal) {
	f := d.InexactFloat64()
	_ = int(f * 100)           // want `int\(f \* 100\) truncates`
	_ = int64(f * 100)         // want `int64\(f \* 100\) truncates`
	_ = uint(f * 100)          // want `uint\(f \* 100\) truncates`
	_ = int32(f * 1000)        // want `int32\(f \* 1000\) truncates`
	_ = Cents(f * 100)         // want `Cents\(f \* 100\) truncates`
	_ = int64(100 * f)         // want `int64\(100 \* f\) truncates`
	_ = int64(f * 1e2)         // want `int64\(f \* 1e2\) truncates`
	_ = int64(f * 100.0)       // want `int64\(f \* 100\.0\) truncates`
	_ = int64((f) * (100))     // want `int64\(\(f\) \* \(100\)\) truncates`
	_ = int(math.Abs(f) * 100) // want `int\(math\.Abs\(f\) \* 100\) truncates`
	_ = int64(-f * 100)        // want `int64\(-f \* 100\) truncates`

	// Sign, math.Abs and float conversions around the scaling keep the
	// fraction.
	_ = int64(-(f * 100))        // want `int64\(-\(f \* 100\)\) truncates`
	_ = int64(math.Abs(f * 100)) // want `int64\(math\.Abs\(f \* 100\)\) truncates`
	_ = int64(float64(f * 100))  // want `int64\(float64\(f \* 100\)\) truncates`

	// Directly on the call, and through the exact-flag form.
	_ = int64(d.InexactFloat64() * 100) // want `int64\(d\.InexactFloat64\(\) \* 100\) truncates`
	g, _ := d.Float64()
	_ = int64(g * 100) // want `int64\(g \* 100\) truncates`

	// The scaled value of arithmetic on money is money.
	_ = int64((f + 0.5) * 100) // want `int64\(\(f \+ 0\.5\) \* 100\) truncates`
}

func Closure(d decimal.Decimal) func() int64 {
	return func() int64 {
		f := d.InexactFloat64()
		return int64(f * 100) // want `int64\(f \* 100\) truncates`
	}
}
