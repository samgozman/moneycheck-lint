package tests

import "github.com/shopspring/decimal"

// Tests compute expected values with floats on purpose; by default they are
// not checked.
func expected(price decimal.Decimal) int64 {
	return int64(price.InexactFloat64() * 100)
}
