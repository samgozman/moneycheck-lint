// Package deferred scales configured money inside an integer conversion,
// and passes float arithmetic on it to a decimal constructor. While
// minorunits and fromfloat are enabled, the unrounded scaling and the
// arithmetic they report are left to them, also through a local; the rest
// is still reported here.
package deferred

import (
	"math"

	"github.com/shopspring/decimal"

	"moneytypesfixtures/model"
)

func Truncated(p model.Price, t model.Transfer, a model.Amount, qty float64) {
	// minorunits reports these conversions.
	_ = int64(p * 100)
	_ = int64(float64(p) * 100)
	_ = int64(t.Amount * 100)
	_ = int64(math.Abs(t.Amount) * 100)
	scaled := p * 100
	_ = int64(scaled)
	inPlace := p
	inPlace *= 100
	_ = int64(inPlace)

	// More arithmetic inside the scaling is not the scaling.
	_ = int64((t.Amount * qty) * 100) // want `model\.Transfer\.Amount`

	// An integer amount scaled in float: minorunits does not report it, so
	// the float arithmetic is reported here.
	_ = int64(float64(a) * 100) // want `float arithmetic on money \(model\.Amount\)`
}

func FromFloat(p model.Price, qty float64) {
	// fromfloat reports these constructors.
	_ = decimal.NewFromFloat(float64(p) * qty)
	total := float64(p) * qty
	_ = decimal.NewFromFloat(total)

	// fromfloat sees no arithmetic at the argument itself.
	_ = decimal.NewFromFloat(math.Max(float64(p)*qty, 1)) // want `model\.Price`
}

// Past the scaling minorunits reports, more float arithmetic on the scaled
// local is still this rule's.
func PastScaling(t model.Transfer, qty float64) float64 {
	x := t.Amount * 100
	_ = int64(x)
	return x * qty // want `model\.Transfer\.Amount`
}
