// Package ownernotdeferred holds the ownerdeferred fixture's code with
// minorunits and fromfloat disabled: the names rule reports what they
// would have.
package ownernotdeferred

import (
	"math"
	"strconv"

	"github.com/shopspring/decimal"

	"namesfixtures/model"
)

func MinorUnits(amount, price, qty float64, o model.Order) {
	// minorunits would report these conversions.
	_ = int64(amount * 100)  // want `by name: amount`
	_ = int64(o.Price * 100) // want `by name: o\.Price`
	scaled := amount * 100   // want `by name: amount`
	_ = int64(scaled)
	inPlace := price
	inPlace *= 100 // want `by name: price`
	_ = int64(inPlace)

	// More arithmetic inside the scaling is not the scaling.
	_ = int64((amount * qty) * 100) // want `by name: amount`
}

func FromFloat(amount, price, qty float64) {
	// fromfloat would report these constructors.
	_ = decimal.NewFromFloat(price * qty) // want `by name: price`
	total := amount * qty                 // want `by name: amount`
	_ = decimal.NewFromFloat(total)

	// fromfloat sees no arithmetic at the argument itself.
	_ = decimal.NewFromFloat(math.Max(price*qty, 1)) // want `by name: price`
}

// With fromfloat and minorunits off, the arithmetic in locals feeding
// their calls is reported here.
func DeepLocals(price, fee, qty float64) {
	t := price * qty // want `by name: price`
	u := t + 1
	_ = decimal.NewFromFloat(u)

	s := price + fee // want `by name: price`
	c := s * 100
	_ = int64(c)
}

// With minorunits off, the scaling is where the money enters float.
func PastScaling(amount, qty float64) float64 {
	x := amount * 100 // want `by name: amount`
	_ = int64(x)
	return x * qty
}

// fromfloat reports a float formatted into the string a decimal parses too.
func FromString(price, qty float64) {
	_ = decimal.RequireFromString(strconv.FormatFloat(price*qty, 'f', -1, 64)) // want `by name: price`
}
