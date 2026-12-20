// Package benign uses values with money-like names in ways that keep them
// exact, and values whose names do not match. Nothing is reported.
package benign

import (
	"fmt"
	"math"
	"strconv"

	"github.com/shopspring/decimal"

	"namesfixtures/model"
)

// Price is a type named like the pattern: a type name is not a value name.
type Price float64

func Exact(amount int64, o model.Order) {
	// Integer arithmetic is exact.
	_ = amount * 2
	_ = o.AmountCents + amount
	_ = amount / 100
	amount++
	o.AmountCents--
}

func Comparisons(amount, limit float64, o model.Order) {
	_ = amount > limit
	_ = o.Price == 0
	_ = amount != o.Amount
}

func Retyped(amount float64, o model.Order) {
	// The value was a float already; nothing changes.
	_ = float64(amount)
	_ = Price(o.Price)
	_ = fmt.Sprintf("%.2f", float64(amount))
}

func Rounded(amount float64, amountCents int64, o model.Order, amounts chan int64) {
	// Rounding the scaled value is the sanctioned way to reach minor units.
	_ = int64(math.Round(amount * 100))
	_ = math.Round(float64(amountCents) * 100)
	_ = math.Round(-o.Price * 1e2)
	_ = math.Floor((amount) * 100.0)
	_ = math.RoundToEven(100 * o.Amount)
	_ = math.Ceil(float64(-amountCents) * 1000)
	_ = math.Trunc(amount * 100)
	_ = math.Round(math.Abs(amount) * 100)
	_ = math.Round(float64(<-amounts) * 100)
}

func NotMatching(sec, rate, qty float64, o model.Order, p Price, d decimal.Decimal) {
	_ = int(sec * 1000)
	_ = rate * qty
	_ = o.Weight * qty
	_ = o.Rate / 3
	_ = p * 2
	// A decimal float is the tofloat rule's signal.
	_ = d.InexactFloat64() * 2
}

func NotNumeric(amount string, o model.Order) {
	// A string with a matching name is not money by name; its parsed value
	// has no name of its own.
	f, _ := strconv.ParseFloat(amount, 64)
	_ = f * 2
	_ = float64(len(amount))
	_ = float64(len(o.AmountText))
}

func NotNames(o model.Order, qty float64) {
	// A constant is exact; a method call is not a name.
	const price = 9.99
	_ = price * qty
	_ = model.DefaultPrice * qty
	_ = o.TotalAmount() * 2
}

// RoundedSums rounds a scaled sum or difference of money, or of money and
// whole numbers, to minor units: rounding absorbs the error of adding a few
// amounts, so this is sanctioned like a single rounded scaling.
func RoundedSums(amount, price float64, o model.Order, qty int64) {
	_ = int64(math.Round((amount + price - o.Price) * 100))
	_ = int64(math.Round((o.Amount + float64(qty)) * 100))
	_ = int64(math.Round((amount + float64(o.AmountCents)) * 100))
}
