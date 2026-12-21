// Package tests: a regular file is checked even when _test.go files are not.
package tests

import "moneytypesfixtures/model"

func Total(a model.Amount) float64 {
	return float64(float32(a)) // want `takes money`
}
