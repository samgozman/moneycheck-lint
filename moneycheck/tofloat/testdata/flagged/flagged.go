// Package flagged uses floats taken out of a decimal in each way the rule
// reports: arithmetic, op-assignment, increment, integer conversion, and
// passing the float back into a decimal constructor.
package flagged

import (
	"math"

	"github.com/shopspring/decimal"
)

type Cents int64

// A package-level initialiser is checked too.
var doubled = decimal.New(5, 0).InexactFloat64() * 2 // want `float arithmetic on the float from Decimal\.InexactFloat64 brings binary error back; do the maths in decimal \(tofloat\)`

func Arithmetic(price, fee decimal.Decimal, qty float64) {
	_ = price.InexactFloat64() * qty  // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = qty * price.InexactFloat64()  // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = price.InexactFloat64() + 1    // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = price.InexactFloat64() / 100  // want `float arithmetic`
	_ = price.InexactFloat64() * 50   // want `float arithmetic`
	_ = -price.InexactFloat64() - qty // want `float arithmetic`

	// A parenthesised method value resolves to the same method.
	_ = (price.InexactFloat64)() * qty // want `float arithmetic on the float from Decimal\.InexactFloat64`

	// Both operands from decimals is still one use, reported once.
	_ = price.InexactFloat64() - fee.InexactFloat64() // want `float arithmetic`

	// Reported where the decimal float first meets arithmetic, not again on
	// the expressions built on that result.
	_ = price.InexactFloat64()*qty + 1 // want `float arithmetic`
}

func Float64Tuple(price decimal.Decimal) {
	f, _ := price.Float64()
	_ = f * 3 // want `float arithmetic on the float from Decimal\.Float64`

	g, exact := price.Float64()
	if exact {
		_ = g + 1 // want `float arithmetic on the float from Decimal\.Float64`
	}

	var h, _ = price.Float64()
	_ = h - 1 // want `float arithmetic on the float from Decimal\.Float64`
}

func OpAssign(price decimal.Decimal, total float64) {
	f := price.InexactFloat64()
	f *= 1.2 // want `float arithmetic on the float from Decimal\.InexactFloat64`
	f /= 100 // want `float arithmetic`
	f -= 1   // want `float arithmetic`

	// The decimal float on the right of an op-assignment counts as well.
	total += price.InexactFloat64() // want `float arithmetic`
	_ = total

	f++ // want `float arithmetic`
	f-- // want `float arithmetic`
}

func Truncation(price decimal.Decimal) {
	_ = int64(price.InexactFloat64()) // want `int64 conversion of the float from Decimal\.InexactFloat64 truncates a binary approximation; round or truncate in decimal \(tofloat\)`
	_ = int(price.InexactFloat64())   // want `int conversion of the float`
	_ = Cents(price.InexactFloat64()) // want `Cents conversion of the float`

	f, _ := price.Float64()
	_ = uint32(f) // want `uint32 conversion of the float from Decimal\.Float64`
}

func RoundTrip(price decimal.Decimal) {
	_ = decimal.NewFromFloat(price.InexactFloat64()) // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64: the round trip through float can change the value; keep the decimal \(tofloat\)`

	f, _ := price.Float64()
	_ = decimal.NewFromFloatWithExponent(f, -2) // want `decimal\.NewFromFloatWithExponent gets the float from Decimal\.Float64`
	_ = decimal.NewFromFloat32(float32(f))      // want `decimal\.NewFromFloat32 gets the float`
}

func Closure(price decimal.Decimal) func() float64 {
	return func() float64 {
		return price.InexactFloat64() * 2 // want `float arithmetic`
	}
}

// Ceil, Floor and Trunc turn the binary error of a sum into a whole minor
// unit: math.Ceil((0.1 + 0.2) * 100) is 31. Only Round and RoundToEven
// absorb it.
func RoundedSum(price, fee decimal.Decimal) {
	_ = int64(math.Ceil((price.InexactFloat64() + fee.InexactFloat64()) * 100))  // want `float arithmetic`
	_ = int64(math.Floor((price.InexactFloat64() - fee.InexactFloat64()) * 100)) // want `float arithmetic`
}
