// Package dotimport imports the decimal library into the file's scope.
package dotimport

import . "github.com/shopspring/decimal"

func Dot(price Decimal) {
	_ = int64(Decimal.InexactFloat64(price) * 100) // want `int64\(Decimal\.InexactFloat64\(price\) \* 100\) truncates`
}
