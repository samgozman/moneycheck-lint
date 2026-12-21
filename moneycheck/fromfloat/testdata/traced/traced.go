// Package traced passes the leaking float through local variables.
package traced

import (
	"math"

	"github.com/shopspring/decimal"
)

func Define(price, qty float64) {
	total := price * qty
	_ = decimal.NewFromFloat(total) // want `decimal\.NewFromFloat gets float arithmetic`
}

func Chain(price, qty float64) {
	total := price * qty
	copied := total
	_ = decimal.NewFromFloat(copied) // want `decimal\.NewFromFloat gets float arithmetic`
}

func VarDecl(p32 float32) {
	var wide = float64(p32)
	_ = decimal.NewFromFloat(wide) // want `decimal\.NewFromFloat gets a float32 widened to float64`
}

func AnyAssignment(price, fee float64, discount bool) {
	// Any assignment that reaches the call counts.
	amount := price
	if discount {
		amount = price - fee
	}
	_ = decimal.NewFromFloat(amount) // want `decimal\.NewFromFloat gets float arithmetic`
}

func Accumulated(prices []float64) {
	// x += y assigns x + y: the sum is float arithmetic.
	sum := 0.0
	for _, p := range prices {
		sum += p
	}
	_ = decimal.NewFromFloat(sum) // want `decimal\.NewFromFloat gets float arithmetic`
}

func AssignedAfter(price, qty float64) {
	// Only an assignment written before the call reaches it.
	amount := price
	_ = decimal.NewFromFloat(amount)
	amount = price * qty
	_ = amount
}

func Converted(price, rate float64) {
	fee := price * rate
	_ = decimal.NewFromFloat(float64(fee)) // want `decimal\.NewFromFloat gets float arithmetic`
}

func InClosure(price, qty float64) func() decimal.Decimal {
	return func() decimal.Decimal {
		total := price * qty
		return decimal.NewFromFloat(total) // want `decimal\.NewFromFloat gets float arithmetic`
	}
}

func RoundedLast(price, qty float64) {
	// Rounded after the arithmetic, the local holds a whole number.
	total := price * qty
	total = math.Round(total)
	_ = decimal.NewFromFloat(total)

	// Arithmetic after the rounding still leaks.
	fee := math.Round(price)
	fee = price * qty
	_ = decimal.NewFromFloat(fee) // want `decimal\.NewFromFloat gets float arithmetic`
}

// NamedResult traces a named result like a local.
func NamedResult(price, qty float64) (total float64) {
	total = price * qty
	_ = decimal.NewFromFloat(total) // want `decimal\.NewFromFloat gets float arithmetic`
	return
}

func Incremented(price float64) {
	// x++ is x += 1: float arithmetic.
	amount := price
	amount++
	_ = decimal.NewFromFloat(amount) // want `decimal\.NewFromFloat gets float arithmetic`
}
