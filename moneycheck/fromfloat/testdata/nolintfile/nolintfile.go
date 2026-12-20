//nolint:moneycheck // whole-file suppression: a directive before the package clause

// Package nolintfile is suppressed as a whole, so nothing below is reported.
package nolintfile

import "github.com/shopspring/decimal"

func Total(price, qty float64) decimal.Decimal {
	return decimal.NewFromFloat(price * qty)
}
