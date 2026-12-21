// Package nolint exercises per-node suppression. A directive naming the
// plugin (moneycheck) suppresses; one naming other linters, or the analyzer
// (moneytypes), does not.
package nolint

import "moneytypesfixtures/model"

func Suppressed(a model.Amount, p model.Price) {
	_ = float32(a) //nolint:moneycheck

	// In a list, with a trailing explanation.
	_ = p * 2 //nolint:gocritic,moneycheck // display only

	// A directive on any line the expression spans suppresses it.
	_ = float32( //nolint:moneycheck
		a,
	)
	// An own-line directive covers the statement that starts below it, in
	// the same column, all of it.
	//nolint:moneycheck
	if true {
		_ = float32(a)
	}
}

// An own-line directive above a declaration covers the whole of it.
//
//nolint:moneycheck
func SuppressedDecl(a model.Amount, p model.Price) {
	_ = float32(a)
}

func Reported(a model.Amount, p model.Price) {
	_ = float32(a) //nolint:gocritic // want `takes money`

	// golangci-lint knows this linter only as "moneycheck", so naming the
	// analyzer does not suppress.
	_ = p * 2 //nolint:moneytypes // want `float arithmetic on money`

	// An own-line directive naming another linter covers nothing.
	//nolint:gocritic
	if true {
		_ = float32(a) // want `takes money`
	}
}
