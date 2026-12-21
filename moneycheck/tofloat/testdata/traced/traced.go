// Package traced follows a local variable back to the decimal it came from.
package traced

import (
	"math"

	"github.com/shopspring/decimal"
)

func Traced(price decimal.Decimal, qty float64) {
	f := price.InexactFloat64()
	g := f      // a copy is still the decimal float
	_ = g * qty // want `float arithmetic on the float from Decimal\.InexactFloat64`

	// Any assignment that reaches the use counts.
	h := 0.0
	if qty > 1 {
		h = price.InexactFloat64()
	}
	_ = int64(h) // want `int64 conversion of the float from Decimal\.InexactFloat64`

	// Through parentheses, unary minus and float conversions.
	n := -(float64(f))
	_ = decimal.NewFromFloat(n) // want `decimal\.NewFromFloat gets the float from Decimal\.InexactFloat64`

	// A local assigned the result of arithmetic was reported there; it is
	// not reported again where it is used.
	total := f * qty // want `float arithmetic`
	_ = total + 1
	_ = int64(total)
}

func Accumulated(items []decimal.Decimal) {
	// The op-assignment is the arithmetic; the sum it builds is a new value
	// and is not reported again.
	sum := 0.0
	for _, d := range items {
		sum += d.InexactFloat64() // want `float arithmetic`
	}
	_ = sum * 2
	_ = int64(sum)
}

func AssignedAfter(price decimal.Decimal, qty float64) {
	// Only an assignment written before the use reaches it.
	f := qty
	_ = f * 2
	f = price.InexactFloat64()
	_ = f
}

func RoundedInPlace(price decimal.Decimal) {
	// Rounded in place, the local is a whole number, not the decimal float.
	f := price.InexactFloat64()
	f = math.Round(f * 100)
	_ = int64(f)
}

// NamedResult traces a named result like a local.
func NamedResult(price decimal.Decimal) (f float64) {
	f = price.InexactFloat64()
	return f * 2 // want `float arithmetic on the float from Decimal\.InexactFloat64`
}

// A sum term rounded in one branch only is not a whole number.
func BranchWholeTerm(price decimal.Decimal, f float64, cond bool) (int64, int64) {
	c := f * 1.5
	if cond {
		c = math.Round(c)
	}
	var e float64
	if cond {
		e = f * 1.5
	} else {
		e = math.Round(f)
	}
	return int64(math.Round((price.InexactFloat64() + c) * 100)), int64(math.Round((price.InexactFloat64() + e) * 100)) // want `float arithmetic` `float arithmetic`
}

// Rounded in a branch, the decimal float still reaches the use past it.
func BranchRounded(price decimal.Decimal, cond bool) float64 {
	f := price.InexactFloat64()
	if cond {
		f = math.Round(f)
	}
	return f * 2 // want `float arithmetic`
}

// Rounded on every path to the use, the term is a whole number.
func WholeTerm(price decimal.Decimal, f float64) int64 {
	c := f * 1.5
	c = math.Round(c)
	return int64(math.Round((price.InexactFloat64() + c) * 100))
}
