// Package nolintall shows the directives that suppress every linter.
package nolintall

import "github.com/shopspring/decimal"

func Suppressed(price decimal.Decimal) {
	_ = int64(price.InexactFloat64() * 100) //nolint:all
	_ = int(price.InexactFloat64() * 100)   //nolint
}
