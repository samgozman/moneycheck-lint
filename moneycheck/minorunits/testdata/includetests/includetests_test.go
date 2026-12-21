package includetests

import "github.com/shopspring/decimal"

func expected(price decimal.Decimal) int64 {
	return int64(price.InexactFloat64() * 100) // want `truncates`
}
