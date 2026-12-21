// Package empty is checked with the rule on but no money types or fields
// configured, so nothing is reported.
package empty

import "moneytypesfixtures/model"

func Cents(a model.Amount, p model.Price, t model.Transfer) float64 {
	return float64(a) + float64(p)*2 + t.Amount*2 + float64(t.Fee)
}
