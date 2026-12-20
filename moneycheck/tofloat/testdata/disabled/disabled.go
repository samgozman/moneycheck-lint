// Package disabled is checked with the rule turned off, so nothing is
// reported.
package disabled

import "github.com/shopspring/decimal"

func Total(price decimal.Decimal, qty float64) int64 {
	return int64(price.InexactFloat64() * qty)
}
