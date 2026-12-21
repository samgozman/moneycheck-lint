// Package aliased imports the model package under another name; the types
// and fields still resolve.
package aliased

import m "moneytypesfixtures/model"

func Aliased(a m.Amount, p m.Price, t *m.Transfer) {
	_ = float32(a)     // want `float32\(a\) takes money \(model\.Amount\)`
	_ = p * 2          // want `float arithmetic on money \(model\.Price\)`
	_ = t.Amount / 3   // want `model\.Transfer\.Amount`
	_ = float32(t.Fee) // want `model\.Transfer\.Fee`
}
