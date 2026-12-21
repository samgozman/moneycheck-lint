// Package deferred holds arithmetic on a decimal float that another enabled
// rule reports: fromfloat the constructor argument, minorunits the
// unrounded integer conversion. tofloat leaves those to them, and still
// reports what they do not.
package deferred

import (
	"math"
	"strconv"

	"github.com/shopspring/decimal"
)

func FromFloat(price decimal.Decimal, qty float64) {
	f := price.InexactFloat64()
	// fromfloat reports these calls.
	_ = decimal.NewFromFloat(f * qty)
	_ = decimal.NewFromFloat(float64(f*qty) + 1)

	// Through a local the arithmetic is written before the call, and the
	// round trip of the local is the same mistake.
	total := f * qty
	_ = decimal.NewFromFloat(total)
	scaled := price.InexactFloat64()
	scaled *= 100
	_ = decimal.NewFromFloat(scaled)
	marked := price.InexactFloat64()
	marked = marked * 1.1
	_ = decimal.NewFromFloat(marked)

	// fromfloat sees no arithmetic at the argument itself.
	_ = decimal.NewFromFloat(math.Max(f*qty, 1))          // want `float arithmetic on the float from Decimal\.InexactFloat64`
	_ = decimal.NewFromFloat(math.Round(f*qty*100) / 100) // want `float arithmetic`
	_ = decimal.NewFromFloat(f)                           // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`
	_ = decimal.NewFromFloatWithExponent(math.Abs(f)*qty, -2)
	_ = decimal.NewFromFloat(f * 100)
}

func MinorUnits(price decimal.Decimal, qty, fee float64) {
	f := price.InexactFloat64()
	// minorunits reports these conversions.
	_ = int64((f + fee) * 100)
	_ = int64(math.Abs(f*qty) * 100)
	_ = int64(f * 100)
	cents := f * 100
	_ = int64(cents)
	sum := (f + fee) * 100
	_ = int64(sum)
	inPlace := price.InexactFloat64()
	inPlace *= 100
	_ = int64(inPlace)

	// minorunits does not report these.
	_ = int64(f*100 + 0.5)                 // want `float arithmetic`
	_ = int64(math.Round((f + fee) * 100)) // want `float arithmetic`
	_ = int64(f)                           // want `int64 conversion of the float from Decimal\.InexactFloat64`
	_ = int64(math.Round(f * 100))
	_ = int64(f * 100 * qty) // want `float arithmetic`
}

// The owner's report covers the arithmetic however many locals deep it is,
// and in every branch that reaches the call: one report, the owner's.
func DeepLocals(price decimal.Decimal, qty, fee float64, cond bool) {
	f := price.InexactFloat64()

	a := f * qty
	_ = decimal.NewFromFloat(a + 1)

	b := f * qty
	b2 := b * 2
	_ = decimal.NewFromFloat(b2)

	c := f
	if cond {
		c = f * qty
	} else {
		c = f / qty
	}
	_ = decimal.NewFromFloat(c)

	d := f + fee
	d2 := d * 100
	_ = int64(d2)

	e := f * qty
	e2 := e * 100
	_ = int64(e2)
}

// fromfloat reports a float formatted into the string a decimal parses too.
func FromString(price decimal.Decimal, qty float64) {
	_ = decimal.RequireFromString(strconv.FormatFloat(price.InexactFloat64()*qty, 'f', -1, 64))
	s := strconv.FormatFloat(price.InexactFloat64()/qty, 'f', -1, 64)
	_ = decimal.RequireFromString(s)
}
