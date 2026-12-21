//nolint:moneycheck // whole-file suppression: a directive before the package clause

// Package nolintfile is suppressed as a whole, so nothing below is reported.
package nolintfile

func Total(amount int64, price float64) float64 {
	return float64(amount) + price*2
}
