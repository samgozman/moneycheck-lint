// Package nolint exercises per-use suppression. A directive naming the plugin
// (moneycheck) suppresses; one naming other linters, or the analyzer
// (tofloat), does not.
package nolint

import "github.com/shopspring/decimal"

func Suppressed(price decimal.Decimal, qty float64) {
	_ = price.InexactFloat64() * qty //nolint:moneycheck

	// In a list, with a trailing explanation.
	_ = int64(price.InexactFloat64()) //nolint:gocritic,moneycheck // display only

	// A directive on any line the use spans suppresses it.
	_ = decimal.NewFromFloat( //nolint:moneycheck
		price.InexactFloat64(),
	)

	f := price.InexactFloat64()
	f *= qty //nolint:moneycheck
	f++      //nolint:moneycheck
	// An own-line directive covers the statement that starts below it, in
	// the same column, all of it.
	//nolint:moneycheck
	if true {
		_ = price.InexactFloat64() * qty
	}
}

// An own-line directive above a declaration covers the whole of it.
//
//nolint:moneycheck
func SuppressedDecl(price decimal.Decimal, qty float64) {
	_ = price.InexactFloat64() * qty
}

func Reported(price decimal.Decimal, qty float64) {
	_ = price.InexactFloat64() * qty //nolint:gocritic // want `float arithmetic`

	// golangci-lint knows this linter only as "moneycheck", so naming the
	// analyzer does not suppress.
	_ = price.InexactFloat64() * qty //nolint:tofloat // want `float arithmetic`

	// An own-line directive naming another linter covers nothing.
	//nolint:gocritic
	if true {
		_ = price.InexactFloat64() * qty // want `float arithmetic`
	}
}
