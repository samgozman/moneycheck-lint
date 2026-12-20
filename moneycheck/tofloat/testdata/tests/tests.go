// Package tests: a regular file is checked even when _test.go files are not.
package tests

import "github.com/shopspring/decimal"

func Total(price decimal.Decimal, qty float64) float64 {
	return price.InexactFloat64() * qty // want `float arithmetic`
}
