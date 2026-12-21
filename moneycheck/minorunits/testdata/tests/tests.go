// Package tests: a regular file is checked even when _test.go files are not.
package tests

import "github.com/shopspring/decimal"

func Cents(price decimal.Decimal) int64 {
	return int64(price.InexactFloat64() * 100) // want `truncates`
}
