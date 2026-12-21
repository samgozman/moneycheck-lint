// Package notdeferred holds the deferred fixture's code with fromfloat and
// minorunits disabled: tofloat reports the arithmetic they would have.
package notdeferred

import (
	"math"
	"strconv"

	"github.com/shopspring/decimal"
)

func FromFloat(price decimal.Decimal, qty float64) {
	f := price.InexactFloat64()
	// fromfloat would report these calls.
	_ = decimal.NewFromFloat(f * qty)            // want `float arithmetic`
	_ = decimal.NewFromFloat(float64(f*qty) + 1) // want `float arithmetic`

	total := f * qty // want `float arithmetic`
	_ = decimal.NewFromFloat(total)
	scaled := price.InexactFloat64()
	scaled *= 100
	_ = decimal.NewFromFloat(scaled) // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`
	marked := price.InexactFloat64()
	marked = marked * 1.1            // want `float arithmetic`
	_ = decimal.NewFromFloat(marked) // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`

	_ = decimal.NewFromFloat(math.Max(f*qty, 1))              // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = decimal.NewFromFloat(math.Round(f*qty*100) / 100)     // want `float arithmetic`
	_ = decimal.NewFromFloat(f)                               // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`
	_ = decimal.NewFromFloatWithExponent(math.Abs(f)*qty, -2) // want `float arithmetic`
	_ = decimal.NewFromFloat(f * 100)                         // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`
}

func MinorUnits(price decimal.Decimal, qty, fee float64) {
	f := price.InexactFloat64()
	// minorunits would report these conversions.
	_ = int64((f + fee) * 100)       // want `float arithmetic`
	_ = int64(math.Abs(f*qty) * 100) // want `float arithmetic`

	_ = int64(f*100 + 0.5)                 // want `float arithmetic`
	_ = int64(math.Round((f + fee) * 100)) // want `float arithmetic`
	_ = int64(f)                           // want `int64 conversion of the float from Decimal\.InexactFloat64`
	sum := (f + fee) * 100                 // want `float arithmetic`
	_ = int64(sum)
	inPlace := price.InexactFloat64()
	inPlace *= 100
	_ = int64(inPlace) // want `int64 conversion of the float from Decimal\.InexactFloat64`
	cents := f * 100
	_ = int64(cents)               // want `int64 conversion of the float from Decimal\.InexactFloat64`
	_ = int64(f * 100)             // want `int64 conversion of the float from Decimal\.InexactFloat64`
	_ = int64(math.Round(f * 100)) // the rounded form is never reported
	_ = int64(f * 100 * qty)       // want `float arithmetic`
}

// With the owners off, the arithmetic in locals feeding their calls is
// reported here.
func DeepLocals(price decimal.Decimal, qty, fee float64, cond bool) {
	f := price.InexactFloat64()

	a := f * qty // want `float arithmetic`
	_ = decimal.NewFromFloat(a + 1)

	b := f * qty // want `float arithmetic`
	b2 := b * 2
	_ = decimal.NewFromFloat(b2)

	c := f
	if cond {
		c = f * qty // want `float arithmetic`
	} else {
		c = f / qty // want `float arithmetic`
	}
	_ = decimal.NewFromFloat(c) // want `decimal\.NewFromFloat gets the float`

	d := f + fee // want `float arithmetic`
	d2 := d * 100
	_ = int64(d2)

	e := f * qty // want `float arithmetic`
	e2 := e * 100
	_ = int64(e2)
}

// fromfloat reports a float formatted into the string a decimal parses too.
func FromString(price decimal.Decimal, qty float64) {
	_ = decimal.RequireFromString(strconv.FormatFloat(price.InexactFloat64()*qty, 'f', -1, 64)) // want `float arithmetic`
	s := strconv.FormatFloat(price.InexactFloat64()/qty, 'f', -1, 64)                           // want `float arithmetic`
	_ = decimal.RequireFromString(s)
}
