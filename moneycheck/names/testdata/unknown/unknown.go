// Package unknown takes into float values whose names do not match, and
// whose origin the rule cannot follow to a name that does: parameters,
// package variables, results of other functions (even with a matching
// name), a closure's view of an outer local, and a field or variable
// assigned from a matching name. None of it is reported.
package unknown

import "namesfixtures/model"

type Line struct {
	Cost float64
}

var cost float64

func amountOf(o model.Order) float64 { return o.Amount }

func Unknown(cost2 float64, l Line, o model.Order) {
	_ = cost2 * 2
	_ = l.Cost * 1.5
	_ = cost / 3

	// A call is not a name, and other functions are not traced.
	_ = amountOf(o) * 2
	_ = o.TotalAmount() * 2

	// A closure sees an outer local as unknown.
	v := o.Price
	_ = func() float64 { return v * 2 }

	// A field or package variable assigned money is not traced.
	l.Cost = o.Amount
	_ = l.Cost * 2
	cost = o.Price
	_ = cost * 2
}
