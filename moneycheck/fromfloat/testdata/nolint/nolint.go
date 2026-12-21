// Package nolint shows that the analyzer reports even where a //nolint
// directive names the plugin. golangci-lint filters those diagnostics itself,
// by the plugin name, so nolintlint can see which directives are used: an
// analyzer that dropped them would make every directive look unused.
package nolint

import "github.com/shopspring/decimal"

func Reported(price, qty float64) {
	_ = decimal.NewFromFloat(price * qty) //nolint:moneycheck // want `decimal\.NewFromFloat gets float arithmetic`

	//nolint:moneycheck
	if true {
		_ = decimal.NewFromFloat(price * qty) // want `decimal\.NewFromFloat gets float arithmetic`
	}
}
