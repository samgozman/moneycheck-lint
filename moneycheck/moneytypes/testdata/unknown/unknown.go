// Package unknown takes into float values the rule cannot see as configured
// money: plain parameters and fields, package variables, results of other
// functions, a closure's view of an outer local, and a float field or
// variable assigned from money. None of it is reported.
package unknown

import "moneytypesfixtures/model"

type Line struct {
	Price float64
}

var total float64

func priceOf(p model.Price) float64 { return float64(p) }

func Unknown(price float64, l Line, p model.Price, t model.Transfer) {
	_ = price * 2
	_ = l.Price * 1.5
	_ = total / 3

	// Only locals are traced, not other functions.
	_ = priceOf(p) * 2

	// A closure sees an outer local as unknown.
	v := float64(p)
	_ = func() float64 { return v * 2 }

	// A field or package variable assigned money is not traced.
	l.Price = t.Amount
	_ = l.Price * 2
	total = t.Amount
	_ = total * 2
}
