// Package flagged takes configured money types and fields into float.
package flagged

import (
	"math"

	"moneytypesfixtures/model"
)

func Conversions(a model.Amount, p model.Price, t model.Transfer, pt *model.Transfer, w model.Wrapped) {
	_ = float32(a)          // want `float32\(a\) takes money \(model\.Amount\) into a float, which cannot hold most decimal fractions exactly; keep integer minor units or a decimal \(moneytypes\)`
	_ = float32(t.Fee)      // want `float32\(t\.Fee\) takes money \(model\.Transfer\.Fee\)`
	_ = float32(pt.Fee)     // want `model\.Transfer\.Fee`
	_ = float32(w.Fee)      // want `model\.Transfer\.Fee`
	_ = float32(p)          // want `float32\(p\) takes money \(model\.Price\)`
	_ = float32(t.Amount)   // want `model\.Transfer\.Amount`
	_ = float32(int64(p))   // want `model\.Price`
	_ = float32(-a)         // want `model\.Amount`
	_ = float64(float32(a)) // want `float32\(a\) takes money`

	// An integer converted to float64 is exact, so the float arithmetic on
	// it is where the money enters float. Integer arithmetic on money is
	// exact and still money.
	_ = float64(a) / 100        // want `float arithmetic on money \(model\.Amount\)`
	_ = float64(a) * 1.5 * 2    // want `float arithmetic on money \(model\.Amount\)`
	_ = model.Price(a) * 2      // want `model\.Price`
	_ = float64(t.Fee*2) / 100  // want `model\.Transfer\.Fee`
	_ = float64(-(a + a)) / 100 // want `model\.Amount`
	sum := t.Fee + pt.Fee
	_ = float64(sum) * 1.5 // want `model\.Transfer\.Fee`
}

func Arithmetic(p model.Price, t model.Transfer, pt *model.Transfer, w *model.Wrapped, qty float64) {
	_ = p * 2                    // want `float arithmetic on money \(model\.Price\) adds binary rounding error; keep integer minor units or a decimal \(moneytypes\)`
	_ = 2 * p                    // want `model\.Price`
	_ = p + p                    // want `model\.Price`
	_ = p / 3                    // want `model\.Price`
	_ = p - 1                    // want `model\.Price`
	_ = t.Amount * qty           // want `float arithmetic on money \(model\.Transfer\.Amount\)`
	_ = qty * pt.Amount          // want `model\.Transfer\.Amount`
	_ = w.Amount - qty           // want `model\.Transfer\.Amount`
	_ = -t.Amount + 1            // want `model\.Transfer\.Amount`
	_ = math.Abs(float64(p)) + 1 // want `model\.Price`
	_ = (t.Amount) * 1.1         // want `model\.Transfer\.Amount`
	_ = float64(p) * 2           // want `model\.Price`

	// Scaling to minor units without rounding is float arithmetic too; the
	// minorunits rule also reports it when it is converted to an integer.
	_ = p * 100 // want `model\.Price`

	// Reported once, at the innermost arithmetic.
	_ = p*2 + 1      // want `model\.Price`
	_ = (p * 2) / 3  // want `model\.Price`
	_ = -(p * 2) * 3 // want `model\.Price`

	// Inside a rounding call, arithmetic other than the scaling or a sum of
	// money is reported.
	_ = math.Round(float64((p*2 + 1) * 100)) // want `model\.Price`
	_ = math.Round((t.Amount + qty) * 100)   // want `model\.Transfer\.Amount`

	// Ceil, Floor and Trunc turn the binary error of a sum into a whole
	// minor unit: math.Ceil((0.1 + 0.2) * 100) is 31.
	_ = math.Ceil((t.Amount + float64(p)) * 100)  // want `model\.Transfer\.Amount`
	_ = math.Floor((t.Amount - float64(p)) * 100) // want `model\.Transfer\.Amount`
	_ = math.Trunc((t.Amount + float64(p)) * 100) // want `model\.Transfer\.Amount`

	// Rounding without scaling to minor units is no exemption.
	_ = math.Round(t.Amount * 3) // want `model\.Transfer\.Amount`

	var total float64
	total += t.Amount // want `model\.Transfer\.Amount`
	p *= 2            // want `model\.Price`
	t.Amount -= qty   // want `model\.Transfer\.Amount`
	p++               // want `model\.Price`
	t.Amount--        // want `model\.Transfer\.Amount`
	_ = total
}

// A package-level initialiser and a closure are checked too.
var fee = float32(model.Transfer{}.Fee) // want `model\.Transfer\.Fee`

func Closure(a model.Amount) func() float64 {
	return func() float64 {
		return float64(a) / 100 // want `float arithmetic on money \(model\.Amount\)`
	}
}
