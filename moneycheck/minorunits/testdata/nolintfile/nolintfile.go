//nolint:moneycheck // whole-file suppression: a directive before the package clause

// Package nolintfile is suppressed as a whole, so nothing below is reported.
package nolintfile

import "github.com/shopspring/decimal"

func Cents(price decimal.Decimal) int64 {
	return int64(price.InexactFloat64() * 100)
}
