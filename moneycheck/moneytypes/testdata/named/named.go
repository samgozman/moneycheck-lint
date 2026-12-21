// Package named is checked with a names pattern in the settings. The
// pattern is the names rule's signal; this rule ignores it.
package named

func Amounts(amount, price float64, fee int64) float64 {
	return amount*2 + price + float64(fee)
}
