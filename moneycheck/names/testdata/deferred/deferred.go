// Package deferred is checked with model.Cents and model.Order.Amount
// configured for moneytypes, which is enabled: a configured value entering
// float is left to moneytypes even when its name matches too.
package deferred

import "namesfixtures/model"

func Owned(o model.Order, priceCents model.Cents, amount float64) {
	// moneytypes reports these.
	_ = o.Amount * 2
	_ = float32(priceCents)

	// Not configured: only the name says money.
	_ = o.Price * 2                  // want `by name: o\.Price`
	_ = float32(o.AmountCents)       // want `by name: o\.AmountCents`
	_ = amount * 2                   // want `by name: amount`
	_ = float64(priceCents) + amount // moneytypes reports the sum: Cents enters float there
}
