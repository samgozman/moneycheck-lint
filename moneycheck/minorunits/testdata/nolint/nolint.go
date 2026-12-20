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
}

func Reported(price decimal.Decimal) {
	_ = int64(price.InexactFloat64() * 100) //nolint:gocritic // want `truncates`

	// golangci-lint knows this linter only as "moneycheck", so naming the
	// analyzer does not suppress.
	_ = int64(price.InexactFloat64() * 100) //nolint:minorunits // want `truncates`
}
