package includetests

import "moneytypesfixtures/model"

func expected(a model.Amount) float64 {
	return float64(float32(a)) // want `takes money`
}
