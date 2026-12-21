// Package tests: a regular file is checked even when _test.go files are not.
package tests

func Total(amount int64) float64 {
	return float64(float32(amount)) // want `takes money`
}
