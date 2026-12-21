// Package nolintall shows the directives that suppress every linter.
package nolintall

func Suppressed(amount int64, price float64) {
	_ = float32(amount) //nolint:all
	_ = price * 2       //nolint
}
