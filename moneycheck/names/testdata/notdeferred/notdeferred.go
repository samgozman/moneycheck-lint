// Package notdeferred holds the deferred fixture's code with moneytypes
// disabled: a configured value with a matching name is reported here.
package notdeferred

import "namesfixtures/model"

func Owned(o model.Order, priceCents model.Cents, amount float64) {
	// moneytypes would report these.
	_ = o.Amount * 2        // want `by name: o\.Amount`
	_ = float32(priceCents) // want `by name: priceCents`

	// Not configured: only the name says money.
	_ = o.Price * 2                  // want `by name: o\.Price`
	_ = float32(o.AmountCents)       // want `by name: o\.AmountCents`
	_ = amount * 2                   // want `by name: amount`
	_ = float64(priceCents) + amount // want `by name: priceCents`
}
