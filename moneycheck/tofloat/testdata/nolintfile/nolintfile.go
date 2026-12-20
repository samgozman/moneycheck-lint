//nolint:moneycheck // whole-file suppression: a directive before the package clause

// Package nolintfile is suppressed as a whole, so nothing below is reported.
package nolintfile

import "github.com/shopspring/decimal"

func Total(price decimal.Decimal, qty float64) float64 {
	return price.InexactFloat64() * qty
}
