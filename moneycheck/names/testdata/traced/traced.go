// Package traced reads money-like names into locals whose own names do not
// match: the locals are followed to their assignments.
package traced

import (
	"math"

	"namesfixtures/model"
)

func Traced(o model.Order, amountCents int64, qty float64) {
	v := o.Price     // a float64
	_ = v * qty      // want `float arithmetic on money \(by name: o\.Price\)`
	n := amountCents // an int64
	_ = float32(n)   // want `float32\(n\) takes money \(by name: amountCents\)`
	var t float64 = o.Amount
	t += qty // want `by name: o\.Amount`
	again := v
	_ = again / 3 // want `by name: o\.Price`
	whole := int64(v)
	_ = float32(whole) // want `by name: o\.Price`

	// Reported once, where the value enters float: an integer converted to
	// float64 is exact, so that is the division.
	f := float64(n)
	_ = f / 100 // want `by name: amountCents`
	d := v * 2  // want `by name: o\.Price`
	_ = d + 1

	// A local whose own name matches is a source of its own: the exact
	// conversion is not reported, the arithmetic on it is.
	amount := float64(amountCents)
	_ = amount / 100 // want `by name: amount`
}

func Closure(o model.Order) func() float64 {
	v := o.Price
	return func() float64 {
		// v is a local of the enclosing function: unknown origin here.
		return v * 2
	}
}

// A rounding call ends a local's earlier values only on every path to the
// use: rounded in a branch, the unrounded value still reaches it.
func BranchRound(price float64, cond bool) float64 {
	c := price
	if cond {
		c = math.Round(c)
	}
	return c * 1.1 // want `by name: price`
}

// Rounded money is still money, also in straight-line code.
func RoundedMoney(price float64) float64 {
	c := price
	c = math.Round(c)
	return c * 1.1 // want `by name: price`
}

// A sum term rounded in one branch only is not a whole number.
func BranchWholeTerm(price, f float64, cond bool) float64 {
	var c float64
	if cond {
		c = f * 1.5
	} else {
		c = math.Round(f)
	}
	return math.Round((price + c) * 100) // want `by name: price`
}

// Rounded on every path to the use, the term is a whole number.
func WholeTerm(price, f float64) float64 {
	c := f * 1.5
	c = math.Round(c)
	return math.Round((price + c) * 100)
}
