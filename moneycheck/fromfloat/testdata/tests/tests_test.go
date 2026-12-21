package tests

import "github.com/shopspring/decimal"

// Tests compute expected values with floats on purpose; by default they are
// not checked.
func expected(price, qty float64) decimal.Decimal {
	return decimal.NewFromFloat(price * qty)
}
