package includetests

import "github.com/shopspring/decimal"

func expected(price decimal.Decimal, qty float64) float64 {
	return price.InexactFloat64() * qty // want `float arithmetic`
}
