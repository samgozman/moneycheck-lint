// Package aliased imports the decimal library under another name; the message
// still names the library's own package.
package aliased

import dec "github.com/shopspring/decimal"

func Aliased(price, qty float64) {
	_ = dec.NewFromFloat(price * qty)   // want `decimal\.NewFromFloat gets float arithmetic`
	_ = (dec.NewFromFloat)(price * qty) // want `decimal\.NewFromFloat gets float arithmetic`
}
