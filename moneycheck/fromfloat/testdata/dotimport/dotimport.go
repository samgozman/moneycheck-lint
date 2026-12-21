// Package dotimport dot-imports the decimal library.
package dotimport

import . "github.com/shopspring/decimal"

func Dot(price, qty float64, p32 float32) {
	_ = NewFromFloat(price * qty)  // want `decimal\.NewFromFloat gets float arithmetic`
	_ = NewFromFloat(float64(p32)) // want `decimal\.NewFromFloat gets a float32 widened to float64`
}
