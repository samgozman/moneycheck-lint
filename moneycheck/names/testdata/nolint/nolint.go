// Package nolint exercises per-node suppression. A directive naming the
// plugin (moneycheck) suppresses; one naming other linters, or the analyzer
// (names), does not.
package nolint

func Suppressed(amount int64, price float64) {
	_ = float32(amount) //nolint:moneycheck

	// In a list, with a trailing explanation.
	_ = price * 2 //nolint:gocritic,moneycheck // display only

	// A directive on any line the expression spans suppresses it.
	_ = float32( //nolint:moneycheck
		amount,
	)
}

func Reported(amount int64, price float64) {
	_ = float32(amount) //nolint:gocritic // want `takes money`

	// golangci-lint knows this linter only as "moneycheck", so naming the
	// analyzer does not suppress.
	_ = price * 2 //nolint:names // want `float arithmetic on money`
}
