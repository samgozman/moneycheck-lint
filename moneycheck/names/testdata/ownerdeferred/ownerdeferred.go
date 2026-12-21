// Package ownerdeferred is checked with minorunits and fromfloat enabled:
// the unrounded scaling minorunits reports, and the arithmetic fromfloat
// reports, are left to them, also through a local.
package ownerdeferred

import (
	"math"
	"strconv"

	"github.com/shopspring/decimal"

	"namesfixtures/model"
)

func MinorUnits(amount, price, qty float64, o model.Order) {
	// minorunits reports these conversions.
	_ = int64(amount * 100)
	_ = int64(o.Price * 100)
	scaled := amount * 100
	_ = int64(scaled)
	inPlace := price
	inPlace *= 100
	_ = int64(inPlace)

	// More arithmetic inside the scaling is not the scaling.
	_ = int64((amount * qty) * 100) // want `by name: amount`
}

func FromFloat(amount, price, qty float64) {
	// fromfloat reports these constructors.
	_ = decimal.NewFromFloat(price * qty)
	total := amount * qty
	_ = decimal.NewFromFloat(total)

	// fromfloat sees no arithmetic at the argument itself.
	_ = decimal.NewFromFloat(math.Max(price*qty, 1)) // want `by name: price`
}

// The arithmetic fromfloat blames is left to it however many locals deep;
// a sum under a scaling minorunits reports is still this rule's.
func DeepLocals(price, fee, qty float64) {
	t := price * qty
	u := t + 1
	_ = decimal.NewFromFloat(u)

	s := price + fee // want `by name: price`
	c := s * 100
	_ = int64(c)
}

// Past the scaling minorunits reports, more float arithmetic on the scaled
// local is still this rule's.
func PastScaling(amount, qty float64) float64 {
	x := amount * 100
	_ = int64(x)
	return x * qty // want `by name: amount`
}

// fromfloat reports a float formatted into the string a decimal parses too.
func FromString(price, qty float64) {
	_ = decimal.RequireFromString(strconv.FormatFloat(price*qty, 'f', -1, 64))
}
