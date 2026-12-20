// Package flagged takes numeric values with money-like names into float.
package flagged

import (
	"math"

	"namesfixtures/model"
)

func Conversions(amount int64, price float32, o model.Order, po *model.Order, w model.Wrapped) {
	_ = float32(amount)         // want `float32\(amount\) takes money \(by name: amount\) into a float, which cannot hold most decimal fractions exactly; keep integer minor units or a decimal \(names\)`
	_ = float32(o.AmountCents)  // want `float32\(o\.AmountCents\) takes money \(by name: o\.AmountCents\)`
	_ = float32(po.AmountCents) // want `by name: po\.AmountCents`
	_ = float32(w.AmountCents)  // want `by name: w\.AmountCents`
	_ = float32(-amount)        // want `by name: amount`
	_ = float32(o.Price)        // want `float32\(o\.Price\) takes money \(by name: o\.Price\)`

	// Widening a float32 changes the underlying type, so it is no rename.
	_ = float64(price) // want `float64\(price\) takes money \(by name: price\)`

	// An integer converted to float64 is exact, so the float arithmetic on
	// it is where the money enters float. Integer arithmetic is exact and
	// still money.
	_ = float64(amount) / 100               // want `float arithmetic on money \(by name: amount\)`
	_ = float64(amount) * 1.5 * 2           // want `float arithmetic on money \(by name: amount\)`
	_ = float64(amount*2) / 100             // want `by name: amount`
	_ = float64(o.AmountCents-amount) / 100 // want `by name: o\.AmountCents`
}

func ExactConversions(amount int64, o model.Order, po *model.Order) float64 {
	// An integer converted to float64 is exact below 2^53, as an integer
	// amount of minor units passed on as a float64 is.
	_ = float64(amount)
	_ = float64(-amount)
	_ = float64(o.AmountCents)
	_ = float64(po.AmountCents + amount)
	_ = math.Abs(float64(amount))
	return float64(amount)
}

func Arithmetic(amount, qty float64, o model.Order, po *model.Order, w *model.Wrapped) {
	// A rounded sum with a float of unknown origin is not sanctioned.
	_ = math.Round((amount + qty) * 100) // want `by name: amount`
	_ = amount * 2                       // want `float arithmetic on money \(by name: amount\) adds binary rounding error; keep integer minor units or a decimal \(names\)`
	_ = 2 * amount                       // want `by name: amount`
	_ = amount / 3                       // want `by name: amount`
	_ = qty * o.Price                    // want `float arithmetic on money \(by name: o\.Price\)`
	_ = po.Amount - qty                  // want `by name: po\.Amount`
	_ = w.Price + qty                    // want `by name: w\.Price`
	_ = -amount + 1                      // want `by name: amount`
	_ = (amount) * 1.1                   // want `by name: amount`

	// Scaling to minor units without rounding is float arithmetic too; the
	// minorunits rule also reports it when it is converted to an integer.
	_ = amount * 100 // want `by name: amount`

	// Reported once, at the innermost arithmetic.
	_ = amount*2 + 1      // want `by name: amount`
	_ = -(amount * 2) * 3 // want `by name: amount`

	// Inside a rounding call, arithmetic other than the scaling is reported.
	_ = math.Round((amount + qty) * 100) // want `by name: amount`

	// Ceil, Floor and Trunc turn the binary error of a sum into a whole
	// minor unit: math.Ceil((0.1 + 0.2) * 100) is 31.
	_ = math.Ceil((o.Price + amount) * 100)  // want `by name: o\.Price`
	_ = math.Floor((o.Price - amount) * 100) // want `by name: o\.Price`

	// Rounding without scaling to minor units is no exemption.
	_ = math.Round(o.Price * 3) // want `by name: o\.Price`

	var total float64
	total += o.Price // want `by name: o\.Price`
	amount *= 2      // want `by name: amount`
	amount++         // want `by name: amount`
	o.Price--        // want `by name: o\.Price`
	_ = total
}

// A package-level initialiser and a closure are checked too: the name is
// matched where it is read, so a closure still sees it.
var basePrice float64

var doubled = basePrice * 2 // want `by name: basePrice`

func Closure(amount int64) func() float64 {
	return func() float64 {
		return float64(amount) / 100 // want `float arithmetic on money \(by name: amount\)`
	}
}

// Generic code is checked by the type set of its type parameters.
func Generic[T ~float64, I ~int64](amount T, price I) {
	_ = amount * 2     // want `float arithmetic on money \(by name: amount\)`
	_ = float32(price) // want `float32\(price\) takes money \(by name: price\)`
}
