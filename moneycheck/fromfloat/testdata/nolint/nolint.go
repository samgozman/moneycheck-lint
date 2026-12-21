// Package nolint exercises per-call suppression. A directive naming the plugin
// (moneycheck) suppresses; one naming other linters, or the analyzer
// (fromfloat), does not.
package nolint

import "github.com/shopspring/decimal"

func Suppressed(price, qty float64) {
	_ = decimal.NewFromFloat(price * qty) //nolint:moneycheck

	// In a list, with a trailing explanation.
	_ = decimal.NewFromFloat(price * qty) //nolint:gocritic,moneycheck // display only

	// A bare //nolint with an explanation after it.
	_ = decimal.NewFromFloat(price * qty) //nolint // display only

	// A directive on any line the call spans suppresses it.
	_ = decimal.NewFromFloat( //nolint:moneycheck
		price * qty,
	)
	// An own-line directive covers the statement that starts below it, in
	// the same column, all of it.
	//nolint:moneycheck
	if true {
		_ = decimal.NewFromFloat(price * qty)
	}
}

// An own-line directive above a declaration covers the whole of it.
//
//nolint:moneycheck
func SuppressedDecl(price, qty float64) {
	_ = decimal.NewFromFloat(price * qty)
}

func Reported(price, qty float64) {
	_ = decimal.NewFromFloat(price * qty) //nolint:gocritic // want `decimal\.NewFromFloat gets float arithmetic`

	// golangci-lint knows this linter only as "moneycheck", so naming the
	// analyzer does not suppress.
	_ = decimal.NewFromFloat(price * qty) //nolint:fromfloat // want `decimal\.NewFromFloat gets float arithmetic`

	// An own-line directive naming another linter covers nothing.
	//nolint:gocritic
	if true {
		_ = decimal.NewFromFloat(price * qty) // want `decimal\.NewFromFloat gets float arithmetic`
	}
}
