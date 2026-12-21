// Package nolint shows that the analyzer reports even where a //nolint
// directive names the plugin. golangci-lint filters those diagnostics itself,
// by the plugin name, so nolintlint can see which directives are used: an
// analyzer that dropped them would make every directive look unused.
package nolint

import "github.com/shopspring/decimal"

func Reported(price decimal.Decimal, qty float64) {
	_ = price.InexactFloat64() * qty //nolint:moneycheck // want `float arithmetic`

	//nolint:moneycheck
	if true {
		_ = price.InexactFloat64() * qty // want `float arithmetic`
	}
}
