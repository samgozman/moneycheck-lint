// Package aliased imports the decimal library under another name; the
// message still names the library's own identifiers.
package aliased

import dec "github.com/shopspring/decimal"

func Aliased(price dec.Decimal) {
	_ = price.InexactFloat64() * 2                   // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = dec.Decimal.InexactFloat64(price) * 2        // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = dec.NewFromFloat(price.InexactFloat64())     // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`
	_ = (dec.NewFromFloat)((price.InexactFloat64())) // want `decimal\.NewFromFloat gets the float`
}
