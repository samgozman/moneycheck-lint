// Package notdeferred holds the deferred fixture's code with minorunits and
// fromfloat disabled: what they would report is reported here.
package notdeferred

import (
	"math"

	"github.com/shopspring/decimal"

	"moneytypesfixtures/model"
)

func Truncated(p model.Price, t model.Transfer, a model.Amount, qty float64) {
	// minorunits would report these conversions.
	_ = int64(p * 100)                  // want `model\.Price`
	_ = int64(float64(p) * 100)         // want `model\.Price`
	_ = int64(t.Amount * 100)           // want `model\.Transfer\.Amount`
	_ = int64(math.Abs(t.Amount) * 100) // want `model\.Transfer\.Amount`
	scaled := p * 100                   // want `model\.Price`
	_ = int64(scaled)
	inPlace := p
	inPlace *= 100 // want `model\.Price`
	_ = int64(inPlace)

	// More arithmetic inside the scaling is not the scaling.
	_ = int64((t.Amount * qty) * 100) // want `model\.Transfer\.Amount`

	// An integer amount scaled in float: minorunits does not report it, so
	// the float arithmetic is reported here.
	_ = int64(float64(a) * 100) // want `float arithmetic on money \(model\.Amount\)`
}

func FromFloat(p model.Price, qty float64) {
	// fromfloat would report these constructors.
	_ = decimal.NewFromFloat(float64(p) * qty) // want `model\.Price`
	total := float64(p) * qty                  // want `model\.Price`
	_ = decimal.NewFromFloat(total)

	_ = decimal.NewFromFloat(math.Max(float64(p)*qty, 1)) // want `model\.Price`
}

// With minorunits off, the scaling is where the money enters float.
func PastScaling(t model.Transfer, qty float64) float64 {
	x := t.Amount * 100 // want `model\.Transfer\.Amount`
	_ = int64(x)
	return x * qty
}
