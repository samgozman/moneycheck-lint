// Package benign holds decimals built from floats the library converts
// faithfully, and look-alikes that are not decimal constructors.
package benign

import (
	"math"

	"github.com/shopspring/decimal"
)

// Price is a plain float field.
type Price struct{ Amount float64 }

const rate = 0.1

// Typed constants, rounded to their type by the compiler.
const (
	typedPrice float64 = 1.5
	typedCount int64   = 250
)

// Rate is a named float32.
type Rate float32

// NewFromFloat is a same-named function outside the decimal library.
func NewFromFloat(f float64) float64 { return f }

func Plain(amount float64, p Price, p32 float32, cents int64, small Rate) {
	// An unmodified float, parameter or field: shortest round-trip form.
	_ = decimal.NewFromFloat(amount)
	_ = decimal.NewFromFloat(p.Amount)
	_ = decimal.NewFromFloat32(p32)
	_ = decimal.NewFromFloatWithExponent(amount, -2)

	// Untyped constant arithmetic is exact and converted once.
	_ = decimal.NewFromFloat(1.5 * 2)
	_ = decimal.NewFromFloat(rate * 100)
	_ = decimal.NewFromFloat(1.0 / 3)
	_ = decimal.NewFromFloat(float64(7 / 2))

	// A typed constant is rounded to its type, which is harmless when the
	// value survives it: 0.5 is exact in float32, and 1.5 * 2 in float64.
	_ = decimal.NewFromFloat(float64(float32(0.5)))
	_ = decimal.NewFromFloat(typedPrice * 2)
	_ = decimal.NewFromFloat(-typedPrice)
	_ = decimal.NewFromFloat(float64(typedCount) / 100)

	// Integer arithmetic is exact (below 2^53), then converted once.
	_ = decimal.NewFromFloat(float64(cents * 100))

	// A float32 conversion of a float32 is not widening either.
	_ = decimal.NewFromFloat32(float32(small)) // a Rate is a float32

	// A float64 conversion of a float64, or of an integer, is not widening.
	_ = decimal.NewFromFloat(float64(amount))
	_ = decimal.NewFromFloat(float64(cents))

	// A rounding call result is a fresh float, not arithmetic.
	_ = decimal.NewFromFloat(math.Round(amount * 100))

	// A whole number divided by a power of ten: division is correctly
	// rounded, so the float is the nearest one to the intended decimal,
	// exactly what the literal would give.
	_ = decimal.NewFromFloat(float64(cents) / 100)
	_ = decimal.NewFromFloat((float64(cents)) / 1e2)
	_ = decimal.NewFromFloat(math.Round(amount*100) / 100)
	_ = decimal.NewFromFloat(math.Floor(amount*100) / 100)
	_ = decimal.NewFromFloatWithExponent(float64(cents)/100, -2)
	whole := float64(cents) / 1000
	_ = decimal.NewFromFloat(whole)

	// The whole number may come through a sign or a local.
	_ = decimal.NewFromFloat(-float64(cents) / 100)
	_ = decimal.NewFromFloat(-math.Round(amount*100) / 100)
	units := float64(cents)
	_ = decimal.NewFromFloat(units / 100)
	rounded := math.Round(amount * 100)
	_ = decimal.NewFromFloat(rounded / 100)

	// Arithmetic that is not converted to a decimal.
	_ = NewFromFloat(amount * 1.2)

	// The decimal library's own arithmetic.
	_ = decimal.NewFromFloat(amount).Mul(decimal.NewFromFloat(1.2))
}
