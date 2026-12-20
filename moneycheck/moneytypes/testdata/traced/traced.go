// Package traced reads configured fields into plain-typed locals: the
// locals are followed to their assignments.
package traced

import (
	"math"

	"moneytypesfixtures/model"
)

func Traced(t model.Transfer, pt *model.Transfer, qty float64) {
	fee := t.Fee       // an int64
	_ = float32(fee)   // want `float32\(fee\) takes money \(model\.Transfer\.Fee\)`
	amount := t.Amount // a float64
	_ = amount * qty   // want `float arithmetic on money \(model\.Transfer\.Amount\)`
	var total float64 = pt.Amount
	total += qty // want `model\.Transfer\.Amount`
	again := amount
	_ = again / 3 // want `model\.Transfer\.Amount`
	whole := int64(amount)
	_ = float32(whole) // want `model\.Transfer\.Amount`

	// Reported once, where the money enters float: an integer converted to
	// float64 is exact, so that is the division.
	f := float64(fee)
	_ = f / 100           // want `model\.Transfer\.Fee`
	doubled := amount * 2 // want `model\.Transfer\.Amount`
	_ = doubled + 1

	_ = total
}

func Closure(t model.Transfer) func() float64 {
	fee := t.Fee
	return func() float64 {
		// fee is a local of the enclosing function: unknown origin here.
		return float64(fee)
	}
}

// A rounding call ends a local's earlier values only on every path to the
// use: rounded in a branch, the unrounded value still reaches it.
func BranchRound(p model.Price, cond bool) float64 {
	c := float64(p)
	if cond {
		c = math.Round(c)
	}
	return c * 1.1 // want `model\.Price`
}

// Rounded money is still money, also in straight-line code.
func RoundedMoney(p model.Price) (float64, float64) {
	c := float64(p)
	c = math.Round(c)
	d := float64(p)
	d = math.Round(d * 100)
	return c * 1.1, d / 100 // want `model\.Price` `model\.Price`
}

// A sum term rounded in one branch only is not a whole number.
func BranchWholeTerm(p model.Price, f float64, cond bool) (float64, float64) {
	c := f * 1.5
	if cond {
		c = math.Round(c)
	}
	var e float64
	if cond {
		e = f * 1.5
	} else {
		e = math.Round(f)
	}
	return math.Round((float64(p) + c) * 100), math.Round((float64(p) + e) * 100) // want `model\.Price` `model\.Price`
}

// Rounded on every path to the use, in the use's own block, the term is a
// whole number.
func WholeTerm(p model.Price, f float64, cond bool) float64 {
	c := f * 1.5
	c = math.Round(c)
	if cond {
		d := f * 1.5
		d = math.Round(d)
		return math.Round((float64(p) + d) * 100)
	}
	return math.Round((float64(p) + c) * 100)
}
