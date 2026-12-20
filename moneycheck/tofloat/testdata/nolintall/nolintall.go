// Package nolintall shows the directives that suppress every linter.
package nolintall

import "github.com/shopspring/decimal"

func Suppressed(price decimal.Decimal, qty float64) {
	_ = price.InexactFloat64() * qty  //nolint:all
	_ = int64(price.InexactFloat64()) //nolint
}
