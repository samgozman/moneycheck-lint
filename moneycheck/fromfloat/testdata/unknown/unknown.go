// Package unknown passes floats whose origin the analyzer cannot see, which it
// leaves alone.
package unknown

import "github.com/shopspring/decimal"

var rate float64

func load() float64 { return 0 }

func Unknown(price float64) {
	// A package variable, a call result and a parameter: unknown origin.
	_ = decimal.NewFromFloat(rate)
	_ = decimal.NewFromFloat(load())
	_ = decimal.NewFromFloat(price)

	// A local assigned only from unknown values, or from itself.
	amount := load()
	amount = amount
	_ = decimal.NewFromFloat(amount)

	// A tuple result is not an expression of its own.
	f, _ := decimal.NewFromFloat(price).Float64()
	_ = decimal.NewFromFloat(f)
}

func Closure(price, qty float64) func() decimal.Decimal {
	// The closure's own tracer does not see the outer local's assignment.
	total := price * qty
	return func() decimal.Decimal {
		return decimal.NewFromFloat(total)
	}
}
