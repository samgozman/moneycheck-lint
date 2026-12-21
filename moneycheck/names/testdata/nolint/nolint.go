// Package nolint shows that the analyzer reports even where a //nolint
// directive names the plugin. golangci-lint filters those diagnostics itself,
// by the plugin name, so nolintlint can see which directives are used: an
// analyzer that dropped them would make every directive look unused.
package nolint

func Reported(amount int64, price float64) {
	_ = float32(amount) //nolint:moneycheck // want `takes money`

	//nolint:moneycheck
	if true {
		_ = price * 2 // want `float arithmetic on money`
	}
}
