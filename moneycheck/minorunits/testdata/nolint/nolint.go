// Package nolint shows that the analyzer reports even where a //nolint
// directive names the plugin. golangci-lint filters those diagnostics itself,
// by the plugin name, so nolintlint can see which directives are used: an
// analyzer that dropped them would make every directive look unused.
package nolint

import "github.com/shopspring/decimal"

func Reported(price decimal.Decimal) {
	_ = int64(price.InexactFloat64() * 100) //nolint:moneycheck // want `truncates`

	//nolint:moneycheck
	if true {
		_ = int64(price.InexactFloat64() * 100) // want `truncates`
	}
}
