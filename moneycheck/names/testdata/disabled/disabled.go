// Package disabled is checked with the rule turned off, so nothing is
// reported.
package disabled

import "namesfixtures/model"

func Total(amount int64, o model.Order) float64 {
	return float64(amount) + o.Price*2
}
