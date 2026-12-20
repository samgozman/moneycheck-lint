// Package disabled is checked with the rule turned off, so nothing is
// reported.
package disabled

import "github.com/shopspring/decimal"

func Cents(price decimal.Decimal) int64 {
	return int64(price.InexactFloat64() * 100)
}
