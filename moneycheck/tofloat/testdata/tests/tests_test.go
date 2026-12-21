package tests

import "github.com/shopspring/decimal"

// Tests compare against floats on purpose; by default they are not checked.
func expected(price decimal.Decimal, qty float64) float64 {
	return price.InexactFloat64() * qty
}
