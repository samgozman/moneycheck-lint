// Package benign uses configured money in ways that keep it exact, and
// look-alikes of it that are not configured. Nothing is reported.
package benign

import (
	"fmt"
	"math"

	"github.com/shopspring/decimal"

	"moneytypesfixtures/lookalike"
	"moneytypesfixtures/model"
)

// Amount is named like a configured type, in a package that is not
// configured.
type Amount int64

func Exact(a model.Amount, t model.Transfer, other model.Amount) {
	// Integer arithmetic on money is exact.
	_ = a * 2
	_ = a + other
	_ = t.Fee * 3
	_ = int64(a) / 100
	a++
	t.Fee--
}

func ExactConversions(a model.Amount, t model.Transfer, pt *model.Transfer) float64 {
	// An integer converted to float64 is exact below 2^53, as an integer
	// amount of minor units passed on as a float64 is.
	_ = float64(a)
	_ = float64(-a)
	_ = float64(t.Fee)
	_ = float64(pt.Fee + t.Fee)
	_ = model.Price(a)
	_ = math.Abs(float64(a))
	return float64(a)
}

func Comparisons(p model.Price, t model.Transfer, limit float64) {
	_ = p > 0
	_ = t.Amount == limit
	_ = t.Amount != 0
	_ = p <= model.Price(limit)
}

func Retyped(p model.Price, t model.Transfer, x float64) {
	// Only the named type changes; the value was a float already.
	_ = float64(p)
	_ = model.Price(t.Amount)
	_ = fmt.Sprintf("%.2f", float64(p))
}

func Rounded(a model.Amount, p model.Price, t model.Transfer, ch chan model.Amount) {
	// Rounding the scaled value is the sanctioned way to reach minor units.
	_ = int64(math.Round(float64(p) * 100))
	_ = int64(math.Round(float64(p * 100)))
	_ = math.Round(float64(a) * 100)
	_ = math.Round(t.Amount * 100)
	_ = math.Round(-t.Amount * 1e2)
	_ = math.Floor((t.Amount) * 100.0)
	_ = math.RoundToEven(100 * float64(t.Fee))
	_ = math.Ceil(float64(-p) * 1000)
	_ = math.Trunc(t.Amount * 100)
	_ = math.Round(math.Abs(t.Amount) * 100)
	_ = math.Round(float64(<-ch) * 100)
}

func Lookalikes(l lookalike.Amount, lt lookalike.Transfer, la Amount, t model.Transfer, qty float64) {
	_ = float64(l)
	_ = float64(la)
	_ = float64(lt.Fee)
	_ = lt.Amount * qty
	// A field of a configured struct that is not configured itself.
	_ = t.Rate * qty
}

func NotConfiguredSignals(d decimal.Decimal) {
	// A decimal float is the tofloat rule's signal.
	_ = d.InexactFloat64() * 2
}

func Constants() {
	_ = model.Price(2) * 3
	_ = float64(model.Amount(5))
}

// RoundedSums rounds a scaled sum or difference of money, or of money and
// whole numbers, to minor units: rounding absorbs the error of adding a few
// amounts, so this is sanctioned like a single rounded scaling.
func RoundedSums(p, q model.Price, a model.Amount, t model.Transfer, n int64) {
	_ = int64(math.Round(float64(p+q-p) * 100))
	_ = int64(math.Round((t.Amount + float64(p) - float64(a)) * 100))
	_ = int64(math.Round((t.Amount + float64(n) + 1) * 100))
	_ = int64(math.Round((float64(p) - math.Round(t.Amount)) * 100))
}
