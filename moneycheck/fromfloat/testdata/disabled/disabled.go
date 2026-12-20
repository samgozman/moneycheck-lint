// Package disabled is checked with the rule turned off, so nothing is
// reported.
package disabled

import "github.com/shopspring/decimal"

func Total(price, qty float64) decimal.Decimal {
	return decimal.NewFromFloat(price * qty)
}
