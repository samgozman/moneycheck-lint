// Package nolint shows that the analyzer reports even where a //nolint
// directive names the plugin. golangci-lint filters those diagnostics itself,
// by the plugin name, so nolintlint can see which directives are used: an
// analyzer that dropped them would make every directive look unused.
package nolint

import "moneytypesfixtures/model"

func Reported(a model.Amount, p model.Price) {
	_ = float32(a) //nolint:moneycheck // want `takes money`

	//nolint:moneycheck
	if true {
		_ = p * 2 // want `float arithmetic on money`
	}
}
