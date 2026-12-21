// Package scaling multiplies a decimal float by a power of ten, the first
// step to minor units. That step, and an integer conversion of its result,
// are left to the minorunits rule. More arithmetic on the scaled value is
// still reported.
package scaling

import (
	"math"

	"github.com/shopspring/decimal"
)

func Scale(price decimal.Decimal) {
	f := price.InexactFloat64()
	_ = f * 100
	_ = 1000 * f
	_ = f * 1e2
	_ = (f) * 100.0

	// Left to minorunits, which reports the unrounded conversion.
	_ = int64(f * 100)
	cents := f * 100
	_ = int64(cents)

	// The sanctioned forms: round the scaled value.
	_ = int64(math.Round(f * 100))
	_ = math.Round(f*100) / 100

	f *= 100
	_ = f * 10 * 100
}

func AfterScaling(price decimal.Decimal, qty, fee float64) {
	f := price.InexactFloat64()
	_ = f*100 + 1     // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = f * 100 * qty // want `float arithmetic`
	_ = f * 100 / 3   // want `float arithmetic`

	// Reported once, at the arithmetic, not again at the conversion.
	_ = int64(f * 100 * qty) // want `float arithmetic`

	cents := f * 100
	_ = cents * qty // want `float arithmetic`
	cents += fee    // want `float arithmetic`
}
