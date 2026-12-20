// Package unknown does float arithmetic on values whose origin the rule cannot
// see: parameters, fields, package variables, results of other functions,
// and a closure's view of an outer local. None of it is reported.
package unknown

import "github.com/shopspring/decimal"

type Line struct {
	Price float64
}

var rate float64

func priceOf(d decimal.Decimal) float64 { return d.InexactFloat64() }

func Unknown(amount float64, l Line, d decimal.Decimal) {
	_ = amount * 2
	_ = l.Price * rate
	_ = int64(amount)
	_ = decimal.NewFromFloat(amount)

	// Only locals are traced, not other functions.
	_ = priceOf(d) * 2

	// A closure sees an outer local as unknown.
	f := d.InexactFloat64()
	_ = func() float64 { return f * 2 }

	// A field or package variable assigned a decimal float is not traced.
	l.Price = d.InexactFloat64()
	_ = l.Price * 2
	rate = d.InexactFloat64()
	_ = rate * 2
}
