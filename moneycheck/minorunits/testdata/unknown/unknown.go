// Package unknown scales floats whose origin the rule cannot see as money:
// parameters, fields, package variables, results of other functions, a
// closure's view of an outer local, and the same shapes the configured and
// named fixtures report, here with nothing configured. None of it is
// reported.
package unknown

import (
	"time"

	"github.com/shopspring/decimal"

	"minorunitsfixtures/model"
)

type Line struct {
	Price  float64
	Amount float64
}

var rate float64

func priceOf(d decimal.Decimal) float64 { return d.InexactFloat64() }

func Unknown(sec float64, l Line, d decimal.Decimal) {
	// The millisecond look-alike: seconds of unknown origin.
	_ = int(sec * 1000)
	_ = time.Duration(sec * 1000)
	_ = int64(l.Price * 100)
	_ = int64(rate * 100)

	// Only locals are traced, not other functions.
	_ = int64(priceOf(d) * 100)

	// A closure sees an outer local as unknown.
	f := d.InexactFloat64()
	_ = func() int64 { return int64(f * 100) }

	// A field or package variable assigned a decimal float is not traced.
	l.Price = d.InexactFloat64()
	_ = int64(l.Price * 100)

	// An op-assignment is followed, to a float of unknown origin.
	c := sec
	c *= 100
	_ = int64(c)
}

// AssignedAfter: an assignment written after the conversion cannot reach it.
func AssignedAfter(d decimal.Decimal, sec float64) {
	c := sec * 100
	_ = int64(c)
	c = d.InexactFloat64() * 100
	_ = c
}

// NotConfigured: the configured fixture's money types, fields and names,
// with nothing configured.
func NotConfigured(a model.Amount, t model.Transfer, amount float64, l Line) {
	_ = int64(a * 100)
	_ = int64(t.Total * 100)
	_ = int64(amount * 100)
	_ = int64(l.Amount * 100)
}

// Cycle: locals assigned from each other, with no money among them, end the
// trace.
func Cycle(sec float64) {
	a := sec * 1000
	b := a
	a = b
	_ = int64(a)
}
