// Package aliased imports the model package under another name; field names
// still match.
package aliased

import m "namesfixtures/model"

func Aliased(o m.Order, w *m.Wrapped) {
	_ = o.Price * 2            // want `by name: o\.Price`
	_ = float32(w.AmountCents) // want `by name: w\.AmountCents`
}
