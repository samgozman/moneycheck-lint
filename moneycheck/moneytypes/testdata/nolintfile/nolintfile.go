//nolint:moneycheck // whole-file suppression: a directive before the package clause

// Package nolintfile is suppressed as a whole, so nothing below is reported.
package nolintfile

import "moneytypesfixtures/model"

func Total(a model.Amount, p model.Price) float64 {
	return float64(a) + float64(p*2)
}
