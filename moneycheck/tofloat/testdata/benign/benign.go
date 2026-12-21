// Package benign takes floats out of decimals and uses them in ways that do
// not change the value: comparing, formatting, returning, storing, negating.
// Nothing here is reported.
package benign

import (
	"fmt"
	"math"
	"strconv"

	"github.com/shopspring/decimal"
)

type Response struct {
	Amount float64
}

type other struct{}

func (other) InexactFloat64() float64 { return 0 }

func Compare(price, limit decimal.Decimal) bool {
	f := price.InexactFloat64()
	if f > 0 && f <= limit.InexactFloat64() {
		return f != 1
	}
	return f == 0
}

func Format(price decimal.Decimal) (string, string) {
	f, _ := price.Float64()
	return fmt.Sprintf("%.2f", f), strconv.FormatFloat(price.InexactFloat64(), 'f', 2, 64)
}

func Return(price decimal.Decimal) float64 {
	return price.InexactFloat64()
}

func Store(price decimal.Decimal) Response {
	f := price.InexactFloat64()
	g := f
	return Response{Amount: g}
}

func Exact(price decimal.Decimal) (float64, float64, float32) {
	f := price.InexactFloat64()
	return -f, math.Abs(f), float32(f)
}

// Rounding before the arithmetic or conversion is a deliberate choice.
func Rounded(price decimal.Decimal) (float64, int64) {
	f := price.InexactFloat64()
	return math.Round(f) * 2, int64(math.Floor(f))
}

// The exact flag of Float64 is a bool, not the float.
func ExactFlag(price decimal.Decimal) bool {
	_, exact := price.Float64()
	return exact
}

// Decimal maths, and integers taken out of a decimal, are fine.
func DecimalMaths(price decimal.Decimal, qty int64) int64 {
	return price.Mul(decimal.NewFromInt(qty)).IntPart() * 2
}

// A method of the same name on another type is not a decimal.
func Lookalike(o other) int64 {
	return int64(o.InexactFloat64() * 3)
}

// A constant is exact.
func Constant() float64 {
	const rate = 1.5
	return rate * 2
}

// RoundedSums rounds a scaled sum or difference of decimal floats, or of
// them and whole numbers, to minor units: rounding absorbs the error of
// adding a few amounts, so this is sanctioned like a single rounded scaling.
func RoundedSums(price, fee decimal.Decimal, qty int64) {
	_ = int64(math.Round((price.InexactFloat64() + fee.InexactFloat64()) * 100))
	f := price.InexactFloat64()
	_ = int64(math.Round((f - fee.InexactFloat64() + float64(qty)) * 100))
}
