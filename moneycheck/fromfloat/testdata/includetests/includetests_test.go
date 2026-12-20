package includetests

import "github.com/shopspring/decimal"

func expected(price, qty float64) decimal.Decimal {
	return decimal.NewFromFloat(price * qty) // want `decimal\.NewFromFloat gets float arithmetic`
}
