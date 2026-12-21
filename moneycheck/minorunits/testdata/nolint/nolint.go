// Package nolint exercises per-conversion suppression. A directive naming the
// plugin (moneycheck) suppresses; one naming other linters, or the analyzer
// (minorunits), does not.
package nolint

import "github.com/shopspring/decimal"

func Suppressed(price decimal.Decimal) {
	_ = int64(price.InexactFloat64() * 100) //nolint:moneycheck

	// In a list, with a trailing explanation.
	_ = int64(price.InexactFloat64() * 100) //nolint:gocritic,moneycheck // whole amounts only

	// A directive on any line the conversion spans suppresses it.
	_ = int64( //nolint:moneycheck
		price.InexactFloat64() * 100,
	)
	// An own-line directive covers the statement that starts below it, in
	// the same column, all of it.
	//nolint:moneycheck
	if true {
		_ = int64(price.InexactFloat64() * 100)
	}
}

// An own-line directive above a declaration covers the whole of it.
//
//nolint:moneycheck
func SuppressedDecl(price decimal.Decimal) {
	_ = int64(price.InexactFloat64() * 100)
}

func Reported(price decimal.Decimal) {
	_ = int64(price.InexactFloat64() * 100) //nolint:gocritic // want `truncates`

	// golangci-lint knows this linter only as "moneycheck", so naming the
	// analyzer does not suppress.
	_ = int64(price.InexactFloat64() * 100) //nolint:minorunits // want `truncates`

	// An own-line directive naming another linter covers nothing.
	//nolint:gocritic
	if true {
		_ = int64(price.InexactFloat64() * 100) // want `truncates`
	}
}
