// Package disabled is checked with the rule turned off, so nothing is
// reported.
package disabled

import "moneytypesfixtures/model"

func Cents(a model.Amount, p model.Price, t model.Transfer) float64 {
	return float64(a) + float64(p)*2 + t.Amount*2 + float64(t.Fee)
}
