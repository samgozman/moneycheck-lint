package tests

import "moneytypesfixtures/model"

// Tests compute expected values with floats on purpose; by default they are
// not checked.
func expected(a model.Amount, p model.Price) float64 {
	return float64(a) + float64(p*2)
}
