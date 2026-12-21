// Package flagged holds decimals built from floats that already carry binary
// error.
package flagged

import (
	"math"

	"github.com/shopspring/decimal"
)

// Rate is a named float32, still widened by float64(r).
type Rate float32

// Package-level initialisers are checked too.
var price, qty = 0.1, 3.0

var total = decimal.NewFromFloat(price * qty) // want `decimal\.NewFromFloat gets float arithmetic: the error is already in the float; do the maths in decimal \(fromfloat\)`

func Arithmetic(price, qty, fee, rate float64) {
	_ = decimal.NewFromFloat(price * qty)   // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(price + fee)   // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(price - fee)   // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat((price / qty)) // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(price * 1.2)   // want `decimal\.NewFromFloat gets float arithmetic`

	// A conversion does not remove the error of the arithmetic inside it.
	_ = decimal.NewFromFloat(float64(price * rate)) // want `decimal\.NewFromFloat gets float arithmetic`

	// A parenthesised callee resolves to the same function.
	_ = (decimal.NewFromFloat)(price * qty) // want `decimal\.NewFromFloat gets float arithmetic`

	// A rounding call that is not divided by a power of ten.
	_ = decimal.NewFromFloat(math.Round(price*100) / 3) // want `decimal\.NewFromFloat gets float arithmetic`

	_ = decimal.NewFromFloatWithExponent(price*qty, -2) // want `decimal\.NewFromFloatWithExponent gets float arithmetic`
}

// NotExact: only a whole number divided by a power of ten is exempt.
func NotExact(price float64, cents int64, cents32 int32) {
	// Multiplying by 0.01 is not dividing by 100: 0.01 is not exact.
	_ = decimal.NewFromFloat(float64(cents) * 0.01) // want `decimal\.NewFromFloat gets float arithmetic`
	// A plain float divided by 100 has a fraction to begin with.
	_ = decimal.NewFromFloat(price / 100) // want `decimal\.NewFromFloat gets float arithmetic`
	// 1e23 is not exact in float64, so it is not a power of ten here.
	_ = decimal.NewFromFloat(float64(cents) / 1e23) // want `decimal\.NewFromFloat gets float arithmetic`
	// More arithmetic around the quotient.
	_ = decimal.NewFromFloat(float64(cents)/100 + price) // want `decimal\.NewFromFloat gets float arithmetic`
	// The float32 constructor: the quotient is rounded to float32.
	_ = decimal.NewFromFloat32(float32(cents32) / 100)        // want `decimal\.NewFromFloat32 gets float arithmetic`
	_ = decimal.NewFromFloat32(float32(float64(cents) / 100)) // want `decimal\.NewFromFloat32 gets float arithmetic`
}

func Float32(price, qty float32, r Rate) {
	_ = decimal.NewFromFloat32(price * qty) // want `decimal\.NewFromFloat32 gets float arithmetic`

	_ = decimal.NewFromFloat(float64(price))               // want `decimal\.NewFromFloat gets a float32 widened to float64, which adds binary noise; use NewFromFloat32 or decimal maths \(fromfloat\)`
	_ = decimal.NewFromFloat(float64(r))                   // want `decimal\.NewFromFloat gets a float32 widened to float64`
	_ = decimal.NewFromFloatWithExponent(float64(qty), -2) // want `decimal\.NewFromFloatWithExponent gets a float32 widened to float64`
}

// Float is a constraint whose types are all floats.
type Float interface{ ~float32 | ~float64 }

// Generic code is checked by the type set of its type parameters.
func Generic[T ~float64, F Float, S ~float32](price, qty T, fee F, rate S) {
	_ = decimal.NewFromFloat(float64(price * qty)) // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(float64(fee * 2))     // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(float64(rate))        // want `decimal\.NewFromFloat gets a float32 widened to float64`
}

// Signed looks through a sign and math.Abs: they keep the error.
func Signed(price, qty float64, p32 float32) {
	_ = decimal.NewFromFloat(-(price * qty))         // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(math.Abs(price * qty))  // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(math.Abs(float64(p32))) // want `decimal\.NewFromFloat gets a float32 widened to float64`
	total := price * qty
	_ = decimal.NewFromFloat(-total) // want `decimal\.NewFromFloat gets float arithmetic`
}

// Typed constants are rounded to their type at every step.
const (
	tenth32   float32 = 0.1
	tenth64   float64 = 0.1
	fifth64   float64 = 0.2
	percent64 float64 = 0.07
)

func TypedConstants() {
	_ = decimal.NewFromFloat(float64(tenth32))      // want `decimal\.NewFromFloat gets a float32 widened to float64`
	_ = decimal.NewFromFloat(float64(float32(0.1))) // want `decimal\.NewFromFloat gets a float32 widened to float64`
	_ = decimal.NewFromFloat(tenth64 + fifth64)     // want `decimal\.NewFromFloat gets float arithmetic`
	_ = decimal.NewFromFloat(percent64 * 100)       // want `decimal\.NewFromFloat gets float arithmetic`
	wide := float64(tenth32)
	_ = decimal.NewFromFloat(wide) // want `decimal\.NewFromFloat gets a float32 widened to float64`
}
