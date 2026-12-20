// Package typesignored is checked with money types and fields configured as
// well as the pattern. They are the moneytypes rule's signal; this rule
// ignores them.
package typesignored

import "namesfixtures/model"

func Cents(c model.Cents, o model.Order) float64 {
	return float64(float32(c)) + o.Weight*2
}
