// Package tests: a regular file is checked even when _test.go files are not.
package tests

import "github.com/shopspring/decimal"

func Total(price, qty float64) decimal.Decimal {
	return decimal.NewFromFloat(price * qty) // want `decimal\.NewFromFloat gets float arithmetic`
}
