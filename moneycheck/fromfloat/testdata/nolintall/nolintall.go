// Package nolintall shows the directives that suppress every linter.
package nolintall

import "github.com/shopspring/decimal"

func Suppressed(price, qty float64) {
	_ = decimal.NewFromFloat(price * qty) //nolint:all
	_ = decimal.NewFromFloat(price * qty) //nolint
}
