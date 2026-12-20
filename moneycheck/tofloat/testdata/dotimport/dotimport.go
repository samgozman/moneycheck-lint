// Package dotimport imports the decimal library into the file's scope.
package dotimport

import . "github.com/shopspring/decimal"

func Dot(price Decimal) {
	_ = NewFromFloat(price.InexactFloat64()) // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`
	_ = Decimal.InexactFloat64(price) + 1    // want `float arithmetic on the float from Decimal\.InexactFloat64`
}
